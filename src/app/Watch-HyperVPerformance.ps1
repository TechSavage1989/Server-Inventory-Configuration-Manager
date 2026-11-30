param(
    [string]$ComputerName = '',
    [int]$IntervalSeconds = 10,
    [int]$ParentProcessId = 0,
    [int]$MaxMinutes = 30,
    [switch]$Once,
    [switch]$CredentialFromInput
)

# Reads live utilization of a Hyper-V host and, when it is a failover cluster
# node, of every node of its cluster: CPU (the hypervisor's own logical
# processor counters), memory, physical network adapters, disk throughput,
# volumes and Cluster Shared Volumes, and each VM's processor load, memory
# and uptime. Read only: it queries CIM classes and calls only the read-only
# Msvm_VirtualSystemManagementService.GetSummaryInformation method. It starts
# nothing on any host and changes nothing. It needs no Hyper-V PowerShell
# module. One line "SIMM-PERF <json>" is written per sample to standard
# output; anything else is a log line. It stops when the parent process ends,
# after -MaxMinutes, or after one sample with -Once. With -CredentialFromInput
# the account arrives as one JSON line on standard input, never on a command
# line. Compatible with Windows PowerShell 3.0 (Windows Server 2012) and later.
#
# Nodes are read side by side, each in its own runspace of one pool inside
# this process (one after another if the pool cannot be used), so a cluster
# takes about as long as its slowest node. While the first sample is taken,
# "SIMM-PERF" lines with progressOnly say which step it is on and lines with
# partial carry the nodes read so far; the second sample follows two seconds
# after the first, because Windows' formatted rate counters read zero the
# first time.

$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

