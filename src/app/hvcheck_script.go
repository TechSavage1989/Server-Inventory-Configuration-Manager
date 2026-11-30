package main

// The read-only check script (rule 99). hvCheckScript writes, for one
// computer, the PowerShell that Build-HyperVHost.ps1's Check mode runs on it
// over WinRM: it reads the facts every check needs and writes them as one
// JSON line in the hvCheckNode shape. It only reads (Get-*, CIM queries,
// mpclaim -s, iscsicli ListPersistentTargets, Test-Connection, a DNS SRV
// lookup) and sends don't-fragment pings; it never starts, sets, enables,
// removes or restarts anything (TestHVCheckScriptOnlyReads lists what it
// must never call).

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// hvCheckPingPair is one don't-fragment ping a node sends: from its own
// address to a portal, a peer node or a live migration peer.
type hvCheckPingPair struct {
	From string `json:"from"`
	To   string `json:"to"`
	Why  string `json:"why"`
}

// hvCheckWant is what the check script needs to know about one computer.
type hvCheckWant struct {
	Computer string
	// Management is the address the node should hold (no prefix).
	Management string
	// ClusterAddresses are pinged from the node.
	ClusterAddresses []string
	Pings            []hvCheckPingPair
	// PingSize is the payload of each ping (MTU less 28).
	PingSize int
}

// hvCheckJumboMTU is the largest MTU the plan uses on storage and live
// migration networks: 9000 when jumbo frames are on, else 1500.
func hvCheckJumboMTU(plan hvBuildPlan) int {
	if plan.Storage.Jumbo {
		return 9000
	}
	for _, sw := range plan.Switches {
		if sw.MTU >= 9000 {
			return 9000
		}
	}
	return 1500
}

// hvCheckPingPairs works out check 7's pings for one node: from each of its
// iSCSI addresses to every portal in the same subnet, and from each of its
// storage, live migration and cluster addresses to the same adapter's
// address on every other active node.
func hvCheckPingPairs(plan hvBuildPlan, node hvBuildNode) []hvCheckPingPair {
	pairs := []hvCheckPingPair{}
	seen := map[string]bool{}
	add := func(from, to, why string) {
		from, to = hvCheckBareIP(from), hvCheckBareIP(to)
		if from == "" || to == "" || from == to || seen[from+">"+to] {
			return
		}
		seen[from+">"+to] = true
		pairs = append(pairs, hvCheckPingPair{From: from, To: to, Why: why})
	}
	if plan.Storage.Kind == "iscsi" {
		for _, nic := range node.Storage {
			for _, portal := range plan.Storage.Portals {
				host := portal
				if h, _, err := net.SplitHostPort(portal); err == nil {
					host = h
				}
				if hvCheckSameSubnet(nic.IP, host) {
					add(nic.IP, host, "iSCSI portal")
				}
			}
		}
	}
	for _, other := range hvBuildActive(plan).Nodes {
		if strings.EqualFold(other.Name, node.Name) {
			continue
		}
		for _, nic := range plan.HostNICs {
			if nic.Role != "livemigration" && nic.Role != "cluster" && nic.Role != "storage" {
				continue
			}
			add(node.HostIPs[nic.Name], other.HostIPs[nic.Name], nic.Name+" on "+other.Name)
		}
		for index, mine := range node.Storage {
			if index < len(other.Storage) && hvCheckSameSubnet(mine.IP, other.Storage[index].IP) {
				add(mine.IP, other.Storage[index].IP, "iSCSI adapter on "+other.Name)
			}
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].From < pairs[j].From })
	return pairs
}

func hvCheckBareIP(value string) string {
	value = strings.TrimSpace(value)
	if i := strings.Index(value, "/"); i >= 0 {
		value = value[:i]
	}
	if ip := net.ParseIP(value); ip != nil && ip.To4() != nil {
		return ip.To4().String()
	}
	return ""
}