function Write-Line { param([string]$Text) [Console]::Out.WriteLine($Text); [Console]::Out.Flush() }
function Write-Log { param([string]$Message) Write-Line ('{0} {1}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $Message) }

$script:Credential = $null
if ($CredentialFromInput) {
    $line = [Console]::In.ReadLine()
    if ($line) {
        $account = ConvertFrom-Json -InputObject $line
        if ($account.user) {
            $secure = ConvertTo-SecureString -String ([string]$account.password) -AsPlainText -Force
            $script:Credential = New-Object System.Management.Automation.PSCredential([string]$account.user, $secure)
        }
        $account = $null
    }
    $line = $null
}

$script:Virtualization = 'root\virtualization\v2'
$script:Nodes = @{}
$script:Warnings = New-Object System.Collections.ArrayList

function Add-Warning { param([string]$Text) if (-not $script:Warnings.Contains($Text)) { [void]$script:Warnings.Add($Text) } }

function Test-ThisComputer {
    param([string]$Name)
    if (-not $Name -or $Name -eq '.' -or $Name -eq 'localhost') { return $true }
    return ($Name.Split('.')[0] -ieq $env:COMPUTERNAME)
}

# Opens a CIM session to a node (WinRM, then DCOM), or $null for this
# computer.
function Open-Node {
    param([string]$Name)
    if (Test-ThisComputer $Name) { return $null }
    $arguments = @{ ComputerName = $Name; ErrorAction = 'Stop' }
    if ($script:Credential) { $arguments.Credential = $script:Credential }
    try {
        return New-CimSession @arguments
    } catch {
        $wsman = $_.Exception.Message
        try {
            $arguments.SessionOption = New-CimSessionOption -Protocol Dcom
            return New-CimSession @arguments
        } catch {
            throw ('could not connect to ' + $Name + ': ' + $wsman)
        }
    }
}

function Get-NodeCim {
    param($Node, [string]$Namespace, [string]$Class, [string]$Filter = '')
    $arguments = @{ Namespace = $Namespace; ClassName = $Class; ErrorAction = 'Stop' }
    if ($Filter) { $arguments.Filter = $Filter }
    if ($Node.Session) { $arguments.CimSession = $Node.Session }
    return @(Get-CimInstance @arguments)
}

function Get-OptionalNodeCim {
    param($Node, [string]$Namespace, [string]$Class, [string]$Filter = '')
    try { return Get-NodeCim -Node $Node -Namespace $Namespace -Class $Class -Filter $Filter } catch { return @() }
}

function Get-Number { param($Value) if ($null -eq $Value) { return 0 } try { return [double]$Value } catch { return 0 } }

# Adapter instances that only repeat traffic already counted on the physical
# adapters: host virtual adapters, team (multiplexor) adapters, tunnels and
# loopback.
function Test-RepeatedAdapter {
    param([string]$Name)
    return ($Name -match '(?i)Hyper-V Virtual Ethernet|vEthernet|Multiplexor|isatap|teredo|6to4|Loopback|Kernel Debug|IP-HTTPS|WAN Miniport|Pseudo')
}

$script:VmStates = @{ '2' = 'running'; '3' = 'off'; '6' = 'saved'; '9' = 'paused'; '10' = 'starting'; '32768' = 'paused'; '32769' = 'saved'; '32770' = 'starting'; '32771' = 'saving'; '32773' = 'saving'; '32774' = 'stopping'; '32776' = 'pausing'; '32777' = 'resuming' }
$script:Heartbeats = @{ '2' = 'ok'; '3' = 'degraded'; '6' = 'error'; '7' = 'error'; '12' = 'noContact'; '13' = 'lostCommunication'; '15' = 'paused' }

function Read-Vms {
    param($Node)
    $service = Get-NodeCim -Node $Node -Namespace $script:Virtualization -Class 'Msvm_VirtualSystemManagementService' | Select-Object -First 1
    if (-not $service) { return @() }
    # 0 Name, 1 ElementName, 4 NumberOfProcessors, 100 EnabledState,
    # 101 ProcessorLoad, 103 MemoryUsage, 104 Heartbeat, 105 UpTime,
    # 112 MemoryAvailable.
    $requested = [uint32[]]@(0, 1, 4, 100, 101, 103, 104, 105, 112)
    $arguments = @{ InputObject = $service; MethodName = 'GetSummaryInformation'; Arguments = @{ RequestedInformation = $requested }; ErrorAction = 'Stop' }
    if ($Node.Session) { $arguments.CimSession = $Node.Session }
    $result = Invoke-CimMethod @arguments
    $summaries = @($result.SummaryInformation)
    if ($summaries.Count -eq 0) {
        # Some hosts return nothing without the VMs' settings: pass them.
        $settings = @(Get-NodeCim -Node $Node -Namespace $script:Virtualization -Class 'Msvm_VirtualSystemSettingData' -Filter "VirtualSystemType='Microsoft:Hyper-V:System:Realized'")
        if ($settings.Count -gt 0) {
            $arguments.Arguments = @{ RequestedInformation = $requested; SettingData = [ciminstance[]]$settings }
            $result = Invoke-CimMethod @arguments
            $summaries = @($result.SummaryInformation)
        }
    }
    $list = New-Object System.Collections.ArrayList
    foreach ($summary in $summaries) {
        $id = [string]$summary.Name
        if ($id -notmatch '^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$') { continue }
        $state = $script:VmStates[[string]$summary.EnabledState]
        if (-not $state) { $state = 'other' }
        $heartbeat = $script:Heartbeats[[string]$summary.Heartbeat]
        if (-not $heartbeat) { $heartbeat = '' }
        [void]$list.Add(@{
            id = $id.ToUpperInvariant(); name = [string]$summary.ElementName; host = $Node.Name; state = $state
            vcpus = [int](Get-Number $summary.NumberOfProcessors); cpuPercent = [double](Get-Number $summary.ProcessorLoad)
            memoryMB = [double](Get-Number $summary.MemoryUsage); memoryAvailablePercent = [double](Get-Number $summary.MemoryAvailable)
            uptimeSeconds = [math]::Floor((Get-Number $summary.UpTime) / 1000); heartbeat = $heartbeat
        })
    }
    return $list.ToArray()
}

function Read-Node {
    param($Node, [bool]$WithVolumes)
    $out = @{ name = $Node.Name; state = 'up'; error = '' }
    try {
        if (-not $Node.Ready) {
            $Node.Session = Open-Node $Node.Name
            $Node.Ready = $true
        }
        if (-not $Node.Static) {
            $cs = Get-NodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_ComputerSystem' | Select-Object -First 1
            $Node.Static = @{ logicalProcessors = [int](Get-Number $cs.NumberOfLogicalProcessors); memoryTotal = [double](Get-Number $cs.TotalPhysicalMemory); model = (([string]$cs.Manufacturer + ' ' + [string]$cs.Model).Trim()) }
        }
        $out.logicalProcessors = $Node.Static.logicalProcessors
        $out.model = $Node.Static.model
        $cpu = Get-OptionalNodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_PerfFormattedData_HvStats_HyperVHypervisorLogicalProcessor' -Filter "Name='_Total'" | Select-Object -First 1
        if ($cpu) {
            $out.cpuPercent = [double](Get-Number $cpu.PercentTotalRunTime); $out.cpuSource = 'hypervisor'
        } else {
            $cpu = Get-NodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_PerfFormattedData_PerfOS_Processor' -Filter "Name='_Total'" | Select-Object -First 1
            $out.cpuPercent = [double](Get-Number $cpu.PercentProcessorTime); $out.cpuSource = 'windows'
        }
        $os = Get-NodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_OperatingSystem' | Select-Object -First 1
        $out.memoryTotal = [double](Get-Number $os.TotalVisibleMemorySize) * 1024
        $out.memoryFree = [double](Get-Number $os.FreePhysicalMemory) * 1024
        if ($out.memoryTotal -le 0) { $out.memoryTotal = $Node.Static.memoryTotal }
        $out.osName = [string]$os.Caption
        $out.bootTime = ''
        try { if ($os.LastBootUpTime) { $out.bootTime = ([datetime]$os.LastBootUpTime).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ') } } catch { }
        $rx = 0.0; $tx = 0.0; $link = 0.0
        $adapters = New-Object System.Collections.ArrayList
        foreach ($nic in (Get-OptionalNodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_PerfFormattedData_Tcpip_NetworkInterface')) {
            $name = [string]$nic.Name
            if (Test-RepeatedAdapter $name) { continue }
            $r = Get-Number $nic.BytesReceivedPersec; $t = Get-Number $nic.BytesSentPersec; $b = Get-Number $nic.CurrentBandwidth
            $rx += $r; $tx += $t; $link += $b
            [void]$adapters.Add(@{ name = $name; rxBps = $r; txBps = $t; linkBps = $b })
        }
        $out.netRxBps = $rx; $out.netTxBps = $tx; $out.netLinkBps = $link; $out.adapters = $adapters.ToArray()
        $disk = Get-OptionalNodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_PerfFormattedData_PerfDisk_PhysicalDisk' -Filter "Name='_Total'" | Select-Object -First 1
        if ($disk) { $out.diskReadBps = [double](Get-Number $disk.DiskReadBytesPersec); $out.diskWriteBps = [double](Get-Number $disk.DiskWriteBytesPersec) }
        if ($WithVolumes) {
            $volumes = New-Object System.Collections.ArrayList
            foreach ($volume in (Get-OptionalNodeCim -Node $Node -Namespace 'root\cimv2' -Class 'Win32_Volume' -Filter 'DriveType=3')) {
                $path = [string]$volume.Name
                if (-not $path -or $path -like '\\?\*') { continue }
                [void]$volumes.Add(@{ path = $path; label = [string]$volume.Label; fileSystem = [string]$volume.FileSystem; capacity = [double](Get-Number $volume.Capacity); free = [double](Get-Number $volume.FreeSpace); csv = ([string]$volume.FileSystem -ieq 'CSVFS' -or $path -like '*\ClusterStorage\*') })
            }
            $out.volumes = $volumes.ToArray()
        }
        try {
            $out.vms = @(Read-Vms $Node)
        } catch {
            $out.vms = @()
            $message = $_.Exception.Message
            if ($message -match '(?i)invalid namespace|not found|0x8004100E') { $out.hyperVMissing = $true } else { $out.vmError = $message }
        }
    } catch {
        $out.state = 'unreachable'
        $out.error = $_.Exception.Message
        if ($Node.Session) { Remove-CimSession -CimSession $Node.Session -ErrorAction SilentlyContinue }
        $Node.Session = $null; $Node.Ready = $false
    }
    return $out
}

# The cluster this host belongs to and its nodes, read again every few
# minutes so a node that joins is picked up.
function Read-Cluster {
    param($Entry)
    $result = @{ name = ''; nodes = @() }
    $cluster = Get-OptionalNodeCim -Node $Entry -Namespace 'root\MSCluster' -Class 'MSCluster_Cluster' | Select-Object -First 1
    if (-not $cluster) { return $result }
    $result.name = [string]$cluster.Name
    $states = @{ '0' = 'up'; '1' = 'down'; '2' = 'paused'; '3' = 'joining' }
    $nodes = New-Object System.Collections.ArrayList
    foreach ($node in (Get-OptionalNodeCim -Node $Entry -Namespace 'root\MSCluster' -Class 'MSCluster_Node')) {
        $state = $states[[string]$node.State]
        if (-not $state) { $state = 'unknown' }
        [void]$nodes.Add(@{ name = [string]$node.Name; state = $state })
    }
    $result.nodes = $nodes.ToArray()
    return $result
}

function Write-Sample { param($Line) Write-Line ('SIMM-PERF ' + (ConvertTo-Json -InputObject $Line -Depth 6 -Compress)) }
function Write-Step {
    param([string]$Step, [int]$Done = 0, [int]$Total = 0)
    Write-Sample @{ progressOnly = $true; progress = @{ step = $Step; done = $Done; total = $Total } }
}

# The functions a node read needs, copied into each runspace of the pool.
$script:ReaderFunctions = @('Test-ThisComputer', 'Open-Node', 'Get-NodeCim', 'Get-OptionalNodeCim', 'Get-Number', 'Test-RepeatedAdapter', 'Read-Vms', 'Read-Node')
$script:Pool = $null
$script:ReaderScript = ''
$script:Serial = $false

function Open-ReaderPool {
    $text = New-Object System.Text.StringBuilder
    [void]$text.AppendLine('param($Node, $WithVolumes, $Credential, $VmStates, $Heartbeats)')
    [void]$text.AppendLine('$ErrorActionPreference = ''Stop''')
    [void]$text.AppendLine('$script:Credential = $Credential; $script:Virtualization = ''root\virtualization\v2''; $script:VmStates = $VmStates; $script:Heartbeats = $Heartbeats')
    foreach ($name in $script:ReaderFunctions) {
        [void]$text.AppendLine('function ' + $name + ' {' + (Get-Item ('function:' + $name)).Definition + '}')
    }
    [void]$text.AppendLine('Read-Node $Node ([bool]$WithVolumes)')
    $script:ReaderScript = $text.ToString()
    $pool = [runspacefactory]::CreateRunspacePool(1, 8)
    $pool.Open()
    $script:Pool = $pool
}

function Close-ReaderPool {
    if ($script:Pool) { try { $script:Pool.Close(); $script:Pool.Dispose() } catch { } }
    $script:Pool = $null
}

# Reads every item of $Pending (a node and its slot in $Work) and puts the
# result in the item. During the first sample it says how many are done and
# writes the nodes read so far.
function Read-Nodes {
    param($Pending, [bool]$WithVolumes, [bool]$First, $Work, $Partial)
    $total = @($Work).Count
    $done = $total - @($Pending).Count
    if (-not $script:Serial -and @($Pending).Count -gt 0) {
        try {
            if (-not $script:Pool) { Open-ReaderPool }
            foreach ($item in $Pending) {
                $shell = [powershell]::Create()
                $shell.RunspacePool = $script:Pool
                [void]$shell.AddScript($script:ReaderScript).AddArgument($item.node).AddArgument($WithVolumes).AddArgument($script:Credential).AddArgument($script:VmStates).AddArgument($script:Heartbeats)
                $item.shell = $shell
                $item.handle = $shell.BeginInvoke()
            }
            while ($true) {
                $left = 0
                foreach ($item in $Pending) {
                    if ($item.result -or -not $item.shell) { continue }
                    if (-not $item.handle.IsCompleted) { $left++; continue }
                    $shell = $item.shell
                    $item.shell = $null
                    try {
                        $output = @($shell.EndInvoke($item.handle))
                    } finally {
                        $shell.Dispose()
                    }
                    $value = $null
                    if ($output.Count -gt 0) { $value = $output[$output.Count - 1] }
                    if ($value -and $value.PSObject.BaseObject -is [hashtable]) { $value = $value.PSObject.BaseObject }
                    if (-not ($value -is [hashtable])) { throw ('the read of ' + $item.node.Name + ' returned nothing') }
                    $item.result = $value
                    $done++
                    if ($First) { Write-Step 'nodes' $done $total; & $Partial }
                }
                if ($left -eq 0) { break }
                Start-Sleep -Milliseconds 150
            }
            return
        } catch {
            Write-Log ('Reading the nodes side by side did not work, reading them one after another: ' + $_.Exception.Message)
            $script:Serial = $true
            foreach ($item in $Pending) {
                if ($item.shell) { try { $item.shell.Stop(); $item.shell.Dispose() } catch { } ; $item.shell = $null }
            }
            Close-ReaderPool
        }
    }
    foreach ($item in $Pending) {
        if ($item.result) { continue }
        $item.result = Read-Node $item.node $WithVolumes
        $done++
        if ($First) { Write-Step 'nodes' $done $total; & $Partial }
    }
}

function Test-ParentAlive {
    if ($ParentProcessId -le 0) { return $true }
    try { [void][Diagnostics.Process]::GetProcessById($ParentProcessId); return $true } catch { return $false }
}

$entryName = $ComputerName
if (-not $entryName) { $entryName = $env:COMPUTERNAME }
$entry = @{ Name = $entryName; Session = $null; Ready = $false; Static = $null }
Write-Step 'connect'
try {
    $entry.Session = Open-Node $entryName
    $entry.Ready = $true
} catch {
    Write-Line ('SIMM-PERF ' + (ConvertTo-Json -InputObject @{ at = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); entry = $entryName; fatal = $_.Exception.Message } -Compress))
    exit 2
}
# Name the entry node by its own computer name, so a host typed by address
# or full name matches its name in the cluster.
try {
    $own = Get-NodeCim -Node $entry -Namespace 'root\cimv2' -Class 'Win32_ComputerSystem' | Select-Object -First 1
    if ($own -and $own.Name) { $entry.Name = [string]$own.Name }
} catch { }
$script:Nodes[$entry.Name.Split('.')[0].ToUpperInvariant()] = $entry
$clusterInfo = @{ name = ''; nodes = @() }
$started = Get-Date
$sample = 0
$lastCluster = [datetime]::MinValue
while ($true) {
    $tick = Get-Date
    if (($tick - $lastCluster).TotalMinutes -ge 2) {
        if ($sample -eq 0) { Write-Step 'cluster' }
        $clusterInfo = Read-Cluster $entry
        $lastCluster = $tick
        foreach ($member in $clusterInfo.nodes) {
            $key = $member.name.Split('.')[0].ToUpperInvariant()
            if (-not $script:Nodes.ContainsKey($key)) {
                $script:Nodes[$key] = @{ Name = $member.name; Session = $null; Ready = $false; Static = $null }
            }
        }
    }
    $withVolumes = ($sample % 6 -eq 0)
    $work = New-Object System.Collections.ArrayList
    foreach ($key in @($script:Nodes.Keys | Sort-Object)) {
        $node = $script:Nodes[$key]
        $member = $clusterInfo.nodes | Where-Object { $_.name.Split('.')[0] -ieq $key } | Select-Object -First 1
        $item = @{ node = $node; member = $member; result = $null; shell = $null; handle = $null }
        if ($member -and $member.state -eq 'down') {
            $item.result = @{ name = $node.Name; state = 'down'; error = 'The cluster reports this node as down.' }
        }
        [void]$work.Add($item)
    }
    # The hosts read so far, in node order; with $All every node (a node
    # still being read is left out of a partial line).
    $collect = {
        $list = New-Object System.Collections.ArrayList
        foreach ($item in $work) {
            if (-not $item.result) { continue }
            $read = $item.result
            if ($item.member -and $read.state -eq 'up' -and $item.member.state -ne 'up') { $read.state = $item.member.state }
            [void]$list.Add($read)
        }
        return , $list.ToArray()
    }
    $partial = {
        $hostsSoFar = & $collect
        Write-Sample @{ at = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); entry = $entryName; entryHost = $entry.Name; cluster = $clusterInfo.name; sample = $sample; volumes = $withVolumes; hosts = $hostsSoFar; warnings = $script:Warnings.ToArray(); partial = $true }
    }
    $pending = @($work | Where-Object { -not $_.result })
    if ($sample -eq 0) { Write-Step 'nodes' ($work.Count - $pending.Count) $work.Count }
    Read-Nodes -Pending $pending -WithVolumes $withVolumes -First ($sample -eq 0) -Work $work -Partial $partial
    $hosts = & $collect
    $line = @{ at = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); entry = $entryName; entryHost = $entry.Name; cluster = $clusterInfo.name; sample = $sample; volumes = $withVolumes; hosts = $hosts; warnings = $script:Warnings.ToArray() }
    Write-Sample $line
    $sample++
    if ($Once) { break }
    if (-not (Test-ParentAlive)) { break }
    if ($MaxMinutes -gt 0 -and ((Get-Date) - $started).TotalMinutes -ge $MaxMinutes) { break }
    $every = $IntervalSeconds
    if ($sample -eq 1 -and $every -gt 2) { $every = 2 }
    $wait = $every - ((Get-Date) - $tick).TotalSeconds
    if ($wait -gt 0) { Start-Sleep -Milliseconds ([int]($wait * 1000)) }
}
Close-ReaderPool
foreach ($node in $script:Nodes.Values) { if ($node.Session) { Remove-CimSession -CimSession $node.Session -ErrorAction SilentlyContinue } }