// hvCheckSameSubnet says whether b is in a's subnet (a is address/prefix;
// a plain address counts as /24).
func hvCheckSameSubnet(a, b string) bool {
	ones := 24
	if i := strings.Index(a, "/"); i >= 0 {
		if n, err := strconv.Atoi(a[i+1:]); err == nil {
			ones = n
		}
	}
	ia, ib := net.ParseIP(hvCheckBareIP(a)), net.ParseIP(hvCheckBareIP(b))
	if ia == nil || ib == nil {
		return false
	}
	mask := net.CIDRMask(ones, 32)
	return ia.Mask(mask).Equal(ib.Mask(mask))
}

// hvCheckWantFor builds what the script checks on a plan node.
func hvCheckWantFor(plan hvBuildPlan, node hvBuildNode) hvCheckWant {
	want := hvCheckWant{Computer: node.Name, Pings: hvCheckPingPairs(plan, node), PingSize: hvCheckJumboMTU(plan) - 28}
	want.Management = hvCheckBareIP(node.ManagementIP)
	for _, address := range plan.Cluster.Addresses {
		if ip := hvCheckBareIP(address); ip != "" {
			want.ClusterAddresses = append(want.ClusterAddresses, ip)
		}
	}
	return want
}

func hvCheckPSList(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, vmPSQuote(value))
	}
	return "@(" + strings.Join(quoted, ", ") + ")"
}

// hvCheckScript is the check script for one computer.
func hvCheckScript(want hvCheckWant) string {
	var pings strings.Builder
	for _, pair := range want.Pings {
		fmt.Fprintf(&pings, "    @{ from = %s; to = %s },\n", vmPSQuote(pair.From), vmPSQuote(pair.To))
	}
	size := want.PingSize
	if size < 0 {
		size = 1472
	}
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$wantManagement = %s
$wantCluster = %s
$wantPings = @(
%s    $null) | Where-Object { $_ }
$pingSize = %d
%s`, vmPSQuote(want.Management), hvCheckPSList(want.ClusterAddresses), pings.String(), size, hvCheckScriptBody)
}

// hvCheckClusterScript reads the failover cluster (check 15) from the
// computer it runs on, which has the FailoverClusters module.
func hvCheckClusterScript(name string) string {
	return fmt.Sprintf("$clusterName = %s\n%s", vmPSQuote(name), hvCheckClusterBody)
}

const hvCheckScriptBody = `$warnings = New-Object System.Collections.ArrayList
function Try-Read { param([string]$What, [scriptblock]$Block) try { & $Block } catch { [void]$warnings.Add($What + ': ' + $_.Exception.Message) } }
function Invoke-Quiet { param([string]$Path, [string[]]$Arguments)
    $ErrorActionPreference = 'Continue'
    return @(& $Path @Arguments 2>$null | ForEach-Object { [string]$_ })
}
$result = @{ computer = [string]$env:COMPUTERNAME; reached = $true; identity = @{ vbs = -1 }; iscsi = @{ sessions = @(); logins = @() }; adapters = @(); hostNics = @(); switches = @(); reach = @{ dnsServers = @(); srvRecords = @(); dcs = @(); clusterAddr = @() }; pings = @(); disks = @(); mpio = @{ disks = @() }; host = $null; shieldedCerts = @(); vtpmVMs = @(); clusterUser = $false; cluster = ''; warnings = @() }
$id = $result.identity
Try-Read 'Windows' {
    $os = Get-CimInstance -ClassName Win32_OperatingSystem
    $system = Get-CimInstance -ClassName Win32_ComputerSystem
    $id.name = [string]$env:COMPUTERNAME; $id.dnsHostName = [string]$system.DNSHostName; $id.domain = [string]$system.Domain; $id.partOfDomain = [bool]$system.PartOfDomain
    $id.caption = [string]$os.Caption; $id.build = [int]$os.BuildNumber; $id.manufacturer = [string]$system.Manufacturer; $id.model = [string]$system.Model
    $id.bootTime = $os.LastBootUpTime.ToString('yyyy-MM-ddTHH:mm:ss')
    $cv = Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion'
    $id.edition = [string]$cv.EditionID; $id.ubr = [int]$cv.UBR; $id.displayVersion = [string]$cv.DisplayVersion
}
Try-Read 'Management tools' {
    $t = @{ serverCore = $false; features = @{} }
    $t.serverCore = ([string](Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion').InstallationType -eq 'Server Core')
    if (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue) {
        foreach ($feature in @(Get-WindowsFeature -Name Hyper-V, Hyper-V-Tools, Hyper-V-PowerShell, Failover-Clustering, RSAT-Clustering-Mgmt, RSAT-Clustering-PowerShell)) { $t.features[[string]$feature.Name] = [string]$feature.InstallState }
    }
    $result.tools = $t
}
Try-Read 'Time zone' { $id.timeZone = [string]([TimeZoneInfo]::Local.Id) }
Try-Read 'BIOS' { $bios = Get-CimInstance -ClassName Win32_BIOS; $id.biosVersion = [string]$bios.SMBIOSBIOSVersion; if ($bios.ReleaseDate) { $id.biosDate = ([datetime]$bios.ReleaseDate).ToString('yyyy-MM-dd') } }
Try-Read 'Processors' {
    $cpus = @(Get-CimInstance -ClassName Win32_Processor)
    $id.cpuModel = ([string]$cpus[0].Name).Trim(); $id.sockets = $cpus.Count
    $id.cores = [int](($cpus | Measure-Object -Property NumberOfCores -Sum).Sum); $id.logical = [int](($cpus | Measure-Object -Property NumberOfLogicalProcessors -Sum).Sum)
    $id.hyperThreading = ($id.logical -gt $id.cores)
}
Try-Read 'Virtualization-based security' {
    $guard = Get-CimInstance -Namespace root\Microsoft\Windows\DeviceGuard -ClassName Win32_DeviceGuard -ErrorAction Stop
    $id.vbs = [int]$guard.VirtualizationBasedSecurityStatus
    $id.credentialGuard = [bool](@($guard.SecurityServicesRunning) -contains 1)
}
Try-Read 'Updates' {
    $newest = Get-CimInstance -ClassName Win32_QuickFixEngineering | Where-Object { $_.InstalledOn } | Sort-Object { [datetime]$_.InstalledOn } | Select-Object -Last 1
    if ($newest) { $id.lastUpdate = [string]$newest.HotFixID; $id.lastUpdateDate = ([datetime]$newest.InstalledOn).ToString('yyyy-MM-dd') }
}
$id.pendingRestart = $false
foreach ($key in @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending', 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired')) { if (Test-Path -LiteralPath $key) { $id.pendingRestart = $true } }
$nicOf = {
    param($index, $name)
    $all = @(Get-NetIPAddress -InterfaceIndex $index -AddressFamily IPv4 -ErrorAction SilentlyContinue)
    $ipIf = Get-NetIPInterface -InterfaceIndex $index -AddressFamily IPv4 -ErrorAction SilentlyContinue
    $o = @{ ips = @($all | Where-Object { $_.PrefixOrigin -ne 'WellKnown' -and -not ([string]$_.IPAddress).StartsWith('169.254.') } | ForEach-Object { [string]$_.IPAddress + '/' + [string]$_.PrefixLength }); apipa = @($all | Where-Object { ([string]$_.IPAddress).StartsWith('169.254.') } | ForEach-Object { [string]$_.IPAddress }); dhcp = $false; dhcpServer = ''; mtu = 0; jumbo = -1; gateway = [bool](Get-NetRoute -InterfaceIndex $index -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue) }
    if ($ipIf) { $o.mtu = [int]$ipIf.NlMtu; $o.dhcp = ([string]$ipIf.Dhcp -eq 'Enabled') }
    if ($o.dhcp) { try { $o.dhcpServer = [string](Get-CimInstance -ClassName Win32_NetworkAdapterConfiguration -Filter ('InterfaceIndex=' + [int]$index)).DHCPServer } catch { } }
    $p = Get-NetAdapterAdvancedProperty -Name $name -RegistryKeyword '*JumboPacket' -ErrorAction SilentlyContinue
    if ($p) { try { $o.jumbo = [int]([string]$p.RegistryValue) } catch { } }
    return $o
}
Try-Read 'Network adapters' {
    $list = New-Object System.Collections.ArrayList
    foreach ($a in @(Get-NetAdapter -Physical)) {
        $o = & $nicOf $a.ifIndex $a.Name
        $bound = $false; try { $bound = [bool](Get-NetAdapterBinding -Name $a.Name -ComponentID vms_pp -ErrorAction Stop).Enabled } catch { }
        $vlan = 0; $v = Get-NetAdapterAdvancedProperty -Name $a.Name -RegistryKeyword 'VlanID' -ErrorAction SilentlyContinue; if ($v) { try { $vlan = [int]([string]$v.RegistryValue) } catch { } }
        $o.name = [string]$a.Name; $o.description = [string]$a.InterfaceDescription; $o.mac = ([string]$a.MacAddress).ToUpper().Replace(':', '-'); $o.status = [string]$a.Status; $o.speedMb = [int]([uint64]$a.Speed / 1000000); $o.vlan = $vlan; $o.switchBound = $bound
        [void]$list.Add($o)
    }
    $result.adapters = @($list)
}
if (Get-Command -Module Hyper-V -Name Get-VMSwitch -ErrorAction SilentlyContinue) {
    Try-Read 'Virtual switches' {
        $byDescription = @{}; foreach ($a in @(Get-NetAdapter -Physical)) { $byDescription[[string]$a.InterfaceDescription] = [string]$a.Name }
        $result.switches = @(Hyper-V\Get-VMSwitch | ForEach-Object {
            $sw = $_
            $names = @(@(@($sw.NetAdapterInterfaceDescriptions) + @($sw.NetAdapterInterfaceDescription)) | Where-Object { $_ } | Select-Object -Unique | ForEach-Object { if ($byDescription.ContainsKey([string]$_)) { $byDescription[[string]$_] } else { [string]$_ } })
            $lb = ''; if ($sw.EmbeddedTeamingEnabled) { try { $lb = [string](Hyper-V\Get-VMSwitchTeam -Name $sw.Name).LoadBalancingAlgorithm } catch { } }
            @{ name = [string]$sw.Name; type = [string]$sw.SwitchType; embedded = [bool]$sw.EmbeddedTeamingEnabled; adapters = $names; loadBalancing = $lb; managementOs = [bool]$sw.AllowManagementOS }
        })
        $list = New-Object System.Collections.ArrayList
        foreach ($h in @(Hyper-V\Get-VMNetworkAdapter -ManagementOS)) {
            $alias = 'vEthernet (' + [string]$h.Name + ')'
            $net = Get-NetAdapter -Name $alias -ErrorAction SilentlyContinue
            $o = @{ ips = @(); apipa = @(); mtu = 0; jumbo = -1; dhcp = $false }
            if ($net) { $o = & $nicOf $net.ifIndex $net.Name; $o.status = [string]$net.Status; $o.mac = ([string]$net.MacAddress).ToUpper().Replace(':', '-') }
            $vlan = 0; try { $v = Hyper-V\Get-VMNetworkAdapterVlan -ManagementOS -VMNetworkAdapterName $h.Name | Select-Object -First 1; if ([string]$v.OperationMode -eq 'Access') { $vlan = [int]$v.AccessVlanId } } catch { }
            $o.name = [string]$h.Name; $o.switch = [string]$h.SwitchName; $o.vlan = $vlan
            [void]$list.Add($o)
        }
        $result.hostNics = @($list)
    }
    Try-Read 'Hyper-V host settings' {
        $vmHost = Hyper-V\Get-VMHost
        $h = @{ vmPath = [string]$vmHost.VirtualMachinePath; vhdPath = [string]$vmHost.VirtualHardDiskPath; migrationOn = [bool]$vmHost.VirtualMachineMigrationEnabled; auth = [string]$vmHost.VirtualMachineMigrationAuthenticationType; max = [int]$vmHost.MaximumVirtualMachineMigrations; maxStorage = [int]$vmHost.MaximumStorageMigrations; useAnyNetwork = [bool]$vmHost.UseAnyNetworkForMigration; performance = ''; enhancedSession = ''; numaSpanning = 'off'; powerPlan = '' }
        if ($vmHost.PSObject.Properties['VirtualMachineMigrationPerformanceOption']) { $h.performance = [string]$vmHost.VirtualMachineMigrationPerformanceOption }
        if ($vmHost.PSObject.Properties['EnableEnhancedSessionMode']) { if ($vmHost.EnableEnhancedSessionMode) { $h.enhancedSession = 'on' } else { $h.enhancedSession = 'off' } }
        if ($vmHost.NumaSpanningEnabled) { $h.numaSpanning = 'on' }
        $h.networks = @(Hyper-V\Get-VMMigrationNetwork -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Subnet })
        $plan = [string](Invoke-Quiet (Join-Path $env:SystemRoot 'System32\powercfg.exe') @('/getactivescheme'))
        if ($plan -match '([0-9a-fA-F-]{36})') { $h.powerPlan = $Matches[1].ToLower() }
        $result.host = $h
    }
    Try-Read 'VMs with a virtual TPM' { $result.vtpmVMs = @(Hyper-V\Get-VM | Where-Object { $s = Hyper-V\Get-VMSecurity -VM $_ -ErrorAction SilentlyContinue; $s -and $s.TpmEnabled } | ForEach-Object { [string]$_.Name }) }
}
Try-Read 'Shielded VM local certificates' {
    $store = 'Cert:\LocalMachine\Shielded VM Local Certificates'
    if (Test-Path -LiteralPath $store) { $result.shieldedCerts = @(Get-ChildItem -LiteralPath $store | ForEach-Object { @{ thumbprint = [string]$_.Thumbprint; subject = [string]$_.Subject; hasPrivateKey = [bool]$_.HasPrivateKey; notAfter = $_.NotAfter.ToString('yyyy-MM-dd') } }) }
}
Try-Read 'iSCSI' {
    $s = $result.iscsi
    $svc = Get-CimInstance -ClassName Win32_Service -Filter "Name='MSiSCSI'"
    if ($svc) { $s.servicePresent = $true; $s.serviceStatus = [string]$svc.State; $s.startType = [string]$svc.StartMode; if ($s.startType -eq 'Auto') { $s.startType = 'Automatic' } }
    foreach ($port in @(Get-InitiatorPort -ErrorAction SilentlyContinue)) { if ([string]$port.ConnectionType -eq 'iSCSI') { $s.port = $true; $s.initiator = [string]$port.NodeAddress } }
    if ($s.serviceStatus -eq 'Running') {
        $sessions = @{}; foreach ($x in @(Get-IscsiSession -ErrorAction SilentlyContinue)) { $sessions[[string]$x.SessionIdentifier] = $x }
        $s.sessions = @(Get-IscsiConnection -ErrorAction SilentlyContinue | ForEach-Object {
            $c = $_; $session = $null
            foreach ($x in $sessions.Values) { if (@(Get-IscsiConnection -IscsiSession $x -ErrorAction SilentlyContinue | Where-Object { [string]$_.ConnectionIdentifier -eq [string]$c.ConnectionIdentifier }).Count) { $session = $x } }
            $target = ''; $persistent = $false; $connected = $true; $sid = ''
            if ($session) { $target = [string]$session.TargetNodeAddress; $persistent = [bool]$session.IsPersistent; $connected = [bool]$session.IsConnected; $sid = [string]$session.SessionIdentifier }
            @{ target = $target; initiatorIp = [string]$c.InitiatorAddress; targetIp = [string]$c.TargetAddress; targetPort = [int]$c.TargetPortNumber; connected = $connected; persistent = $persistent; sessionId = $sid; initiatorPort = [string]$c.InitiatorPortNumber }
        })
    }
    $logins = New-Object System.Collections.ArrayList
    $cimOk = $false
    try {
        $portalIPs = @{}
        foreach ($info in @(Get-CimInstance -Namespace root\wmi -ClassName MSiSCSI_PortalInfoClass -ErrorAction Stop)) {
            foreach ($portal in @($info.PortalInformation)) {
                $ips = @()
                try { if ($portal.IPAddr.TextAddress) { $ips += [string]$portal.IPAddr.TextAddress } } catch { }
                try { if ($portal.IPAddr.IpV4Address) { $n = [uint32]$portal.IPAddr.IpV4Address; $ips += ([string](($n -shr 24) -band 255) + '.' + (($n -shr 16) -band 255) + '.' + (($n -shr 8) -band 255) + '.' + ($n -band 255)); $ips += ([string]($n -band 255) + '.' + (($n -shr 8) -band 255) + '.' + (($n -shr 16) -band 255) + '.' + (($n -shr 24) -band 255)) } } catch { }
                $portalIPs[[string]$portal.Index] = $ips
            }
        }
        $mine = @(Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.IPAddress })
        foreach ($login in @(Get-CimInstance -Namespace root\wmi -ClassName MSiSCSIInitiator_PersistentLoginClass -ErrorAction Stop)) {
            $number = [string]$login.InitiatorPortNumber
            $ip = ''
            if ($portalIPs.ContainsKey($number)) { $ip = [string](@($portalIPs[$number] | Where-Object { $mine -contains $_ }) | Select-Object -First 1) }
            [void]$logins.Add(@{ target = [string]$login.TargetName; targetIp = [string]$login.TargetPortal.Address; targetPort = [int]$login.TargetPortal.Port; initiatorIp = $ip; port = $number })
        }
        $cimOk = $true
    } catch { [void]$warnings.Add('iSCSI persistent logins (CIM): ' + $_.Exception.Message) }
    if (-not $cimOk) {
        $cli = Join-Path $env:SystemRoot 'System32\iscsicli.exe'
        if (Test-Path -LiteralPath $cli) {
            $current = $null
            foreach ($line in (Invoke-Quiet $cli @('ListPersistentTargets'))) {
                if ($line -match '^\s*Target Name\s*:\s*(.+?)\s*$') { if ($current) { [void]$logins.Add($current) }; $current = @{ target = $Matches[1]; targetIp = ''; targetPort = 0; initiatorIp = ''; port = '' }; continue }
                if (-not $current) { continue }
                if ($line -match '^\s*Address and Socket\s*:\s*(\S+)\s+(\d+)') { $current.targetIp = $Matches[1]; $current.targetPort = [int]$Matches[2] }
                elseif ($line -match '^\s*Port Number\s*:\s*(.+?)\s*$') { $current.port = $Matches[1] }
            }
            if ($current) { [void]$logins.Add($current) }
        }
    }
    $s.logins = @($logins)
}
Try-Read 'Disks' { $result.disks = @(Get-Disk | ForEach-Object { @{ number = [int]$_.Number; name = [string]$_.FriendlyName; serial = [string]$_.SerialNumber; uniqueId = [string]$_.UniqueId; sizeBytes = [uint64]$_.Size; bus = [string]$_.BusType; offline = [bool]$_.IsOffline; clustered = [bool]$_.IsClustered; boot = [bool]$_.IsBoot; system = [bool]$_.IsSystem; partitions = [int]$_.NumberOfPartitions } }) }
Try-Read 'MPIO' {
    $m = $result.mpio
    $feature = $null; if (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue) { $feature = Get-WindowsFeature -Name Multipath-IO }
    $m.installed = [bool]($feature -and [string]$feature.InstallState -eq 'Installed')
    if ($m.installed -and (Get-Command Get-MSDSMGlobalDefaultLoadBalancePolicy -ErrorAction SilentlyContinue)) { $m.policy = [string](Get-MSDSMGlobalDefaultLoadBalancePolicy) }
    $mpclaim = Join-Path $env:SystemRoot 'System32\mpclaim.exe'
    if ($m.installed -and (Test-Path -LiteralPath $mpclaim)) {
        $serials = @{}; foreach ($d in @($result.disks)) { if ($d.serial) { $serials[[string]$d.serial] = [string]$d.uniqueId } }
        $numbers = @((Invoke-Quiet $mpclaim @('-s', '-d')) | ForEach-Object { if ($_ -match '^\s*MPIO Disk(\d+)\s+(\d+)\s+Paths\s+(\S+)\s+(.*)$') { @{ n = $Matches[1]; paths = [int]$Matches[2]; policy = $Matches[3]; dsm = $Matches[4].Trim() } } elseif ($_ -match '^\s*MPIO Disk(\d+)') { @{ n = $Matches[1]; paths = 0; policy = ''; dsm = '' } } } | Select-Object -First 64)
        $m.disks = @($numbers | ForEach-Object {
            $lines = Invoke-Quiet $mpclaim @('-s', '-d', [string]$_.n)
            $states = @($lines | ForEach-Object { if ($_ -match '^\s*[0-9a-fA-F]{8,16}\s+(\S+)') { $Matches[1] } })
            $paths = $_.paths; if ($paths -eq 0) { $paths = $states.Count }
            @{ name = ('MPIO Disk' + $_.n); policy = $_.policy; dsm = $_.dsm; paths = $paths; states = $states; uniqueId = '' }
        })
        try {
            foreach ($disk in @(Get-Disk | Where-Object { [string]$_.FriendlyName -match 'Multi-Path|Multipath' -or [string]$_.Path -match 'mpio' })) {
                $match = $m.disks | Where-Object { $_.name -eq ('MPIO Disk' + [string]$disk.Number) } | Select-Object -First 1
                if ($match) { $match.uniqueId = [string]$disk.UniqueId }
            }
        } catch { }
    }
}
Try-Read 'Management network' {
    $r = $result.reach
    $r.domain = [string]$id.domain
    $r.expected = $wantManagement; $r.held = $false
    if ($wantManagement) { $r.held = [bool](Get-NetIPAddress -IPAddress $wantManagement -AddressFamily IPv4 -ErrorAction SilentlyContinue | Select-Object -First 1) }
    $route = Get-NetRoute -DestinationPrefix '0.0.0.0/0' -AddressFamily IPv4 -ErrorAction SilentlyContinue | Sort-Object RouteMetric | Select-Object -First 1
    if ($route) {
        $r.adapter = [string]$route.InterfaceAlias
        $r.address = [string](@(Get-NetIPAddress -InterfaceIndex $route.InterfaceIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object { $_.PrefixOrigin -ne 'WellKnown' } | ForEach-Object { [string]$_.IPAddress + '/' + [string]$_.PrefixLength }) | Select-Object -First 1)
        $r.gateway = [string]$route.NextHop
        try { $r.gatewayOk = [bool](Test-Connection -ComputerName $r.gateway -Count 2 -Quiet -ErrorAction SilentlyContinue) } catch { }
        $r.dnsServers = @(Get-DnsClientServerAddress -InterfaceIndex $route.InterfaceIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue | ForEach-Object { $_.ServerAddresses } | ForEach-Object { [string]$_ })
    }
    if ($id.partOfDomain) {
        try {
            $srv = @(Resolve-DnsName -Name ('_ldap._tcp.dc._msdcs.' + $id.domain) -Type SRV -ErrorAction Stop | Where-Object { $_.NameTarget })
            $r.srvRecords = @($srv | ForEach-Object { [string]$_.NameTarget + ':' + [string]$_.Port })
            $r.dcs = @($srv | Select-Object -First 4 | ForEach-Object {
                $name = [string]$_.NameTarget; $ok = $false; $note = ''
                try { $t = New-Object Net.Sockets.TcpClient; $wait = $t.BeginConnect($name, 389, $null, $null); $ok = $wait.AsyncWaitHandle.WaitOne(3000) -and $t.Connected; $t.Close() } catch { $note = $_.Exception.Message }
                @{ name = $name; ok = [bool]$ok; note = $note }
            })
        } catch { $r.srvError = $_.Exception.Message }
    }
    $r.clusterAddr = @($wantCluster | ForEach-Object { $ok = $false; try { $ok = [bool](Test-Connection -ComputerName $_ -Count 2 -Quiet -ErrorAction SilentlyContinue) } catch { }; @{ name = [string]$_; ok = $ok } })
}
if ($wantPings.Count) {
    $ping = Join-Path $env:SystemRoot 'System32\ping.exe'
    $mine = @(Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.IPAddress })
    $result.pings = @($wantPings | ForEach-Object {
        $o = @{ from = $_.from; to = $_.to; size = $pingSize; ok = $false; note = '' }
        if ($mine -notcontains $_.from) { $o.note = 'This node does not hold ' + $_.from }
        else {
            $lines = Invoke-Quiet $ping @('-n', '2', '-w', '1500', '-f', '-l', [string]$pingSize, '-S', $_.from, $_.to)
            $o.ok = [bool](@($lines | Where-Object { $_ -match 'TTL=' }).Count)
            if (-not $o.ok) { $o.note = [string](@($lines | Where-Object { $_.Trim() } | Select-Object -Skip 1 -First 1)) }
        }
        $o
    })
}
Try-Read 'Cluster' {
    $key = Get-ItemProperty -LiteralPath 'HKLM:\Cluster' -Name ClusterName -ErrorAction SilentlyContinue
    if ($key) { $result.cluster = [string]$key.ClusterName }
    $result.clusterUser = [bool](Get-CimInstance -ClassName Win32_UserAccount -Filter ("LocalAccount=True AND Name='CLIUSR'") -ErrorAction SilentlyContinue)
}
$result.warnings = @($warnings)
ConvertTo-Json -InputObject $result -Depth 7 -Compress
`

const hvCheckClusterBody = `$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Import-Module FailoverClusters
$c = Get-Cluster -Name $clusterName
$result = @{ name = [string]$c.Name; readFrom = [string]$env:COMPUTERNAME; nodes = @(); networks = @(); groups = @(); csvs = @(); quorum = @{} }
$result.nodes = @(Get-ClusterNode -Cluster $clusterName | ForEach-Object { @{ name = [string]$_.Name; state = [string]$_.State } })
$result.networks = @(Get-ClusterNetwork -Cluster $clusterName | ForEach-Object { @{ name = [string]$_.Name; role = [int]$_.Role; state = [string]$_.State; address = [string]$_.Address } })
$result.groups = @(Get-ClusterGroup -Cluster $clusterName | ForEach-Object { @{ name = [string]$_.Name; type = [string]$_.GroupType; state = [string]$_.State; owner = [string]$_.OwnerNode } })
$state = @{}
try { foreach ($s in @(Get-ClusterSharedVolumeState -Cluster $clusterName)) { $k = [string]$s.Name; if (-not $state.ContainsKey($k)) { $state[$k] = @{} }; $state[$k][[string]$s.Node] = [string]$s.StateInfo } } catch { }
$result.csvs = @(Get-ClusterSharedVolume -Cluster $clusterName -ErrorAction SilentlyContinue | ForEach-Object { $per = @{}; if ($state.ContainsKey([string]$_.Name)) { $per = $state[[string]$_.Name] }; @{ name = [string]$_.Name; state = [string]$_.State; owner = [string]$_.OwnerNode; perNode = $per } })
try { $q = Get-ClusterQuorum -Cluster $clusterName; $result.quorum = @{ type = [string]$q.QuorumType; resource = [string]$q.QuorumResource.Name; state = [string]$q.QuorumResource.State } } catch { }
ConvertTo-Json -InputObject $result -Depth 6 -Compress
`
