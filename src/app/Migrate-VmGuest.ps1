<#
Guest pre-flight and post-cutover fix-up for a Windows computer moving to a
new platform: VMware, Hyper-V or physical to Hyper-V, Scale Computing
HyperCore, Nutanix AHV, Proxmox VE, Azure, Amazon EC2 or a physical server. Embedded in Server Inventory and
Migration Manager and run by it; Windows PowerShell 3.0 compatible.

Modes
  Capture          Records this VM's network, disk, driver and platform state
                   before cutover (read-only).
  Status           Reads the current state and compares it with the capture
                   (read-only).
  ApplyNetwork     Puts captured static IP settings on chosen new adapters.
                   The adapter's current settings are saved first.
  UndoNetwork      Restores the settings saved by the last ApplyNetwork.
  RemoveGhostNics  Removes chosen network adapters that are no longer present
                   (the old platform's adapters).
  RemoveVmwareTools Uninstalls VMware Tools with its own uninstaller. When the
                   uninstaller refuses (it does outside VMware: its custom
                   actions need the VMware host), turns its services and
                   drivers off, removes hidden VMware devices, then removes
                   what is left: its services and drivers, driver packages,
                   Windows Installer and uninstall entries, its registry key
                   and its Program Files folder. Every value is saved and every
                   key exported first.
  OnlineDisks      Brings chosen offline or read-only disks online.
  AutoFixup        After a cutover, on the new VM, with no choices to make:
                   removes the hidden old-platform adapters, puts the
                   recorded static IP settings on the new adapters (matched by
                   the MAC addresses the host reports), brings offline data
                   disks online, removes VMware Tools and asks Windows to
                   activate. Each step reports done, skipped, warning or
                   failed; only a network failure fails the fix-up. Refuses to
                   run on VMware.
  RoleCheck        After a cutover, on the new VM (read-only): whether SQL
                   Server and the domain controller roles came up: services,
                   SQL Server's error log since it started, database states, a
                   test query per database, DBCC CHECKDB PHYSICAL_ONLY of the
                   system databases when the plan asks, dcdiag, repadmin,
                   SYSVOL, DNS, the time source and USN rollback events.
                   Changes nothing.
  SqlMemory        On the new VM: sets one SQL Server instance's maximum memory
                   to the value the role checks offered, only while it still
                   holds the value they read and the account is a sysadmin.
  SqlMemoryRestart Without a SQL Server login: refuses while anything outside
                   the VM is connected to SQL Server, restarts the instance
                   once in single-user mode open only to this script (as the
                   local administrator, Microsoft's documented recovery), sets
                   the maximum memory, and always restarts it normally again,
                   with SQL Server Agent as it was, and checks it listens.
  SaveBitLocker    Before removing a virtual TPM: writes every BitLocker
                   volume's recovery password to a file in ExportPath (never
                   to the log) and suspends BitLocker until it is resumed.

Every changing mode acts only on items named in the plan file, re-checks
each one first, and stops at the first failure.

The application runs this script on this computer, or sends its text to
another Windows computer through Invoke-GuestRemote.ps1 (PowerShell remoting
or PowerShell Direct), so nothing has to be copied into or installed in the
machine being moved.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidateSet('Capture', 'Status', 'ApplyNetwork', 'UndoNetwork', 'RemoveGhostNics', 'RemoveVmwareTools', 'OnlineDisks', 'SaveBitLocker', 'Activate', 'AutoFixup', 'RoleCheck', 'SqlMemory', 'SqlMemoryRestart')]
    [string]$Mode,
    [Parameter(Mandatory = $true)][string]$WorkPath,
    [Parameter(Mandatory = $true)][string]$ResultPath,
    [string]$PlanPath = '',
    [string]$ExportPath = '',
    # Set by Invoke-GuestRemote.ps1, which runs this script's text inside
    # another computer through PowerShell remoting or PowerShell Direct: the
    # result file is still written, but the script does not call exit, which
    # would end the remote session's pipeline.
    [switch]$Embedded
)

$ErrorActionPreference = 'Stop'
$script:EngineVersion = 1
$script:CaptureName = 'Guest-Capture.json'
$script:RollbackName = 'Network-Rollback.json'

# Subnet masks are shown in full (owner, 2026-11-28): 10.0.0.11 / 255.255.255.0 (/24).
function Format-AddressWithMask {
    param([string]$Address, $PrefixLength)
    $prefix = -1
    if (-not [int]::TryParse([string]$PrefixLength, [ref]$prefix)) { return $Address }
    if ($Address -match ':' -or $prefix -lt 0 -or $prefix -gt 32) { return ($Address + '/' + $prefix) }
    $octets = @()
    for ($i = 0; $i -lt 4; $i++) {
        $bits = [Math]::Min(8, [Math]::Max(0, $prefix - (8 * $i)))
        $octets += [string](256 - [Math]::Pow(2, 8 - $bits))
    }
    return ($Address + ' / ' + ($octets -join '.') + ' (/' + $prefix + ')')
}

function Write-GuestLog {
    param([string]$Message, [string]$Level = 'INFO')
    $line = (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' [' + $Level + '] ' + $Message
    # Straight to standard output: Write-Output would become part of the
    # calling function's return value.
    [Console]::Out.WriteLine($line)
    [Console]::Out.Flush()
    try { Add-Content -LiteralPath (Join-Path $WorkPath 'Guest-Migration.log') -Value $line -Encoding UTF8 } catch { }
}

function Write-JsonFile {
    param([string]$Path, [object]$Value)
    $json = $Value | ConvertTo-Json -Depth 8
    $encoding = New-Object System.Text.UTF8Encoding($false)
    $temporary = $Path + '.tmp'
    [IO.File]::WriteAllText($temporary, $json, $encoding)
    if (Test-Path -LiteralPath $Path) { Remove-Item -LiteralPath $Path -Force }
    Move-Item -LiteralPath $temporary -Destination $Path
}

function Read-JsonFile {
    param([string]$Path)
    $text = [IO.File]::ReadAllText($Path)
    if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
    return ($text | ConvertFrom-Json)
}

function Get-RegistryValue {
    param([string]$Path, [string]$Name)
    try { return (Get-ItemProperty -LiteralPath $Path -Name $Name -ErrorAction Stop).$Name } catch { return $null }
}

# SetupAPI access for network adapters that are no longer present. PowerShell
# 3.0 has no PnpDevice module, so this lists and removes devices directly.
$script:DeviceHelperLoaded = $false
function Initialize-DeviceHelper {
    if ($script:DeviceHelperLoaded) { return }
    Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class SicmNetDevices {
    [StructLayout(LayoutKind.Sequential)]
    struct SP_DEVINFO_DATA { public int cbSize; public Guid ClassGuid; public int DevInst; public IntPtr Reserved; }
    const int DIGCF_PRESENT = 0x2;
    const int SPDRP_DEVICEDESC = 0x0;
    const int SPDRP_FRIENDLYNAME = 0xC;
    static readonly IntPtr INVALID_HANDLE_VALUE = new IntPtr(-1);
    static Guid NetClass = new Guid("4d36e972-e325-11ce-bfc1-08002be10318");
    [DllImport("setupapi.dll", SetLastError = true)]
    static extern IntPtr SetupDiGetClassDevs(ref Guid classGuid, IntPtr enumerator, IntPtr parent, int flags);
    [DllImport("setupapi.dll", SetLastError = true)]
    static extern bool SetupDiEnumDeviceInfo(IntPtr set, int index, ref SP_DEVINFO_DATA data);
    [DllImport("setupapi.dll", SetLastError = true, CharSet = CharSet.Unicode)]
    static extern bool SetupDiGetDeviceInstanceId(IntPtr set, ref SP_DEVINFO_DATA data, StringBuilder id, int size, out int required);
    [DllImport("setupapi.dll", SetLastError = true, CharSet = CharSet.Unicode)]
    static extern bool SetupDiGetDeviceRegistryProperty(IntPtr set, ref SP_DEVINFO_DATA data, int property, out int type, byte[] buffer, int size, out int required);
    [DllImport("setupapi.dll", SetLastError = true)]
    static extern bool SetupDiRemoveDevice(IntPtr set, ref SP_DEVINFO_DATA data);
    [DllImport("setupapi.dll", SetLastError = true)]
    static extern bool SetupDiDestroyDeviceInfoList(IntPtr set);

    static string Property(IntPtr set, ref SP_DEVINFO_DATA data, int property) {
        byte[] buffer = new byte[2048]; int type, required;
        if (!SetupDiGetDeviceRegistryProperty(set, ref data, property, out type, buffer, buffer.Length, out required)) { return ""; }
        return Encoding.Unicode.GetString(buffer, 0, Math.Max(0, required - 2)).TrimEnd('\0');
    }
    static List<string[]> Read(bool presentOnly) { return Read(NetClass, presentOnly); }
    static List<string[]> Read(Guid deviceClass, bool presentOnly) {
        List<string[]> result = new List<string[]>();
        IntPtr set = SetupDiGetClassDevs(ref deviceClass, IntPtr.Zero, IntPtr.Zero, presentOnly ? DIGCF_PRESENT : 0);
        if (set == INVALID_HANDLE_VALUE) { throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error()); }
        try {
            SP_DEVINFO_DATA data = new SP_DEVINFO_DATA(); data.cbSize = Marshal.SizeOf(typeof(SP_DEVINFO_DATA));
            for (int index = 0; SetupDiEnumDeviceInfo(set, index, ref data); index++) {
                StringBuilder id = new StringBuilder(1024); int required;
                if (!SetupDiGetDeviceInstanceId(set, ref data, id, id.Capacity, out required)) { continue; }
                string name = Property(set, ref data, SPDRP_FRIENDLYNAME);
                if (name.Length == 0) { name = Property(set, ref data, SPDRP_DEVICEDESC); }
                result.Add(new string[] { id.ToString(), name });
            }
        } finally { SetupDiDestroyDeviceInfoList(set); }
        return result;
    }
    // Returns instance ID and description of network adapters that are installed but not present.
    public static List<string[]> NonPresent() {
        HashSet<string> present = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        foreach (string[] item in Read(true)) { present.Add(item[0]); }
        List<string[]> result = new List<string[]>();
        foreach (string[] item in Read(false)) { if (!present.Contains(item[0])) { result.Add(item); } }
        return result;
    }
    // Returns instance ID and description of devices of one class that are installed but not present.
    public static List<string[]> NonPresentIn(string deviceClass) {
        Guid cls = new Guid(deviceClass);
        HashSet<string> present = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        foreach (string[] item in Read(cls, true)) { present.Add(item[0]); }
        List<string[]> result = new List<string[]>();
        foreach (string[] item in Read(cls, false)) { if (!present.Contains(item[0])) { result.Add(item); } }
        return result;
    }
    // Removes one non-present network adapter by instance ID.
    public static void Remove(string instanceId) { RemoveIn(NetClass.ToString(), instanceId); }
    // Removes one non-present device of one class by instance ID; a present device is never removed.
    public static void RemoveIn(string deviceClass, string instanceId) {
        Guid cls = new Guid(deviceClass);
        HashSet<string> present = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        foreach (string[] item in Read(cls, true)) { present.Add(item[0]); }
        if (present.Contains(instanceId)) { throw new InvalidOperationException("The device is present and was not removed."); }
        IntPtr set = SetupDiGetClassDevs(ref cls, IntPtr.Zero, IntPtr.Zero, 0);
        if (set == INVALID_HANDLE_VALUE) { throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error()); }
        try {
            SP_DEVINFO_DATA data = new SP_DEVINFO_DATA(); data.cbSize = Marshal.SizeOf(typeof(SP_DEVINFO_DATA));
            for (int index = 0; SetupDiEnumDeviceInfo(set, index, ref data); index++) {
                StringBuilder id = new StringBuilder(1024); int required;
                if (!SetupDiGetDeviceInstanceId(set, ref data, id, id.Capacity, out required)) { continue; }
                if (!string.Equals(id.ToString(), instanceId, StringComparison.OrdinalIgnoreCase)) { continue; }
                if (!SetupDiRemoveDevice(set, ref data)) { throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error()); }
                return;
            }
        } finally { SetupDiDestroyDeviceInfoList(set); }
        throw new InvalidOperationException("The device was not found.");
    }
}
'@
    $script:DeviceHelperLoaded = $true
}

function Get-Platform {
    $system = Get-CimInstance -ClassName Win32_ComputerSystem
    $bios = Get-CimInstance -ClassName Win32_BIOS
    $assetTag = ''
    try { $assetTag = [string](@(Get-CimInstance -ClassName Win32_SystemEnclosure -ErrorAction Stop)[0].SMBIOSAssetTag) } catch { }
    $text = ([string]$system.Manufacturer + ' ' + [string]$system.Model + ' ' + [string]$bios.Manufacturer + ' ' + [string]$bios.Version)
    $virtual = $true
    $name = 'Other virtual machine'
    if ($text -match 'VMware') { $name = 'VMware' }
    elseif ($text -match 'Scale Computing|HyperCore') { $name = 'Scale Computing HyperCore' }
    elseif ($text -match 'Nutanix') { $name = 'Nutanix AHV' }
    elseif ($text -match 'Amazon EC2' -or ($text -match 'Xen' -and $text -match 'Amazon')) { $name = 'Amazon EC2' }
    elseif ($text -match 'Microsoft Corporation' -and [string]$system.Model -match 'Virtual') {
        # Azure marks its VMs with this chassis asset tag.
        if ($assetTag -eq '7783-7084-3265-9085-8269-3286-77') { $name = 'Microsoft Azure' } else { $name = 'Hyper-V' }
    }
    elseif ($text -match 'Proxmox') { $name = 'Proxmox VE' }
    elseif ($text -match 'QEMU|KVM|Red Hat|oVirt|Bochs') { $name = 'KVM (for example Proxmox VE)' }
    elseif ($text -match 'Xen') { $name = 'Xen' }
    elseif ($text -match 'VirtualBox|Parallels' -or [string]$system.Model -match 'Virtual') { $name = 'Other virtual machine' }
    else { $name = 'Physical computer'; $virtual = $false }
    return [pscustomobject]@{ Name = $name; Virtual = $virtual; Manufacturer = [string]$system.Manufacturer; Model = [string]$system.Model }
}

function Get-DriverStoreStatus {
    $repository = Join-Path $env:SystemRoot 'System32\DriverStore\FileRepository'
    $names = @()
    try { $names = @(Get-ChildItem -LiteralPath $repository -Directory -ErrorAction Stop | ForEach-Object { $_.Name.ToLowerInvariant() }) } catch { }
    $has = { param($prefix) [bool](@($names | Where-Object { $_.StartsWith($prefix) }).Count) }
    return [pscustomobject]@{
        VirtIOStorage = ((& $has 'viostor.inf_') -or (& $has 'vioscsi.inf_'))
        VirtIONetwork = (& $has 'netkvm.inf_')
        HyperVStorage = (& $has 'storvsc.inf_')
        HyperVNetwork = (& $has 'netvsc.inf_')
        AwsEna        = (& $has 'ena.inf_')
        AwsNvme       = ((& $has 'awsnvme.inf_') -or (& $has 'stornvme.inf_'))
        AzureAgent    = [bool](Get-Service -Name 'WindowsAzureGuestAgent' -ErrorAction SilentlyContinue)
        StorageControllers = @(Get-CimInstance -ClassName Win32_SCSIController -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Name } | Sort-Object -Unique)
    }
}

# What each migration target needs from this Windows installation before
# cutover, from the drivers in the driver store. One line per target.
function Get-TargetChecks {
    param([object]$State)
    $d = $State.Drivers
    $checks = New-Object System.Collections.ArrayList
    $add = { param($Target, $Ok, $Good, $Bad) [void]$checks.Add([pscustomobject]@{ Target = $Target; Severity = $(if ($Ok) { 'good' } else { 'warning' }); Message = $(if ($Ok) { $Good } else { $Bad }) }) }
    $hyperv = ($d.HyperVStorage -and $d.HyperVNetwork)
    $virtio = ($d.VirtIOStorage -and $d.VirtIONetwork)
    & $add 'hyperv' $hyperv 'Hyper-V storage and network drivers are built into this Windows version.' 'Hyper-V drivers were not found in the driver store. Older Windows versions need Hyper-V Integration Services installed before cutover.'
    & $add 'scale' $virtio 'VirtIO storage and network drivers are in the driver store, as HyperCore needs.' 'VirtIO drivers are not installed. Install the Scale Computing guest tools before cutover.'
    & $add 'nutanix' $virtio 'VirtIO storage and network drivers are in the driver store, as Nutanix AHV needs.' 'VirtIO drivers are not installed. Install the Nutanix VirtIO drivers before cutover, or let Nutanix Move install them.'
    & $add 'proxmox' $virtio 'VirtIO storage and network drivers are in the driver store, as Proxmox VE needs for VirtIO disks and adapters.' 'VirtIO drivers are not installed. Install the virtio-win drivers before cutover, or start the VM on SATA and e1000 and switch after installing them.'
    $azure = $hyperv
    $azureText = 'Hyper-V drivers are present, which Azure uses.'
    if ($hyperv -and -not $d.AzureAgent) { $azureText += ' The Azure VM Agent is not installed yet; Azure Migrate can install it, or install it after cutover.' }
    & $add 'azure' $azure $azureText 'Hyper-V drivers, which Azure uses, were not found. Install Hyper-V Integration Services before cutover.'
    & $add 'aws' ($d.AwsEna -and $d.AwsNvme) 'The ENA network and NVMe storage drivers are in the driver store, as EC2 Nitro instances need.' 'The AWS ENA network driver is not installed. AWS Application Migration Service adds it during conversion; install ENA and NVMe drivers first if you use another tool.'
    $controllers = @($d.StorageControllers)
    $physicalText = 'Before moving to a physical server, install its storage controller and network drivers from the server vendor (or inject them during the restore). Storage controllers here now: ' + $(if ($controllers.Count) { $controllers -join ', ' } else { 'none reported' }) + '.'
    [void]$checks.Add([pscustomobject]@{ Target = 'physical'; Severity = 'warning'; Message = $physicalText })
    return @($checks)
}

function Get-VmwareToolsEntry {
    $roots = @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall', 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall')
    foreach ($root in $roots) {
        foreach ($key in @(Get-ChildItem -LiteralPath $root -ErrorAction SilentlyContinue)) {
            $name = Get-RegistryValue $key.PSPath 'DisplayName'
            if ([string]$name -eq 'VMware Tools') {
                return [pscustomobject]@{ Installed = $true; Version = [string](Get-RegistryValue $key.PSPath 'DisplayVersion'); ProductCode = $key.PSChildName }
            }
        }
    }
    return [pscustomobject]@{ Installed = $false; Version = ''; ProductCode = '' }
}

# The uninstall entry plus whether its services and drivers are all turned
# off (after an uninstaller that refused to run outside VMware).
function Get-VmwareToolsState {
    $entry = Get-VmwareToolsEntry
    $components = @(Get-VmwareToolsComponents)
    $on = @($components | Where-Object { $_.Start -ne 4 })
    return [pscustomobject]@{ Installed = $entry.Installed; Version = $entry.Version; ProductCode = $entry.ProductCode; TurnedOff = ($components.Count -gt 0 -and $on.Count -eq 0); Running = @($on | ForEach-Object { $_.Name }) }
}

function Get-AdapterConfiguration {
    param([object]$Adapter)
    $index = [int]$Adapter.ifIndex
    $ipv4Interface = Get-NetIPInterface -InterfaceIndex $index -AddressFamily IPv4 -ErrorAction SilentlyContinue
    $addresses = @(Get-NetIPAddress -InterfaceIndex $index -ErrorAction SilentlyContinue | Where-Object {
            $_.IPAddress -notlike 'fe80*' -and $_.IPAddress -notlike '169.254.*' -and $_.AddressState -ne 'Invalid'
        } | ForEach-Object {
            [pscustomobject]@{ Address = [string]$_.IPAddress; PrefixLength = [int]$_.PrefixLength; Family = [string]$_.AddressFamily; Origin = [string]$_.PrefixOrigin }
        })
    $gateways = @()
    foreach ($store in @('PersistentStore', 'ActiveStore')) {
        $gateways = @(Get-NetRoute -InterfaceIndex $index -PolicyStore $store -ErrorAction SilentlyContinue | Where-Object {
                ($_.DestinationPrefix -eq '0.0.0.0/0' -or $_.DestinationPrefix -eq '::/0') -and $_.NextHop -ne '0.0.0.0' -and $_.NextHop -ne '::'
            } | ForEach-Object { [pscustomobject]@{ NextHop = [string]$_.NextHop; Metric = [int]$_.RouteMetric; Family = [string]$_.AddressFamily } })
        if ($gateways.Count -gt 0) { break }
    }
    $dns = @(Get-DnsClientServerAddress -InterfaceIndex $index -ErrorAction SilentlyContinue | ForEach-Object { $_.ServerAddresses } | Where-Object { $_ -and $_ -notlike 'fec0:0:0:ffff::*' })
    $client = Get-DnsClient -InterfaceIndex $index -ErrorAction SilentlyContinue
    $wmi = Get-CimInstance -ClassName Win32_NetworkAdapterConfiguration -Filter ('InterfaceIndex=' + $index) -ErrorAction SilentlyContinue
    $vlan = ''
    $jumbo = ''
    try { $vlan = [string](Get-NetAdapterAdvancedProperty -Name $Adapter.Name -RegistryKeyword 'VlanID' -ErrorAction Stop).RegistryValue } catch { }
    try { $jumbo = [string](Get-NetAdapterAdvancedProperty -Name $Adapter.Name -RegistryKeyword '*JumboPacket' -ErrorAction Stop).DisplayValue } catch { }
    $dhcp = $true
    if ($ipv4Interface) { $dhcp = ([string]$ipv4Interface.Dhcp -eq 'Enabled') }
    $manual = @($addresses | Where-Object { $_.Origin -eq 'Manual' })
    return [pscustomobject]@{
        Name                 = [string]$Adapter.Name
        Description          = [string]$Adapter.InterfaceDescription
        MacAddress           = ([string]$Adapter.MacAddress).ToUpperInvariant()
        InterfaceIndex       = $index
        Status               = [string]$Adapter.Status
        Dhcp                 = $dhcp
        Static               = ((-not $dhcp) -or $manual.Count -gt 0)
        Addresses            = $addresses
        Gateways             = $gateways
        DnsServers           = $dns
        DnsSuffix            = if ($client) { [string]$client.ConnectionSpecificSuffix } else { '' }
        RegisterInDns        = if ($client) { [bool]$client.RegisterThisConnectionsAddress } else { $true }
        UseSuffixInDns       = if ($client) { [bool]$client.UseSuffixWhenRegistering } else { $false }
        WinsPrimary          = if ($wmi) { [string]$wmi.WINSPrimaryServer } else { '' }
        WinsSecondary        = if ($wmi) { [string]$wmi.WINSSecondaryServer } else { '' }
        NetbiosOption        = if ($wmi -and $null -ne $wmi.TcpipNetbiosOptions) { [int]$wmi.TcpipNetbiosOptions } else { 0 }
        VlanId               = $vlan
        JumboPacket          = $jumbo
    }
}

function Get-PresentAdapters {
    # Hardware adapters, plus Microsoft loopback adapters, which can hold
    # static addresses (for example for direct server return load balancing).
    $adapters = @(Get-NetAdapter -Physical -ErrorAction SilentlyContinue)
    $indexes = @($adapters | ForEach-Object { [int]$_.ifIndex })
    $adapters += @(Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object { $_.InterfaceDescription -match 'KM-TEST Loopback|Microsoft Loopback' -and $indexes -notcontains [int]$_.ifIndex })
    @($adapters | Sort-Object ifIndex | ForEach-Object { Get-AdapterConfiguration $_ })
}

function Get-DiskState {
    @(Get-Disk -ErrorAction SilentlyContinue | Sort-Object Number | ForEach-Object {
            $disk = $_
            $letters = @(Get-Partition -DiskNumber $disk.Number -ErrorAction SilentlyContinue | Where-Object { $_.DriveLetter } | ForEach-Object { [string]$_.DriveLetter })
            [pscustomobject]@{
                Number         = [int]$disk.Number
                FriendlyName   = [string]$disk.FriendlyName
                SizeBytes      = [int64]$disk.Size
                PartitionStyle = [string]$disk.PartitionStyle
                IsOffline      = [bool]$disk.IsOffline
                IsReadOnly     = [bool]$disk.IsReadOnly
                OfflineReason  = [string]$disk.OfflineReason
                IsBoot         = [bool]$disk.IsBoot
                IsSystem       = [bool]$disk.IsSystem
                DriveLetters   = $letters
            }
        })
}

# Windows activation. The channel decides what to do after a move: KMS and
# Active Directory activation renew by themselves on the network, MAK and
# retail keys activate again (MAK uses a count), OEM licences belong to the
# old hardware, and on a Hyper-V host running Datacenter a guest can use
# Automatic Virtual Machine Activation (AVMA).
$script:WindowsAppId = '55c92734-d682-4d71-983e-d6ec3f16059f'
$script:LicenseStates = @{ 0 = 'Unlicensed'; 1 = 'Licensed'; 2 = 'Initial grace period'; 3 = 'Additional grace period'; 4 = 'Non-genuine grace period'; 5 = 'Notification'; 6 = 'Extended grace period' }
# Published by Microsoft (Automatic Virtual Machine Activation in Windows Server).
$script:AvmaKeys = @{
    '2025|Datacenter' = 'YQB4H-NKHHJ-Q6K4R-4VMY6-VCH67'
    '2025|Datacenter: Azure Edition' = '6NMQ9-T38WF-6MFGM-QYGYM-88J4F'
    '2025|Standard' = 'WWVGQ-PNHV9-B89P4-8GGM9-9HPQ4'
}

function Get-WindowsLicenseProduct {
    Get-CimInstance -ClassName SoftwareLicensingProduct -Filter ("ApplicationID='" + $script:WindowsAppId + "' AND PartialProductKey IS NOT NULL") -ErrorAction Stop | Select-Object -First 1
}

function Get-LicenseState {
    try { $product = Get-WindowsLicenseProduct } catch { return $null }
    if (-not $product) { return $null }
    $description = [string]$product.Description
    $keyChannel = ''
    try { $keyChannel = [string]$product.ProductKeyChannel } catch { }
    $text = ($description + ' ' + $keyChannel).ToUpperInvariant()
    $channel = 'Unknown'
    if ($text -match 'VIRTUAL_MACHINE_ACTIVATION|AVMA') { $channel = 'AVMA' }
    elseif ($text -match 'KMSCLIENT|GVLK') {
        $channel = 'KMS'
        try { if ([string]$product.ADActivationObjectName) { $channel = 'AD' } } catch { }
    }
    elseif ($text -match 'MAK') { $channel = 'MAK' }
    elseif ($text -match 'OEM') { $channel = 'OEM' }
    elseif ($text -match 'RETAIL') { $channel = 'Retail' }
    $kms = ''
    foreach ($name in @('KeyManagementServiceMachine', 'DiscoveredKeyManagementServiceMachineName')) {
        try { if (-not $kms -and [string]$product.$name) { $kms = [string]$product.$name } } catch { }
    }
    return [pscustomobject]@{
        Edition      = [string]$product.Name
        Description  = $description
        Channel      = $channel
        Status       = [string]$script:LicenseStates[[int]$product.LicenseStatus]
        Licensed     = ([int]$product.LicenseStatus -eq 1)
        PartialKey   = [string]$product.PartialProductKey
        KmsHost      = $kms
        GraceMinutes = [int]$product.GracePeriodRemaining
    }
}

function Get-AvmaKey {
    param([string]$Caption)
    $version = ''
    if ($Caption -match '(2012 R2|2016|2019|2022|2025)') { $version = $Matches[1] }
    $edition = ''
    if ($Caption -match 'Azure Edition') { $edition = 'Datacenter: Azure Edition' }
    elseif ($Caption -match 'Datacenter') { $edition = 'Datacenter' }
    elseif ($Caption -match 'Standard') { $edition = 'Standard' }
    elseif ($Caption -match 'Essentials') { $edition = 'Essentials' }
    return [pscustomobject]@{ Version = $version; Edition = $edition; Key = [string]$script:AvmaKeys[$version + '|' + $edition] }
}

# Get-ActivationAdvice says what activation needs on this machine now, from
# the channel recorded before the move when there is one.
function Get-ActivationAdvice {
    param([object]$State, [object]$Capture)
    $now = $State.License
    if (-not $now) { return [pscustomobject]@{ Known = $false; Licensed = $false; Severity = 'info'; Message = 'Windows activation could not be read on this computer.'; CanActivate = $false; AvmaKey = ''; AvmaEdition = '' } }
    $before = $null
    if ($Capture -and $Capture.State -and $Capture.State.License) { $before = $Capture.State.License }
    $channel = $now.Channel
    $server = ([string]$State.OperatingSystem -match 'Server')
    $avma = Get-AvmaKey ([string]$State.OperatingSystem)
    $onHyperV = ([string]$State.Platform.Name -eq 'Hyper-V')
    $message = ''
    $severity = 'good'
    if ($now.Licensed) {
        $message = 'Windows is activated (' + $channel + ' channel).'
    } else {
        $severity = 'warning'
        switch ($channel) {
            'KMS' { $message = 'Windows uses KMS activation' + $(if ($now.KmsHost) { ' (' + $now.KmsHost + ')' } else { '' }) + '. It activates by itself once it reaches the KMS server on the network; Activate now asks at once. A test VM with no network stays unactivated, which is expected.' }
            'AD' { $message = 'Windows uses Active Directory-based activation. It activates by itself once it reaches a domain controller; Activate now asks at once.' }
            'MAK' { $message = 'Windows uses a MAK key. Activate now activates it again over the internet, which uses one activation from the MAK''s count. Do not activate a test VM.' }
            'Retail' { $message = 'Windows uses a retail key. Activate now tries again online; Microsoft may ask for activation by phone after a hardware change.' }
            'OEM' { $message = 'Windows uses an OEM licence, which belongs to the original hardware and cannot move to a new host. Install a licence valid for this VM (a volume key, or AVMA on a Datacenter host).'; $severity = 'danger' }
            'AVMA' { $message = 'Windows uses AVMA. It activates through the Hyper-V host, which must run an activated Windows Server Datacenter with the Data Exchange integration service on for this VM.' }
            default { $message = 'Windows is not activated (' + $now.Status + ').' }
        }
    }
    if ($before -and $before.Channel -and $before.Channel -ne $channel) { $message += ' Before the move it used the ' + $before.Channel + ' channel.' }
    $offerAvma = (-not $now.Licensed) -and $server -and $onHyperV -and $channel -ne 'AVMA'
    if ($offerAvma) { $message += ' On a Hyper-V host running Windows Server Datacenter, this VM can use AVMA instead: no count is used and no internet is needed.' + $(if ($avma.Key) { '' } else { ' Paste the AVMA key for ' + [string]$State.OperatingSystem + ' from Microsoft''s Automatic Virtual Machine Activation page.' }) }
    return [pscustomobject]@{
        Known       = $true
        Channel     = $channel
        Before      = $(if ($before) { $before.Channel } else { '' })
        Licensed    = [bool]$now.Licensed
        Status      = $now.Status
        Severity    = $severity
        Message     = $message
        CanActivate = (-not $now.Licensed) -and $channel -ne 'OEM'
        AvmaKey     = $(if ($offerAvma) { $avma.Key } else { '' })
        AvmaEdition = $(if ($offerAvma) { ($avma.Version + ' ' + $avma.Edition).Trim() } else { '' })
    }
}

function Invoke-Activate {
    $key = ''
    if ($PlanPath -and (Test-Path -LiteralPath $PlanPath)) {
        $plan = Read-JsonFile $PlanPath
        foreach ($item in @($plan.items)) { if ($item.productKey) { $key = ([string]$item.productKey).ToUpperInvariant() } }
    }
    if ($key) {
        if ($key -notmatch '^[A-Z0-9]{5}(-[A-Z0-9]{5}){4}$') { throw 'The product key is not in the form XXXXX-XXXXX-XXXXX-XXXXX-XXXXX.' }
        $service = Get-CimInstance -ClassName SoftwareLicensingService
        Write-GuestLog ('Installing a product key ending in ' + $key.Substring(24) + '.')
        $null = Invoke-CimMethod -InputObject $service -MethodName InstallProductKey -Arguments @{ ProductKey = $key }
        $null = Invoke-CimMethod -InputObject $service -MethodName RefreshLicenseStatus
    }
    $product = Get-WindowsLicenseProduct
    if (-not $product) { throw 'No Windows licence was found on this computer.' }
    $state = Get-LicenseState
    if ($state.Channel -eq 'OEM' -and -not $key) { throw 'An OEM licence cannot be activated on new hardware. Enter a licence valid for this VM.' }
    if ($state.Channel -ne 'AVMA') {
        Write-GuestLog 'Asking Windows to activate.'
        try { $null = Invoke-CimMethod -InputObject $product -MethodName Activate }
        catch { throw ('Windows could not activate: ' + $_.Exception.Message + ' Check that this computer can reach ' + $(if ($state.KmsHost) { $state.KmsHost } elseif ($state.Channel -eq 'KMS') { 'its KMS server' } else { 'the internet' }) + '.') }
    } else {
        Write-GuestLog 'The AVMA key is installed; the Hyper-V host activates this VM within a few minutes.'
    }
    $after = Get-LicenseState
    Write-GuestLog ('Windows activation: ' + $after.Status + ' (' + $after.Channel + ').')
    return $after
}

function Get-GuestState {
    $os = Get-CimInstance -ClassName Win32_OperatingSystem
    $system = Get-CimInstance -ClassName Win32_ComputerSystem
    $firmwareType = Get-RegistryValue 'HKLM:\SYSTEM\CurrentControlSet\Control' 'PEFirmwareType'
    $secureBoot = Get-RegistryValue 'HKLM:\SYSTEM\CurrentControlSet\Control\SecureBoot\State' 'UEFISecureBootEnabled'
    $bitlocker = @()
    try {
        $bitlocker = @(Get-CimInstance -Namespace 'root\cimv2\Security\MicrosoftVolumeEncryption' -ClassName Win32_EncryptableVolume -ErrorAction Stop | Where-Object { $_.ProtectionStatus -ne 0 } | ForEach-Object { [string]$_.DriveLetter })
    } catch { }
    $tpm = $false
    try { $tpm = [bool](Get-CimInstance -Namespace 'root\cimv2\Security\MicrosoftTpm' -ClassName Win32_Tpm -ErrorAction Stop) } catch { }
    $sanPolicy = ''
    if (Get-Command Get-StorageSetting -ErrorAction SilentlyContinue) {
        try { $sanPolicy = [string](Get-StorageSetting -ErrorAction Stop).NewDiskPolicy } catch { }
    }
    $license = Get-LicenseState
    $activation = ''
    if ($license) { $activation = $license.Status + ' (' + $license.Description + ')' }
    $autoServices = @(Get-CimInstance -ClassName Win32_Service -Filter "StartMode='Auto' AND State='Running'" | ForEach-Object { [string]$_.Name } | Sort-Object)
    $routes = @(Get-NetRoute -PolicyStore PersistentStore -ErrorAction SilentlyContinue | Where-Object { $_.DestinationPrefix -ne '0.0.0.0/0' -and $_.DestinationPrefix -ne '::/0' } | ForEach-Object {
            [pscustomobject]@{ DestinationPrefix = [string]$_.DestinationPrefix; NextHop = [string]$_.NextHop; Metric = [int]$_.RouteMetric }
        })
    return [pscustomobject]@{
        ComputerName    = $env:COMPUTERNAME
        Domain          = [string]$system.Domain
        OperatingSystem = [string]$os.Caption
        Version         = [string]$os.Version
        Platform        = Get-Platform
        Firmware        = if ($firmwareType -eq 2) { 'UEFI' } elseif ($firmwareType -eq 1) { 'BIOS' } else { 'Unknown' }
        SecureBoot      = ($secureBoot -eq 1)
        Tpm             = $tpm
        BitLockerOn     = $bitlocker
        SanPolicy       = $sanPolicy
        Activation      = $activation
        License         = $license
        VmwareTools     = Get-VmwareToolsState
        Drivers         = Get-DriverStoreStatus
        Adapters        = Get-PresentAdapters
        PersistentRoutes = $routes
        Disks           = Get-DiskState
        RunningAutoServices = $autoServices
    }
}

function Get-GhostAdapters {
    Initialize-DeviceHelper
    @([SicmNetDevices]::NonPresent() | ForEach-Object {
            $id = [string]$_[0]
            $name = [string]$_[1]
            # Only real adapters: skip software (WAN Miniport, ROOT) and Microsoft filter devices.
            if ($id -match '^(PCI|VMBUS|USB)\\') {
                [pscustomobject]@{ InstanceId = $id; Description = $name; Vmware = ($name -match 'vmxnet|VMware|Intel\(R\) (PRO/1000|82574L)|E1000|Hyper-V Network Adapter|VirtIO|Nutanix|Elastic Network Adapter|AWS PV|Xen') }
            }
        })
}

function Get-PreflightFindings {
    param([object]$State)
    $findings = New-Object System.Collections.ArrayList
    $add = { param($Severity, $Message) [void]$findings.Add([pscustomobject]@{ Severity = $Severity; Message = $Message }) }
    $static = @($State.Adapters | Where-Object { $_.Static })
    if ($static.Count -gt 0) { & $add 'info' ("Recorded static IP settings for " + $static.Count + " adapter(s). After cutover, use Put back IP settings on the new adapters.") }
    if (@($State.BitLockerOn).Count -gt 0) { & $add 'warning' ('BitLocker protects ' + (@($State.BitLockerOn) -join ', ') + '. Save the recovery keys and suspend BitLocker before cutover.') }
    if ($State.SanPolicy -and $State.SanPolicy -notmatch 'OnlineAll') { & $add 'info' ('The SAN policy is ' + $State.SanPolicy + ', so data disks may start offline on the new hypervisor. The fix-up can bring them online.') }
    if ($State.Activation -and $State.Activation -notmatch '^Licensed') { & $add 'warning' ('Windows activation: ' + $State.Activation + '.') }
    if ($State.License) {
        $notes = @{
            'KMS' = 'Windows activates through KMS' + $(if ($State.License.KmsHost) { ' (' + $State.License.KmsHost + ')' } else { '' }) + '. After the move it activates again by itself once it reaches the KMS server.'
            'AD' = 'Windows uses Active Directory-based activation. After the move it activates again once it reaches a domain controller.'
            'MAK' = 'Windows uses a MAK key. After the move, activate it again (one activation from the MAK''s count); do not activate test VMs.'
            'Retail' = 'Windows uses a retail key. After the move, activate it again; Microsoft may ask for phone activation.'
            'OEM' = 'Windows uses an OEM licence tied to this hardware. It cannot move: plan a volume licence, or AVMA on a Hyper-V Datacenter host.'
            'AVMA' = 'Windows uses AVMA. The new Hyper-V host must run an activated Windows Server Datacenter.'
        }
        if ($notes[$State.License.Channel]) { & $add $(if ($State.License.Channel -eq 'OEM') { 'warning' } else { 'info' }) $notes[$State.License.Channel] }
    }
    return @($findings)
}

function Invoke-Capture {
    $state = Get-GuestState
    # A recording made before the move (inside Windows on the old platform, or
    # from vCenter) is what Put back IP settings uses. Recording again after
    # the move would replace it with the settings the new hardware has now
    # (usually DHCP), so the recording that is kept here is never replaced
    # from a different platform.
    $existing = Get-Capture
    if ($existing -and $existing.State -and $existing.State.Platform) {
        $before = [string]$existing.State.Platform.Name
        if ($before -and $state.Platform.Name -and $before -ne [string]$state.Platform.Name) {
            $from = 'recorded on ' + $before
            if ([string]$existing.Source -eq 'vCenter') { $from = 'recorded from vCenter' }
            throw ('Not recorded: this computer now runs on ' + $state.Platform.Name + ', and the recording ' + $from + ' (' + [string]$existing.CapturedAt + ') is the one Put back IP settings uses. Recording now would replace it with the settings this computer has after the move. Use Check what needs fixing instead.')
        }
    }
    Write-GuestLog ('Recording this computer on ' + $state.Platform.Name + '.')
    $capture = [pscustomobject]@{ Schema = 1; EngineVersion = $script:EngineVersion; CapturedAt = (Get-Date).ToString('o'); State = $state; Findings = Get-PreflightFindings $state; TargetChecks = Get-TargetChecks $state }
    Write-JsonFile (Join-Path $WorkPath $script:CaptureName) $capture
    Write-JsonFile (Join-Path $WorkPath ('Guest-Capture-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.json')) $capture
    if ($ExportPath) {
        try {
            if (-not (Test-Path -LiteralPath $ExportPath)) { New-Item -ItemType Directory -Path $ExportPath -Force | Out-Null }
            Write-JsonFile (Join-Path $ExportPath ('Guest-Capture-' + $env:COMPUTERNAME + '-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.json')) $capture
        } catch { Write-GuestLog ('The copy for the output folder could not be written: ' + $_.Exception.Message) 'WARN' }
    }
    Write-GuestLog ('Captured ' + @($state.Adapters).Count + ' adapter(s) and ' + @($state.Disks).Count + ' disk(s).')
    return $capture
}

function Get-Capture {
    $path = Join-Path $WorkPath $script:CaptureName
    if (-not (Test-Path -LiteralPath $path)) { return $null }
    try { return Read-JsonFile $path } catch { Write-GuestLog ('The saved capture could not be read: ' + $_.Exception.Message) 'WARN'; return $null }
}

function Invoke-Status {
    $state = Get-GuestState
    $ghosts = @()
    try { $ghosts = @(Get-GhostAdapters) } catch { Write-GuestLog ('Hidden adapters could not be listed: ' + $_.Exception.Message) 'WARN' }
    $capture = Get-Capture
    $rollback = Test-Path -LiteralPath (Join-Path $WorkPath $script:RollbackName)
    $missingServices = @()
    $missingAddresses = @()
    if ($capture) {
        $running = @{}
        foreach ($name in @($state.RunningAutoServices | Where-Object { $_ })) { $running[[string]$name] = $true }
        $missingServices = @(@($capture.State.RunningAutoServices | Where-Object { $_ }) | Where-Object { -not $running[[string]$_] -and $_ -notmatch '^(VMTools|VGAuthService|vm3dservice|VMwareCAFManagementAgentHost|vmvss|vmic\w+|WindowsAzureGuestAgent|RdAgent|QEMU-GA|NutanixGuestAgent|AmazonSSMAgent|EC2Launch|Ec2Config)$' })
        $present = @{}
        foreach ($adapter in @($state.Adapters)) { foreach ($address in @($adapter.Addresses)) { $present[[string]$address.Address] = $true } }
        foreach ($adapter in @($capture.State.Adapters | Where-Object { $_.Static })) {
            foreach ($address in @($adapter.Addresses | Where-Object { $_.Origin -eq 'Manual' })) {
                if (-not $present[[string]$address.Address]) { $missingAddresses += [string]$address.Address }
            }
        }
    }
    return [pscustomobject]@{ Schema = 1; State = $state; Ghosts = $ghosts; Capture = $capture; RollbackAvailable = $rollback; MissingAutoServices = $missingServices; MissingAddresses = $missingAddresses; TargetChecks = Get-TargetChecks $state; Activation = Get-ActivationAdvice $state $capture }
}

function Get-PlanItems {
    if (-not $PlanPath -or -not (Test-Path -LiteralPath $PlanPath)) { throw 'The plan file is missing.' }
    return @((Read-JsonFile $PlanPath).items)
}

function Set-AdapterConfiguration {
    param([int]$InterfaceIndex, [object]$Config, [bool]$RestoreDhcp)
    $adapter = Get-NetAdapter -InterfaceIndex $InterfaceIndex -ErrorAction Stop
    Write-GuestLog ('Configuring ' + $adapter.Name + ' (' + $adapter.InterfaceDescription + ').')
    # Clear this adapter's current manual addresses and default routes first.
    Get-NetRoute -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue | Where-Object { $_.DestinationPrefix -eq '0.0.0.0/0' -or $_.DestinationPrefix -eq '::/0' } | Remove-NetRoute -Confirm:$false -ErrorAction SilentlyContinue
    Get-NetIPAddress -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue | Where-Object { $_.PrefixOrigin -eq 'Manual' } | Remove-NetIPAddress -Confirm:$false -ErrorAction SilentlyContinue
    if ($RestoreDhcp) {
        Set-NetIPInterface -InterfaceIndex $InterfaceIndex -AddressFamily IPv4 -Dhcp Enabled
    }
    else {
        Set-NetIPInterface -InterfaceIndex $InterfaceIndex -AddressFamily IPv4 -Dhcp Disabled
    }
    foreach ($address in @($Config.Addresses | Where-Object { $_.Origin -eq 'Manual' })) {
        $family = if ([string]$address.Address -match ':') { 'IPv6' } else { 'IPv4' }
        New-NetIPAddress -InterfaceIndex $InterfaceIndex -AddressFamily $family -IPAddress ([string]$address.Address) -PrefixLength ([int]$address.PrefixLength) -ErrorAction Stop | Out-Null
        Write-GuestLog ('Added ' + (Format-AddressWithMask $address.Address $address.PrefixLength) + '.')
    }
    if (-not $RestoreDhcp) {
        foreach ($gateway in @($Config.Gateways)) {
            $prefix = if ([string]$gateway.NextHop -match ':') { '::/0' } else { '0.0.0.0/0' }
            New-NetRoute -InterfaceIndex $InterfaceIndex -DestinationPrefix $prefix -NextHop ([string]$gateway.NextHop) -RouteMetric ([int]$gateway.Metric) -ErrorAction Stop | Out-Null
            Write-GuestLog ('Added default gateway ' + $gateway.NextHop + '.')
        }
    }
    $servers = @($Config.DnsServers | Where-Object { $_ })
    if ($servers.Count -gt 0 -and -not ($RestoreDhcp -and $Config.Dhcp)) {
        Set-DnsClientServerAddress -InterfaceIndex $InterfaceIndex -ServerAddresses $servers
        Write-GuestLog ('DNS servers: ' + ($servers -join ', ') + '.')
    }
    else {
        Set-DnsClientServerAddress -InterfaceIndex $InterfaceIndex -ResetServerAddresses
    }
    Set-DnsClient -InterfaceIndex $InterfaceIndex -ConnectionSpecificSuffix ([string]$Config.DnsSuffix) -RegisterThisConnectionsAddress ([bool]$Config.RegisterInDns) -UseSuffixWhenRegistering ([bool]$Config.UseSuffixInDns)
    $wmi = Get-CimInstance -ClassName Win32_NetworkAdapterConfiguration -Filter ('InterfaceIndex=' + $InterfaceIndex)
    if ($wmi) {
        if ($Config.WinsPrimary -or $Config.WinsSecondary) {
            [void](Invoke-CimMethod -InputObject $wmi -MethodName SetWINSServer -Arguments @{ WINSPrimaryServer = [string]$Config.WinsPrimary; WINSSecondaryServer = [string]$Config.WinsSecondary })
        }
        [void](Invoke-CimMethod -InputObject $wmi -MethodName SetTcpipNetbios -Arguments @{ TcpipNetbiosOptions = [uint32]$Config.NetbiosOption })
    }
}

function Invoke-ApplyNetwork {
    $capture = Get-Capture
    if (-not $capture) { throw 'No capture was found. Run the pre-flight on this VM before cutover, or load a capture file.' }
    $items = Get-PlanItems
    if ($items.Count -eq 0) { throw 'Choose at least one adapter.' }
    $present = @(Get-PresentAdapters)
    $usedIndexes = @{}
    $work = @()
    foreach ($item in $items) {
        $source = @($capture.State.Adapters | Where-Object { $_.MacAddress -eq [string]$item.capture })
        if ($source.Count -ne 1) { throw ('The captured adapter ' + $item.capture + ' is not in the capture.') }
        $target = @($present | Where-Object { $_.InterfaceIndex -eq [int]$item.interfaceIndex })
        if ($target.Count -ne 1) { throw ('The adapter chosen for ' + $source[0].Name + ' is no longer present. Refresh and choose again.') }
        if ($usedIndexes[[int]$item.interfaceIndex]) { throw 'Each new adapter can receive the settings of one old adapter only.' }
        $usedIndexes[[int]$item.interfaceIndex] = $true
        # Never take an address another present adapter is using.
        foreach ($address in @($source[0].Addresses | Where-Object { $_.Origin -eq 'Manual' })) {
            $owner = @($present | Where-Object { $_.InterfaceIndex -ne [int]$item.interfaceIndex -and @($_.Addresses | Where-Object { $_.Address -eq $address.Address }).Count -gt 0 })
            if ($owner.Count -gt 0) { throw ($address.Address + ' is already in use on ' + $owner[0].Name + '. Remove it there first.') }
        }
        $work += [pscustomobject]@{ Source = $source[0]; Target = $target[0]; Rename = [bool]$item.rename }
    }
    $rollback = [pscustomobject]@{ Schema = 1; SavedAt = (Get-Date).ToString('o'); Adapters = @($work | ForEach-Object { $_.Target }) }
    Write-JsonFile (Join-Path $WorkPath $script:RollbackName) $rollback
    Write-GuestLog ('Saved the current settings of ' + $work.Count + ' adapter(s) so this can be undone.')
    $results = @()
    foreach ($entry in $work) {
        Set-AdapterConfiguration -InterfaceIndex $entry.Target.InterfaceIndex -Config $entry.Source -RestoreDhcp $false
        $renamed = ''
        if ($entry.Rename -and $entry.Target.Name -ne $entry.Source.Name) {
            try {
                Rename-NetAdapter -Name $entry.Target.Name -NewName $entry.Source.Name -ErrorAction Stop
                $renamed = $entry.Source.Name
                Write-GuestLog ('Renamed ' + $entry.Target.Name + ' to ' + $entry.Source.Name + '.')
            } catch {
                Write-GuestLog ('The adapter could not be renamed to ' + $entry.Source.Name + ' (a hidden old adapter may still use the name; remove it and rename again): ' + $_.Exception.Message) 'WARN'
            }
        }
        $reachable = $null
        $gateway = @($entry.Source.Gateways | Where-Object { [string]$_.NextHop -notmatch ':' } | Select-Object -First 1)
        if ($gateway.Count -gt 0) {
            Start-Sleep -Seconds 3
            $reachable = [bool](Test-Connection -ComputerName ([string]$gateway[0].NextHop) -Count 2 -Quiet -ErrorAction SilentlyContinue)
            Write-GuestLog ('Gateway ' + $gateway[0].NextHop + ' answered: ' + $reachable + '.')
        }
        $results += [pscustomobject]@{ Adapter = $entry.Target.Name; From = $entry.Source.Name; RenamedTo = $renamed; GatewayAnswered = $reachable }
    }
    return [pscustomobject]@{ Applied = $results }
}

function Invoke-UndoNetwork {
    $path = Join-Path $WorkPath $script:RollbackName
    if (-not (Test-Path -LiteralPath $path)) { throw 'There are no saved settings to restore.' }
    $rollback = Read-JsonFile $path
    foreach ($adapter in @($rollback.Adapters)) {
        $current = Get-NetAdapter -InterfaceIndex ([int]$adapter.InterfaceIndex) -ErrorAction SilentlyContinue
        if (-not $current) { throw ('The adapter ' + $adapter.Name + ' is no longer present.') }
        Set-AdapterConfiguration -InterfaceIndex ([int]$adapter.InterfaceIndex) -Config $adapter -RestoreDhcp ([bool]$adapter.Dhcp)
    }
    Remove-Item -LiteralPath $path -Force
    Write-GuestLog 'Restored the saved adapter settings.'
    return [pscustomobject]@{ Restored = @($rollback.Adapters).Count }
}

function Invoke-RemoveGhostNics {
    $items = Get-PlanItems
    $ghosts = @(Get-GhostAdapters)
    $removed = 0
    foreach ($item in $items) {
        $id = [string]$item.instanceId
        if (@($ghosts | Where-Object { $_.InstanceId -eq $id }).Count -ne 1) { throw ('The hidden adapter ' + $id + ' is no longer listed. Refresh and choose again.') }
        [SicmNetDevices]::Remove($id)
        $removed++
        Write-GuestLog ('Removed hidden adapter ' + $id + '.')
    }
    return [pscustomobject]@{ Removed = $removed }
}

# VMware Tools' own services and drivers. Storage and network drivers
# (pvscsi, vmxnet3) are not listed: they do nothing without VMware hardware
# and are needed again if the VM ever goes back.
$script:VmwareToolsServices = @('VMTools', 'VGAuthService', 'vm3dservice', 'VMwareCAFCommAmqpListener', 'VMwareCAFManagementAgentHost', 'vmvss')
$script:VmwareToolsDrivers = @('vm3dmp', 'vm3dmp_loader', 'vm3dmp-debug', 'vm3dmp-stats', 'vmci', 'vsock', 'vmhgfs', 'vmmouse', 'vmusbmouse', 'vmmemctl', 'vmrawdsk')
$script:VmwareToolsRecordName = 'VMware-Tools-Disabled.json'
# Device classes whose hidden VMware devices are removed: display, mouse, system.
$script:VmwareDeviceClasses = @('4d36e968-e325-11ce-bfc1-08002be10318', '4d36e96f-e325-11ce-bfc1-08002be10318', '4d36e97d-e325-11ce-bfc1-08002be10318')

function Get-VmwareToolsComponents {
    $items = @()
    foreach ($name in @($script:VmwareToolsServices + $script:VmwareToolsDrivers)) {
        $path = 'HKLM:\SYSTEM\CurrentControlSet\Services\' + $name
        if (Test-Path -LiteralPath $path) {
            $start = Get-RegistryValue $path 'Start'
            $items += [pscustomobject]@{ Name = $name; Path = $path; Start = $(if ($null -eq $start) { $null } else { [int]$start }) }
        }
    }
    return @($items)
}

# Used when the VMware Tools uninstaller refuses to run outside VMware: turns
# its services and drivers off instead (Start 4), takes its drivers out of
# device class filter lists (a disabled filter that is still listed stops the
# device, for example the mouse), and removes hidden VMware display, mouse and
# system devices. Nothing is deleted; every value is saved first.
function Disable-VmwareToolsComponents {
    $components = @(Get-VmwareToolsComponents)
    $drivers = @{}
    foreach ($name in $script:VmwareToolsDrivers) { $drivers[$name.ToLowerInvariant()] = $true }
    $filters = @()
    foreach ($class in @(Get-ChildItem -LiteralPath 'HKLM:\SYSTEM\CurrentControlSet\Control\Class' -ErrorAction SilentlyContinue)) {
        foreach ($valueName in @('UpperFilters', 'LowerFilters')) {
            $value = @(Get-RegistryValue $class.PSPath $valueName)
            if ($value.Count -eq 0 -or $null -eq $value[0]) { continue }
            $keep = @($value | Where-Object { -not $drivers.ContainsKey(([string]$_).ToLowerInvariant()) })
            if ($keep.Count -ne $value.Count) { $filters += [pscustomobject]@{ Path = [string]$class.PSPath; Name = $valueName; Before = @($value | ForEach-Object { [string]$_ }); After = @($keep | ForEach-Object { [string]$_ }) } }
        }
    }
    Write-JsonFile (Join-Path $WorkPath $script:VmwareToolsRecordName) ([pscustomobject]@{ Schema = 1; SavedAt = (Get-Date).ToString('o'); Services = @($components); Filters = @($filters) })
    foreach ($filter in $filters) {
        Set-ItemProperty -LiteralPath $filter.Path -Name $filter.Name -Value ([string[]]$filter.After) -Type MultiString
        Write-GuestLog ('Took ' + ((@($filter.Before | Where-Object { $filter.After -notcontains $_ })) -join ', ') + ' out of ' + $filter.Name + ' of ' + (Split-Path -Leaf $filter.Path) + '.')
    }
    $changed = 0
    foreach ($item in $components) {
        if ($script:VmwareToolsServices -contains $item.Name) {
            $service = Get-Service -Name $item.Name -ErrorAction SilentlyContinue
            if ($service -and $service.Status -ne 'Stopped') { try { Stop-Service -Name $item.Name -Force -ErrorAction Stop } catch { Write-GuestLog ('Could not stop ' + $item.Name + ': ' + $_.Exception.Message) 'WARN' } }
        }
        if ($item.Start -ne 4) { Set-ItemProperty -LiteralPath $item.Path -Name 'Start' -Value 4 -Type DWord; $changed++ }
    }
    $devices = @()
    Initialize-DeviceHelper
    foreach ($class in $script:VmwareDeviceClasses) {
        foreach ($device in @([SicmNetDevices]::NonPresentIn($class))) {
            if ([string]$device[1] -match 'VMware|VMCI|vSockets') {
                try { [SicmNetDevices]::RemoveIn($class, [string]$device[0]); $devices += [string]$device[1] } catch { Write-GuestLog ('Could not remove the hidden device ' + $device[1] + ': ' + $_.Exception.Message) 'WARN' }
            }
        }
    }
    Write-GuestLog ('Turned off ' + $components.Count + ' VMware Tools service(s) and driver(s) (' + $changed + ' changed) and removed ' + $devices.Count + ' hidden VMware device(s).')
    return [pscustomobject]@{ Components = $components.Count; Changed = $changed; Filters = $filters.Count; Devices = @($devices) }
}

# Windows' own mouse drivers: vmmouse.sys ships with Windows (msmouse.inf)
# and vmusbmouse is bound through the mouse class, so neither is deleted; they
# are only taken out of filter lists and set not to start.
$script:VmwareToolsKeepDrivers = @('vmmouse', 'vmusbmouse')
$script:VmwareToolsBackupName = 'VMware-Tools-Removed'

# Windows Installer's packed form of a product code (registry key names under
# Installer\Products).
function ConvertTo-PackedGuid {
    param([string]$Guid)
    $g = $Guid.Trim().Trim('{', '}').Replace('-', '')
    if ($g -notmatch '^[0-9A-Fa-f]{32}$') { return '' }
    $out = New-Object Text.StringBuilder
    foreach ($part in @(@(0, 8), @(8, 4), @(12, 4))) {
        $chars = $g.Substring($part[0], $part[1]).ToCharArray()
        [array]::Reverse($chars)
        [void]$out.Append((New-Object string (, $chars)))
    }
    for ($i = 16; $i -lt 32; $i += 2) { [void]$out.Append($g[$i + 1]); [void]$out.Append($g[$i]) }
    return $out.ToString().ToUpperInvariant()
}

function ConvertTo-RegExePath([string]$Path) {
    return ($Path -replace '^Microsoft\.PowerShell\.Core\\Registry::', '' -replace '^HKLM:\\', 'HKEY_LOCAL_MACHINE\')
}

# Runs a Windows tool and returns its exit code and output. With
# ErrorActionPreference Stop, Windows PowerShell turns a tool's error output
# into a terminating error, so the preference is relaxed for the call.
function Invoke-NativeTool {
    param([string]$Path, [string[]]$Arguments)
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try { $output = & $Path @Arguments 2>&1 | Out-String; $code = $LASTEXITCODE } finally { $ErrorActionPreference = $previous }
    return [pscustomobject]@{ Code = [int]$code; Output = ([string]$output).Trim() }
}

# Exports a key with reg.exe (so it can be imported again) before it is removed.
function Export-RegistryKey {
    param([string]$Path, [string]$Folder)
    $target = ConvertTo-RegExePath $Path
    $file = Join-Path $Folder (('{0:00}-' -f (@(Get-ChildItem -LiteralPath $Folder -Filter '*.reg' -ErrorAction SilentlyContinue).Count + 1)) + (($target -replace '[\\/:*?"<>| ]+', '_') -replace '^.{0,}(.{80})$', '$1') + '.reg')
    $run = Invoke-NativeTool (Join-Path $env:SystemRoot 'System32\reg.exe') @('export', $target, $file, '/y')
    if ($run.Code -ne 0 -or -not (Test-Path -LiteralPath $file)) { throw ('Could not export ' + $target + ' before removing it.') }
    return $file
}

# Driver packages in the driver store whose provider is VMware, except the
# storage, network and mouse drivers.
function Get-VmwareDriverPackages {
    $packages = @()
    foreach ($inf in @(Get-ChildItem -LiteralPath (Join-Path $env:SystemRoot 'INF') -Filter 'oem*.inf' -ErrorAction SilentlyContinue)) {
        $text = ''
        try { $text = [IO.File]::ReadAllText($inf.FullName) } catch { continue }
        $provider = ''
        $match = [regex]::Match($text, '(?im)^\s*Provider\s*=\s*(.+?)\s*$')
        if (-not $match.Success) { continue }
        $provider = $match.Groups[1].Value.Trim('"')
        if ($provider -match '^%(.+)%$') {
            $token = [regex]::Escape($Matches[1])
            $value = [regex]::Match($text, '(?im)^\s*' + $token + '\s*=\s*"?([^"\r\n]+)"?')
            if ($value.Success) { $provider = $value.Groups[1].Value.Trim() }
        }
        if ($provider -notmatch '^VMware') { continue }
        if ($text -match '(?i)\b(pvscsi|vmxnet3|vmxnet|vmmouse|vmusbmouse)\b') { continue }
        $packages += [pscustomobject]@{ Name = $inf.Name; Provider = $provider }
    }
    return @($packages)
}

# After the uninstaller refused and Disable-VmwareToolsComponents turned
# everything off: removes what VMware Tools left. Keys are exported to the
# work folder first; files that are still in use go at the next restart.
function Remove-VmwareToolsLeftovers {
    param([object]$Entry)
    $folder = Join-Path $WorkPath $script:VmwareToolsBackupName
    New-Item -ItemType Directory -Path $folder -Force | Out-Null
    $notes = New-Object Collections.ArrayList
    $keys = New-Object Collections.ArrayList
    # Services and drivers by exact name, never a wildcard (vmic* are Hyper-V's).
    $services = @()
    foreach ($name in @($script:VmwareToolsServices + $script:VmwareToolsDrivers)) {
        if ($script:VmwareToolsKeepDrivers -contains $name) { continue }
        $path = 'HKLM:\SYSTEM\CurrentControlSet\Services\' + $name
        if (Test-Path -LiteralPath $path) { [void](Export-RegistryKey $path $folder); $services += $name }
    }
    # Windows Installer and uninstall entries.
    $code = ''
    if ($Entry -and [string]$Entry.ProductCode -match '^\{[0-9A-Fa-f\-]{36}\}$') { $code = [string]$Entry.ProductCode }
    foreach ($root in @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall', 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall')) {
        foreach ($key in @(Get-ChildItem -LiteralPath $root -ErrorAction SilentlyContinue)) {
            if ([string](Get-RegistryValue $key.PSPath 'DisplayName') -eq 'VMware Tools') { [void]$keys.Add([string]$key.PSPath) }
        }
    }
    $upgrade = @()
    $packed = ConvertTo-PackedGuid $code
    if ($packed) {
        foreach ($path in @(('HKLM:\SOFTWARE\Classes\Installer\Products\' + $packed), ('HKLM:\SOFTWARE\Classes\Installer\Features\' + $packed), ('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Installer\UserData\S-1-5-18\Products\' + $packed))) {
            if (Test-Path -LiteralPath $path) { [void]$keys.Add($path) }
        }
        foreach ($key in @(Get-ChildItem -LiteralPath 'HKLM:\SOFTWARE\Classes\Installer\UpgradeCodes' -ErrorAction SilentlyContinue)) {
            $names = @($key.GetValueNames())
            if ($names -contains $packed) { $upgrade += [pscustomobject]@{ Path = [string]$key.PSPath; Only = ($names.Count -eq 1) } }
        }
    }
    foreach ($path in @('HKLM:\SOFTWARE\VMware, Inc.', 'HKLM:\SOFTWARE\WOW6432Node\VMware, Inc.')) {
        if (Test-Path -LiteralPath $path) { [void]$keys.Add($path) }
    }
    foreach ($path in $keys) { [void](Export-RegistryKey $path $folder) }
    foreach ($item in $upgrade) { [void](Export-RegistryKey $item.Path $folder) }
    $packages = @(Get-VmwareDriverPackages)
    Write-JsonFile (Join-Path $folder 'removed.json') ([pscustomobject]@{ Schema = 1; SavedAt = (Get-Date).ToString('o'); ProductCode = $code; Services = @($services); Keys = @($keys); UpgradeCodes = @($upgrade); DriverPackages = @($packages) })
    # Driver packages (pnputil's -f -d form works on every supported Windows).
    $pnputil = Join-Path $env:SystemRoot 'System32\pnputil.exe'
    $removedPackages = 0
    foreach ($package in $packages) {
        $run = Invoke-NativeTool $pnputil @('-f', '-d', $package.Name)
        if ($run.Code -eq 0) { $removedPackages++; Write-GuestLog ('Removed the driver package ' + $package.Name + ' (' + $package.Provider + ').') }
        else { [void]$notes.Add('driver package ' + $package.Name + ' was not removed'); Write-GuestLog ('Could not remove the driver package ' + $package.Name + ': ' + $run.Output) 'WARN' }
    }
    # Services and drivers: a running driver is deleted at the next restart.
    $removedServices = 0
    foreach ($name in $services) {
        $run = Invoke-NativeTool (Join-Path $env:SystemRoot 'System32\sc.exe') @('delete', $name)
        if ($run.Code -eq 0 -or $run.Code -eq 1072) { $removedServices++; Write-GuestLog ('Deleted the service ' + $name + '.') }
        else { [void]$notes.Add('service ' + $name + ' was not deleted'); Write-GuestLog ('Could not delete the service ' + $name + ': ' + $run.Output) 'WARN' }
    }
    foreach ($path in $keys) {
        try { Remove-Item -LiteralPath $path -Recurse -Force -ErrorAction Stop; Write-GuestLog ('Removed ' + (ConvertTo-RegExePath $path) + '.') }
        catch { [void]$notes.Add((ConvertTo-RegExePath $path) + ' was not removed'); Write-GuestLog ('Could not remove ' + (ConvertTo-RegExePath $path) + ': ' + $_.Exception.Message) 'WARN' }
    }
    foreach ($item in $upgrade) {
        try {
            if ($item.Only) { Remove-Item -LiteralPath $item.Path -Recurse -Force -ErrorAction Stop } else { Remove-ItemProperty -LiteralPath $item.Path -Name $packed -ErrorAction Stop }
        } catch { [void]$notes.Add('an upgrade code entry was not removed') }
    }
    # Its Program Files folder. Files still in use are deleted at the next restart.
    $later = 0
    $removedFolder = $false
    $tools = Join-Path $env:ProgramFiles 'VMware\VMware Tools'
    if (Test-Path -LiteralPath $tools) {
        Initialize-FileHelper
        foreach ($file in @(Get-ChildItem -LiteralPath $tools -Recurse -Force -ErrorAction SilentlyContinue | Where-Object { -not $_.PSIsContainer })) {
            try { Remove-Item -LiteralPath $file.FullName -Force -ErrorAction Stop }
            catch { if ([SicmFiles]::DeleteAtRestart($file.FullName)) { $later++ } else { [void]$notes.Add($file.FullName + ' was not removed') } }
        }
        foreach ($dir in @(@(Get-ChildItem -LiteralPath $tools -Recurse -Force -ErrorAction SilentlyContinue | Where-Object { $_.PSIsContainer } | Sort-Object { $_.FullName.Length } -Descending) + @(Get-Item -LiteralPath $tools))) {
            if (@(Get-ChildItem -LiteralPath $dir.FullName -Force -ErrorAction SilentlyContinue).Count -eq 0) { Remove-Item -LiteralPath $dir.FullName -Force -ErrorAction SilentlyContinue }
            elseif ($later -gt 0) { [void][SicmFiles]::DeleteAtRestart($dir.FullName) }
        }
        $parent = Join-Path $env:ProgramFiles 'VMware'
        if ((Test-Path -LiteralPath $parent) -and @(Get-ChildItem -LiteralPath $parent -Force -ErrorAction SilentlyContinue).Count -eq 0) { Remove-Item -LiteralPath $parent -Force -ErrorAction SilentlyContinue }
        $removedFolder = $true
        Write-GuestLog ('Removed ' + $tools + $(if ($later) { ' (' + $later + ' file(s) in use go at the next restart)' } else { '' }) + '.')
    }
    return [pscustomobject]@{ Services = $removedServices; DriverPackages = $removedPackages; Keys = $keys.Count; Folder = $removedFolder; FilesAtRestart = $later; Notes = @($notes); Backup = $folder }
}

function Initialize-FileHelper {
    if ($script:FileHelperLoaded) { return }
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class SicmFiles {
    [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
    static extern bool MoveFileEx(string existing, string replacement, int flags);
    public static bool DeleteAtRestart(string path) { return MoveFileEx(path, null, 4); }
}
'@
    $script:FileHelperLoaded = $true
}

function Get-VmwareToolsRemovedText {
    param([object]$Gone)
    $text = 'removed by hand: ' + $Gone.Services + ' service(s) and driver(s), ' + $Gone.DriverPackages + ' driver package(s), ' + $Gone.Keys + ' registry key(s) including the Programs and Features entry'
    if ($Gone.Folder) { $text += ', and its Program Files folder' }
    $text += '. Restart the VM to finish.'
    if (@($Gone.Notes).Count) { $text += ' Not removed: ' + (@($Gone.Notes) -join '; ') + '.' }
    return $text + ' Every key was exported to ' + $Gone.Backup + ' first.'
}

function Invoke-RemoveVmwareTools {
    $platform = Get-Platform
    if ($platform.Name -eq 'VMware') { throw 'This VM is still running on VMware. Remove VMware Tools only after cutover, on the migrated VM.' }
    $entry = Get-VmwareToolsEntry
    $left = @(Get-VmwareToolsComponents | Where-Object { $_.Start -ne 4 })
    if (-not $entry.Installed -and $left.Count -eq 0) { Write-GuestLog 'VMware Tools is not installed.'; return [pscustomobject]@{ ExitCode = 0; RestartRequired = $false; AlreadyRemoved = $true; Disabled = $false; Message = 'VMware Tools is not installed.' } }
    if (-not $entry.Installed) {
        # The program is gone but services or drivers were left behind.
        $off = Disable-VmwareToolsComponents
        $gone = Remove-VmwareToolsLeftovers $entry
        return [pscustomobject]@{ ExitCode = 0; RestartRequired = $true; AlreadyRemoved = $false; Disabled = $true; Removed = $gone; Message = ('VMware Tools was already uninstalled; the ' + $off.Components + ' service(s) and driver(s) it left behind were turned off and ' + (Get-VmwareToolsRemovedText $gone)) }
    }
    $code = -1
    $why = ''
    if ($entry.ProductCode -notmatch '^\{[0-9A-Fa-f\-]{36}\}$') { $why = 'its uninstall entry is not a Windows Installer product' }
    else {
        $log = Join-Path $WorkPath 'VMware-Tools-Uninstall.log'
        Write-GuestLog ('Uninstalling VMware Tools ' + $entry.Version + '. The log is ' + $log + '.')
        $process = Start-Process -FilePath (Join-Path $env:SystemRoot 'System32\msiexec.exe') -ArgumentList @('/x', $entry.ProductCode, '/qn', '/norestart', 'REBOOT=ReallySuppress', '/l*v', ('"' + $log + '"')) -Wait -PassThru -WindowStyle Hidden
        $code = [int]$process.ExitCode
        if ($code -eq 0 -or $code -eq 3010 -or $code -eq 1641) {
            Write-GuestLog ('VMware Tools was removed (exit code ' + $code + ').')
            return [pscustomobject]@{ ExitCode = $code; RestartRequired = ($code -ne 0); AlreadyRemoved = $false; Disabled = $false; Message = ('Removed VMware Tools' + $(if ($code -ne 0) { '; a restart finishes it.' } else { '.' })) }
        }
        $why = 'its uninstaller ended with code ' + $code + ' (most versions refuse to run outside VMware; see ' + $log + ')'
    }
    Write-GuestLog ('VMware Tools could not be uninstalled: ' + $why + '. Turning it off and removing it by hand instead.') 'WARN'
    $off = Disable-VmwareToolsComponents
    $gone = Remove-VmwareToolsLeftovers $entry
    return [pscustomobject]@{ ExitCode = $code; RestartRequired = $true; AlreadyRemoved = $false; Disabled = $true; Removed = $gone; Message = ('VMware Tools could not be uninstalled (' + $why + '), so its ' + $off.Components + ' service(s) and driver(s) were turned off, ' + $off.Devices.Count + ' hidden VMware device(s) removed, and it was ' + (Get-VmwareToolsRemovedText $gone)) }
}

function Invoke-OnlineDisks {
    $items = Get-PlanItems
    $done = 0
    foreach ($item in $items) {
        $number = [int]$item.number
        $disk = Get-Disk -Number $number -ErrorAction Stop
        if ($disk.IsBoot -or $disk.IsSystem) { continue }
        if ($disk.IsOffline) { Set-Disk -Number $number -IsOffline $false; Write-GuestLog ('Disk ' + $number + ' is online.') }
        if ((Get-Disk -Number $number).IsReadOnly) { Set-Disk -Number $number -IsReadOnly $false; Write-GuestLog ('Disk ' + $number + ' is writable.') }
        $done++
    }
    return [pscustomobject]@{ Disks = $done }
}

function Invoke-SaveBitLocker {
    if (-not (Get-Command -Name Get-BitLockerVolume -ErrorAction SilentlyContinue)) {
        Write-GuestLog 'BitLocker is not installed on this computer, so there are no keys to save.'
        return [pscustomobject]@{ NoBitLocker = $true; Volumes = @(); Suspended = @(); KeyFile = '' }
    }
    $volumes = @(Get-BitLockerVolume | Where-Object { [string]$_.VolumeStatus -ne 'FullyDecrypted' })
    if ($volumes.Count -eq 0) {
        Write-GuestLog 'No volume is encrypted with BitLocker.'
        return [pscustomobject]@{ NoBitLocker = $true; Volumes = @(); Suspended = @(); KeyFile = '' }
    }
    if (-not $ExportPath) { throw 'No folder was given for the recovery keys.' }
    if (-not (Test-Path -LiteralPath $ExportPath)) { New-Item -ItemType Directory -Path $ExportPath -Force | Out-Null }
    $lines = New-Object System.Collections.ArrayList
    [void]$lines.Add('BitLocker recovery keys for ' + $env:COMPUTERNAME + ', saved ' + (Get-Date).ToString('yyyy-MM-dd HH:mm') + '.')
    [void]$lines.Add('Keep this file somewhere safe and delete it once the migration is finished. Anyone with these keys can unlock the volumes.')
    [void]$lines.Add('')
    $names = @()
    foreach ($volume in $volumes) {
        $mount = [string]$volume.MountPoint
        $recovery = @($volume.KeyProtector | Where-Object { [string]$_.KeyProtectorType -eq 'RecoveryPassword' })
        if ($recovery.Count -eq 0) {
            # Without a recovery password there would be nothing to type at the recovery screen.
            Write-GuestLog ('Adding a recovery password protector to ' + $mount + '.')
            Add-BitLockerKeyProtector -MountPoint $mount -RecoveryPasswordProtector -WarningAction SilentlyContinue | Out-Null
            $recovery = @((Get-BitLockerVolume -MountPoint $mount).KeyProtector | Where-Object { [string]$_.KeyProtectorType -eq 'RecoveryPassword' })
        }
        foreach ($protector in $recovery) {
            [void]$lines.Add('Volume ' + $mount + '  Key ID ' + [string]$protector.KeyProtectorId + '  Recovery password ' + [string]$protector.RecoveryPassword)
        }
        $names += $mount
    }
    $keyFile = Join-Path $ExportPath ('BitLocker-Recovery-Keys-' + $env:COMPUTERNAME + '.txt')
    [IO.File]::WriteAllLines($keyFile, [string[]]$lines.ToArray(), (New-Object System.Text.UTF8Encoding($false)))
    Write-GuestLog ('Saved the recovery passwords for ' + ($names -join ', ') + ' to ' + $keyFile + '.')
    $suspended = @()
    foreach ($volume in $volumes) {
        if ([string]$volume.ProtectionStatus -eq 'On') {
            Suspend-BitLocker -MountPoint ([string]$volume.MountPoint) -RebootCount 0 | Out-Null
            $suspended += [string]$volume.MountPoint
            Write-GuestLog ('Suspended BitLocker on ' + [string]$volume.MountPoint + ' until it is resumed.')
        }
    }
    return [pscustomobject]@{ NoBitLocker = $false; Volumes = $names; Suspended = $suspended; KeyFile = $keyFile }
}

function ConvertTo-MacKey {
    param([string]$Mac)
    return (([string]$Mac) -replace '[^0-9A-Fa-f]', '').ToUpperInvariant()
}

# Chooses the new adapter for each recorded adapter with static settings:
# the MAC address the Hyper-V host gave the matching new adapter (plan
# adapters: capture MAC to new MAC), the same MAC when it was kept, or the
# only adapter when there is one of each. Anything else is not guessed.
function Get-AutoAdapterPairs {
    param([object[]]$Static, [object[]]$Present, [object[]]$Map)
    $pairs = @()
    $used = @{}
    foreach ($source in $Static) {
        $key = ConvertTo-MacKey $source.MacAddress
        $target = $null
        foreach ($entry in @($Map)) {
            if ((ConvertTo-MacKey $entry.capture) -eq $key -and (ConvertTo-MacKey $entry.mac)) {
                $target = @($Present | Where-Object { (ConvertTo-MacKey $_.MacAddress) -eq (ConvertTo-MacKey $entry.mac) }) | Select-Object -First 1
            }
        }
        if (-not $target) { $target = @($Present | Where-Object { (ConvertTo-MacKey $_.MacAddress) -eq $key }) | Select-Object -First 1 }
        $hardware = @($Present | Where-Object { $_.Description -notmatch 'KM-TEST Loopback|Microsoft Loopback' })
        if (-not $target -and @($Static).Count -eq 1 -and $hardware.Count -eq 1) { $target = $hardware[0] }
        if (-not $target) { throw ('No new adapter could be matched to ' + $source.Name + ' (' + $source.MacAddress + '). Choose it in Prepare and fix up.') }
        if ($used[[int]$target.InterfaceIndex]) { throw ('Two recorded adapters matched the new adapter ' + $target.Name + '. Choose them in Prepare and fix up.') }
        $used[[int]$target.InterfaceIndex] = $true
        $pairs += [pscustomobject]@{ Source = $source; Target = $target }
    }
    return $pairs
}

# The plan's new address for one recorded adapter, in the recording's form:
# the IPv4 manual addresses, IPv4 gateways and (when given) DNS servers are
# replaced; everything else (IPv6, suffix, WINS) stays as recorded.
function ConvertTo-NewAddressConfig {
    param([object]$Source, [object]$Entry)
    $copy = $Source | Select-Object *
    $copy.Static = $true
    $copy.Dhcp = $false
    $copy.Addresses = @(@($Source.Addresses | Where-Object { [string]$_.Address -match ':' }) + @([pscustomobject]@{ Address = [string]$Entry.address; PrefixLength = [int]$Entry.prefix; Family = 'IPv4'; Origin = 'Manual' }))
    if ([string]$Entry.gateway) {
        $copy.Gateways = @(@($Source.Gateways | Where-Object { [string]$_.NextHop -match ':' }) + @([pscustomobject]@{ NextHop = [string]$Entry.gateway; Metric = 0; Family = 'IPv4' }))
    } else {
        $copy.Gateways = @($Source.Gateways | Where-Object { [string]$_.NextHop -match ':' })
    }
    if (@($Entry.dns | Where-Object { $_ }).Count -gt 0) { $copy.DnsServers = @($Entry.dns | Where-Object { $_ }) }
    return $copy
}

# Runs the plan's one command with cmd.exe and waits for it (at most the
# plan's limit). Its output goes to files in the run folder, read back and
# cut to the last 2000 characters. A command still running at the limit is
# left running and reported.
function Invoke-CutoverCommand {
    param([string]$Text, [int]$Seconds)
    if ($Seconds -le 0) { $Seconds = 300 }
    $out = Join-Path $WorkPath 'Cutover-Command-Output.txt'
    $err = Join-Path $WorkPath 'Cutover-Command-Errors.txt'
    $cmd = Join-Path $env:SystemRoot 'System32\cmd.exe'
    Write-GuestLog ('Running the cutover command: ' + $Text)
    $process = Start-Process -FilePath $cmd -ArgumentList @('/d', '/c', $Text) -WorkingDirectory $env:SystemRoot -RedirectStandardOutput $out -RedirectStandardError $err -NoNewWindow -PassThru
    $finished = $process.WaitForExit($Seconds * 1000)
    $output = ''
    foreach ($file in @($out, $err)) { if (Test-Path -LiteralPath $file) { $output += [IO.File]::ReadAllText($file) } }
    $output = $output.Trim()
    if ($output.Length -gt 2000) { $output = '...' + $output.Substring($output.Length - 2000) }
    if (-not $finished) { return [pscustomobject]@{ Status = 'warning'; Message = ('The command was still running after ' + $Seconds + ' seconds and was left running. ' + $output).Trim() } }
    if ($process.ExitCode -ne 0) { return [pscustomobject]@{ Status = 'warning'; Message = ('The command ended with exit code ' + $process.ExitCode + '. ' + $output).Trim() } }
    return [pscustomobject]@{ Status = 'done'; Message = ('The command finished. ' + $output).Trim() }
}

# Reads dsregcmd /status (read only) into a table of its "Name : Value"
# lines. Entra ID (Azure AD) joined and hybrid joined computers keep their
# device keys in the TPM, so a VM that gets a new virtual TPM can no longer
# prove which device it is and work or school accounts stop signing in.
function Get-WorkAccountState {
    $tool = Join-Path $env:SystemRoot 'System32\dsregcmd.exe'
    if (-not (Test-Path -LiteralPath $tool)) { return $null }
    $run = Invoke-NativeTool $tool @('/status')
    $state = @{}
    foreach ($line in ($run.Output -split "`r?`n")) {
        if ($line -match '^\s*([A-Za-z][A-Za-z0-9 ]*?)\s*:\s*(.*?)\s*$') {
            $name = $Matches[1] -replace ' ', ''
            if (-not $state.ContainsKey($name)) { $state[$name] = $Matches[2] }
        }
    }
    return $state
}

# Turns Get-WorkAccountState into one fix-up step result.
function Get-WorkAccountStep {
    param($State)
    if (-not $State -or $State.Count -eq 0) { return [pscustomobject]@{ Status = 'skipped'; Message = 'Windows did not report its work or school account join state.' } }
    $entra = ([string]$State['AzureAdJoined']) -eq 'YES'
    if (-not $entra) { return [pscustomobject]@{ Status = 'skipped'; Message = 'This computer is not joined to Entra ID (Azure AD).' } }
    $hybrid = ([string]$State['DomainJoined']) -eq 'YES'
    $problems = @()
    foreach ($name in @('DeviceAuthStatus', 'KeySignTest')) {
        $value = [string]$State[$name]
        if ($value -and $value -match 'FAIL') { $problems += ($name + ' ' + $value) }
    }
    $kind = $(if ($hybrid) { 'hybrid joined (Active Directory and Entra ID)' } else { 'joined to Entra ID (Azure AD)' })
    if ($problems.Count -eq 0) { return [pscustomobject]@{ Status = 'done'; Message = ('This computer is ' + $kind + ' and its device keys still work.') } }
    $fix = $(if ($hybrid) { 'Sign in with a domain account, run dsregcmd /leave as administrator and restart: Windows joins again by itself after the next domain sign-in and Entra Connect sync.' } else { 'Sign in with a password (disconnect the network for a moment to use the saved sign-in if needed), run dsregcmd /leave as administrator, then Settings > Accounts > Access work or school > Connect > Join this device to Entra ID, and restart.' })
    return [pscustomobject]@{ Status = 'warning'; Message = ('This computer is ' + $kind + ', but its device keys were in the old virtual TPM, so Entra ID accounts and PINs cannot sign in (' + ($problems -join ', ') + '). ' + $fix + ' Then delete the old device entry in the Entra admin center.') }
}

function Invoke-AutoFixup {
    $platform = Get-Platform
    if ($platform.Name -eq 'VMware') { throw 'This computer still runs on VMware. The automatic fix-up runs only on the new VM after the cutover.' }
    $plan = $null
    if ($PlanPath -and (Test-Path -LiteralPath $PlanPath)) { $plan = Read-JsonFile $PlanPath }
    $want = @{ network = $true; ghosts = $true; disks = $true; tools = $true; activate = $true; restart = $true }
    if ($plan -and $plan.auto) { foreach ($name in @($want.Keys)) { if ($null -ne $plan.auto.$name) { $want[$name] = [bool]$plan.auto.$name } } }
    $map = @()
    if ($plan -and $plan.adapters) { $map = @($plan.adapters) }
    # The platform the VM came from: VMware unless the plan names another.
    $oldPlatform = 'VMware'
    $ghostPattern = 'vmxnet|VMware|E1000|82574L|PRO/1000'
    if ($plan -and $plan.auto -and [string]$plan.auto.oldPlatform -eq 'Hyper-V') { $oldPlatform = 'Hyper-V'; $ghostPattern = 'Hyper-V Network Adapter|21140-Based PCI Fast Ethernet' }
    $steps = New-Object System.Collections.ArrayList
    $step = { param($Name, $Status, $Message) [void]$steps.Add([pscustomobject]@{ Step = $Name; Status = $Status; Message = $Message }); Write-GuestLog ($Name + ': ' + $Message) $(if ($Status -eq 'failed') { 'ERROR' } elseif ($Status -eq 'warning') { 'WARN' } else { 'INFO' }) }
    $restart = $false
    $networkOk = $true
    Write-GuestLog ('Automatic fix-up of ' + $env:COMPUTERNAME + ' on ' + $platform.Name + '.')

    # 1. The old platform's hidden adapters, first, so their names and
    # addresses are free for the new adapters.
    if ($want.ghosts) {
        try {
            $old = @(Get-GhostAdapters | Where-Object { $_.Description -match $ghostPattern })
            foreach ($ghost in $old) { [SicmNetDevices]::Remove([string]$ghost.InstanceId) }
            if ($old.Count) { & $step 'Hidden adapters' 'done' ('Removed ' + $old.Count + ' hidden ' + $oldPlatform + ' adapter(s): ' + (@($old | ForEach-Object { $_.Description }) -join ', ') + '.') }
            else { & $step 'Hidden adapters' 'skipped' ('No hidden ' + $oldPlatform + ' adapters were found.') }
        } catch { & $step 'Hidden adapters' 'warning' ('The hidden adapters could not be removed: ' + $_.Exception.Message) }
    }

    # 2. Static IP settings from the recording.
    if ($want.network) {
        $capture = Get-Capture
        $static = @()
        if ($capture) { $static = @($capture.State.Adapters | Where-Object { $_.Static }) }
        # New addresses chosen in the plan's cutover actions, by the adapter's
        # MAC address inside the old guest. An adapter recorded with DHCP
        # takes its new static address too.
        $reip = @()
        if ($plan -and $plan.reip) { $reip = @($plan.reip) }
        if ($capture) {
            foreach ($entry in $reip) {
                $key = ConvertTo-MacKey $entry.capture
                if (@($static | Where-Object { (ConvertTo-MacKey $_.MacAddress) -eq $key }).Count -eq 0) {
                    $static += @($capture.State.Adapters | Where-Object { (ConvertTo-MacKey $_.MacAddress) -eq $key } | Select-Object -First 1)
                }
            }
        }
        if (-not $capture) {
            $networkOk = $false
            & $step 'IP settings' 'failed' $(if ($oldPlatform -eq 'Hyper-V') { 'No recording of the old VM''s network settings was found. Read the old Hyper-V host again while the VM runs and copy once more, or put the settings back in Prepare and fix up.' } else { 'No recording of the old VM''s network settings was found. Read vCenter again and copy once more, or put the settings back in Prepare and fix up.' })
        } elseif ($static.Count -eq 0) {
            & $step 'IP settings' 'skipped' 'Every recorded adapter used DHCP, so the new adapters keep DHCP.'
        } else {
            try {
                $present = @(Get-PresentAdapters)
                $pairs = @(Get-AutoAdapterPairs -Static $static -Present $present -Map $map)
                foreach ($pair in $pairs) {
                    $entry = @($reip | Where-Object { (ConvertTo-MacKey $_.capture) -eq (ConvertTo-MacKey $pair.Source.MacAddress) }) | Select-Object -First 1
                    if ($entry) { $pair.Source = ConvertTo-NewAddressConfig -Source $pair.Source -Entry $entry }
                }
                foreach ($pair in $pairs) {
                    foreach ($address in @($pair.Source.Addresses | Where-Object { $_.Origin -eq 'Manual' })) {
                        $owner = @($present | Where-Object { $_.InterfaceIndex -ne $pair.Target.InterfaceIndex -and @($_.Addresses | Where-Object { $_.Address -eq $address.Address }).Count -gt 0 })
                        if ($owner.Count -gt 0) { throw ($address.Address + ' is already in use on ' + $owner[0].Name + '.') }
                    }
                }
                $rollback = [pscustomobject]@{ Schema = 1; SavedAt = (Get-Date).ToString('o'); Adapters = @($pairs | ForEach-Object { $_.Target }) }
                Write-JsonFile (Join-Path $WorkPath $script:RollbackName) $rollback
                $done = @()
                foreach ($pair in $pairs) {
                    Set-AdapterConfiguration -InterfaceIndex $pair.Target.InterfaceIndex -Config $pair.Source -RestoreDhcp $false
                    if ($pair.Target.Name -ne $pair.Source.Name -and $pair.Source.Name -notmatch '^Network adapter \d+$') {
                        try { Rename-NetAdapter -Name $pair.Target.Name -NewName $pair.Source.Name -ErrorAction Stop } catch { Write-GuestLog ('The adapter kept its name ' + $pair.Target.Name + ': ' + $_.Exception.Message) 'WARN' }
                    }
                    $done += ((@($pair.Source.Addresses | Where-Object { $_.Origin -eq 'Manual' } | ForEach-Object { Format-AddressWithMask $_.Address $_.PrefixLength })) -join ', ')
                }
                # Windows marks an address another computer answers for as
                # Duplicate and does not use it.
                Start-Sleep -Seconds 5
                $duplicate = @()
                foreach ($pair in $pairs) {
                    $duplicate += @(Get-NetIPAddress -InterfaceIndex $pair.Target.InterfaceIndex -ErrorAction SilentlyContinue | Where-Object { [string]$_.AddressState -eq 'Duplicate' } | ForEach-Object { [string]$_.IPAddress })
                }
                if ($duplicate.Count -gt 0) {
                    $networkOk = $false
                    & $step 'IP settings' 'failed' ('Another computer on the network answers for ' + ($duplicate -join ', ') + ', so Windows does not use it. Make sure the old VM is off and disconnected, then use Put back IP settings again.')
                } else {
                    $answer = ''
                    $gateway = @($pairs | ForEach-Object { @($_.Source.Gateways) } | Where-Object { [string]$_.NextHop -notmatch ':' } | Select-Object -First 1)
                    if ($gateway.Count -gt 0) {
                        $reached = [bool](Test-Connection -ComputerName ([string]$gateway[0].NextHop) -Count 2 -Quiet -ErrorAction SilentlyContinue)
                        $answer = $(if ($reached) { ' The gateway ' + $gateway[0].NextHop + ' answers.' } else { ' The gateway ' + $gateway[0].NextHop + ' does not answer yet: check the switch and VLAN.' })
                    }
                    $what = 'Put back '
                    if ($reip.Count -gt 0) { $what = 'Put on (new addresses from the plan where chosen) ' }
                    & $step 'IP settings' 'done' ($what + ($done -join '; ') + ' with the gateway and DNS servers.' + $answer)
                }
            } catch {
                $networkOk = $false
                & $step 'IP settings' 'failed' $_.Exception.Message
            }
        }
    }

    # 3. Data disks that came up offline or read-only (the SAN policy).
    if ($want.disks) {
        try {
            $offline = @(Get-Disk -ErrorAction Stop | Where-Object { -not $_.IsBoot -and -not $_.IsSystem -and ($_.IsOffline -or $_.IsReadOnly) })
            foreach ($disk in $offline) {
                if ($disk.IsOffline) { Set-Disk -Number $disk.Number -IsOffline $false }
                if ((Get-Disk -Number $disk.Number).IsReadOnly) { Set-Disk -Number $disk.Number -IsReadOnly $false }
            }
            if ($offline.Count) { & $step 'Disks' 'done' ('Brought disk(s) ' + (@($offline | ForEach-Object { $_.Number }) -join ', ') + ' online.') }
            else { & $step 'Disks' 'skipped' 'Every disk is already online.' }
        } catch { & $step 'Disks' 'warning' ('The disks could not be brought online: ' + $_.Exception.Message) }
    }

    # 4. VMware Tools, with its own uninstaller, or turned off when that refuses.
    if ($want.tools) {
        try {
            $removed = Invoke-RemoveVmwareTools
            if ($removed.AlreadyRemoved) { & $step 'VMware Tools' 'skipped' $removed.Message }
            else { if ($removed.RestartRequired) { $restart = $true }; & $step 'VMware Tools' 'done' $removed.Message }
        } catch { & $step 'VMware Tools' 'warning' $_.Exception.Message }
    }

    # 5. Activation: only channels that activate again on their own terms.
    if ($want.activate) {
        try {
            $license = Get-LicenseState
            if (-not $license) { & $step 'Activation' 'warning' 'Windows activation could not be read.' }
            elseif ($license.Licensed) { & $step 'Activation' 'skipped' ('Windows is activated (' + $license.Channel + ').') }
            elseif ($license.Channel -eq 'OEM') { & $step 'Activation' 'warning' 'Windows uses an OEM licence, which belongs to the old hardware. Install a licence valid for this VM in Prepare and fix up.' }
            elseif ($license.Channel -eq 'AVMA') { & $step 'Activation' 'skipped' 'Windows uses AVMA; the Hyper-V host activates it.' }
            else {
                $after = $null
                try { $after = Invoke-Activate } catch { & $step 'Activation' 'warning' $_.Exception.Message }
                if ($after) { & $step 'Activation' $(if ($after.Licensed) { 'done' } else { 'warning' }) ('Windows activation: ' + $after.Status + ' (' + $after.Channel + ').') }
            }
        } catch { & $step 'Activation' 'warning' ('Activation could not be checked: ' + $_.Exception.Message) }
    }

    # Work or school account: read only. Entra ID joined computers keep
    # their device keys in the TPM, which does not move with the disks.
    try {
        $work = Get-WorkAccountStep (Get-WorkAccountState)
        if ($work.Status -ne 'skipped') { & $step 'Work or school account' $work.Status $work.Message }
    } catch { & $step 'Work or school account' 'warning' ('The Entra ID join state could not be read: ' + $_.Exception.Message) }

    # Hardware identity: the UUID and serial number the cutover gave the new
    # VM, read back as Windows reports them. Management agents (RMM, remote
    # access) that key a machine on these list a VM twice when they differ.
    if ($plan -and $plan.identity) {
        try {
            $expect = $plan.identity
            $seen = @(); $wrong = @()
            if ([string]$expect.uuid) {
                $uuid = [string](@(Get-CimInstance -ClassName Win32_ComputerSystemProduct -ErrorAction Stop)[0].UUID)
                if ($uuid.Trim('{} ') -ieq ([string]$expect.uuid).Trim('{} ')) { $seen += ('UUID ' + $uuid) } else { $wrong += ('UUID ' + $uuid + ' (expected ' + ([string]$expect.uuid).Trim('{} ') + ')') }
            }
            if ([string]$expect.serial) {
                $serial = [string](@(Get-CimInstance -ClassName Win32_BIOS -ErrorAction Stop)[0].SerialNumber)
                if ($serial.Trim() -ceq ([string]$expect.serial).Trim()) { $seen += ('serial number ' + $serial) } else { $wrong += ('serial number ' + $serial + ' (expected ' + ([string]$expect.serial).Trim() + ')') }
            }
            if ($wrong.Count) { & $step 'Hardware identity' 'warning' ('Windows reports ' + ($wrong -join ', ') + ', so management agents may list this VM as a new machine. Shut the VM down and use Give a moved VM the old VMware VM''s hardware identity in Prepare and fix up.') }
            else { & $step 'Hardware identity' 'done' ('Windows reports the old VM''s ' + ($seen -join ' and ') + ', so management agents see the same machine.') }
        } catch { & $step 'Hardware identity' 'warning' ('The hardware identity could not be read: ' + $_.Exception.Message) }
    }

    # 6. Services restarted in the order the plan lists them, then one
    # command of the operator's own (cutover actions, rule 119). Neither
    # fails the fix-up: they run after the network is right.
    if ($plan -and $plan.services) {
        $restarted = @(); $problems = @()
        foreach ($name in @($plan.services)) {
            try {
                $service = Get-Service -Name ([string]$name) -ErrorAction Stop
                if ([string]$service.Status -eq 'Running') { Restart-Service -Name $service.Name -Force -ErrorAction Stop } else { Start-Service -Name $service.Name -ErrorAction Stop }
                $service.WaitForStatus('Running', [TimeSpan]::FromSeconds(120))
                $restarted += $service.Name
            } catch { $problems += ([string]$name + ': ' + $_.Exception.Message) }
        }
        if ($problems.Count -gt 0) { & $step 'Services' 'warning' ('Restarted ' + $(if ($restarted.Count) { $restarted -join ', ' } else { 'none' }) + '. Not running: ' + ($problems -join '; ')) }
        else { & $step 'Services' 'done' ('Restarted in order: ' + ($restarted -join ', ') + '.') }
    }
    if ($plan -and $plan.command -and [string]$plan.command.text) {
        try { $ran = Invoke-CutoverCommand -Text ([string]$plan.command.text) -Seconds ([int]$plan.command.seconds); & $step 'Command' $ran.Status $ran.Message }
        catch { & $step 'Command' 'warning' ('The command did not run: ' + $_.Exception.Message) }
    }

    # 7. A restart to finish removing VMware Tools, after the result is back.
    $restarting = $false
    if ($restart -and $want.restart -and $networkOk) {
        try {
            $shutdown = Join-Path $env:SystemRoot 'System32\shutdown.exe'
            $null = & $shutdown /r /t 60 /d p:4:2 /c 'Server Inventory and Migration Manager: restarting to finish removing VMware Tools after the move.'
            $restarting = $true
            & $step 'Restart' 'done' 'Windows restarts in one minute to finish removing VMware Tools.'
        } catch { & $step 'Restart' 'warning' ('Restart the VM to finish removing VMware Tools: ' + $_.Exception.Message) }
    } elseif ($restart) {
        & $step 'Restart' 'warning' 'Restart the VM to finish removing VMware Tools.'
    }
    return [pscustomobject]@{ Computer = $env:COMPUTERNAME; Platform = $platform.Name; NetworkOk = $networkOk; Restarting = $restarting; Steps = @($steps) }
}

function Get-RoleService {
    param([string]$Name)
    try {
        $s = Get-WmiObject -Class Win32_Service -Filter ("Name='" + ($Name -replace "'", "''") + "'") -ErrorAction Stop
        if (-not $s) { return $null }
        return [pscustomobject]@{ name = [string]$s.Name; state = [string]$s.State; start = [string]$s.StartMode }
    } catch { return $null }
}

function Invoke-RoleSql {
    param([string]$Database, [string]$Server, [string]$Query, [int]$Timeout = 30)
    $connection = New-Object System.Data.SqlClient.SqlConnection
    $connection.ConnectionString = 'Server=' + $Server + ';Database=' + $Database + ';Integrated Security=SSPI;Connect Timeout=15;Application Name=Server Inventory and Migration Manager role check'
    try {
        $connection.Open()
        $command = $connection.CreateCommand()
        $command.CommandText = $Query
        $command.CommandTimeout = $Timeout
        $table = New-Object System.Data.DataTable
        $reader = $command.ExecuteReader()
        $table.Load($reader)
        return ,$table
    } finally { $connection.Dispose() }
}

function Get-RoleSqlFacts {
    param([bool]$CheckDb)
    $facts = [pscustomobject]@{ instances = @(); errors = @() }
    $names = @()
    try {
        $key = Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Microsoft SQL Server\Instance Names\SQL' -ErrorAction Stop
        foreach ($p in $key.PSObject.Properties) { if ($p.Name -notlike 'PS*') { $names += [pscustomobject]@{ name = $p.Name; id = [string]$p.Value } } }
    } catch { }
    foreach ($svc in @(Get-WmiObject -Class Win32_Service -Filter "Name='MSSQLSERVER' OR Name LIKE 'MSSQL$%'" -ErrorAction SilentlyContinue)) {
        $n = 'MSSQLSERVER'
        if ($svc.Name -like 'MSSQL$*') { $n = $svc.Name.Substring(6) }
        if (-not (@($names | Where-Object { $_.name -eq $n }).Count)) { $names += [pscustomobject]@{ name = $n; id = '' } }
    }
    $browser = Get-RoleService 'SQLBrowser'
    $instances = @()
    foreach ($entry in $names) {
        $isDefault = $entry.name -eq 'MSSQLSERVER'
        $serviceName = 'MSSQLSERVER'; $agentName = 'SQLSERVERAGENT'; $server = '.'
        if (-not $isDefault) { $serviceName = 'MSSQL$' + $entry.name; $agentName = 'SQLAgent$' + $entry.name; $server = '.\' + $entry.name }
        $instance = [pscustomobject]@{ name = $entry.name; service = (Get-RoleService $serviceName); agent = (Get-RoleService $agentName); browser = $browser; errorLog = @(); errorLogPath = ''; errorLogError = ''; tcpPort = ''; listening = $null; connectError = ''; databases = @(); queries = @(); checkdb = @(); clustered = $false; maxMemoryMB = $null; sysadmin = $null; memoryError = '' }
        $root = ''
        if ($entry.id) { $root = 'HKLM:\SOFTWARE\Microsoft\Microsoft SQL Server\' + $entry.id }
        if ($root) {
            try {
                if (Test-Path -LiteralPath ($root + '\Cluster')) { $instance.clustered = $true }
                $params = Get-ItemProperty -LiteralPath ($root + '\MSSQLServer\Parameters') -ErrorAction Stop
                foreach ($p in $params.PSObject.Properties) { if ([string]$p.Value -like '-e*') { $instance.errorLogPath = ([string]$p.Value).Substring(2) } }
            } catch { }
            try {
                $tcp = Get-ItemProperty -LiteralPath ($root + '\MSSQLServer\SuperSocketNetLib\Tcp\IPAll') -ErrorAction Stop
                $port = [string]$tcp.TcpPort
                if (-not $port) { $port = [string]$tcp.TcpDynamicPorts }
                $instance.tcpPort = ($port -split ',')[0].Trim()
            } catch { }
        }
        if ($instance.errorLogPath) {
            try {
                $lines = @(Get-Content -LiteralPath $instance.errorLogPath -ErrorAction Stop | Select-Object -Last 3000)
                # Only what SQL Server logged since it last started.
                $start = 0
                for ($i = $lines.Count - 1; $i -ge 0; $i--) { if ($lines[$i] -match 'Microsoft SQL Server \d{4}') { $start = $i; break } }
                if ($lines.Count -gt 0) { $instance.errorLog = @($lines[$start..($lines.Count - 1)]) }
            } catch { $instance.errorLogError = $_.Exception.Message }
        } else { $instance.errorLogError = 'The error log path was not found in the registry.' }
        if ($instance.tcpPort -match '^\d+$') {
            try {
                $listen = @(Get-NetTCPConnection -State Listen -LocalPort ([int]$instance.tcpPort) -ErrorAction Stop)
                $instance.listening = ($listen.Count -gt 0)
            } catch { $instance.listening = $false }
        }
        if ($instance.service -and $instance.service.state -eq 'Running' -and -not $instance.clustered) {
            try {
                $dbs = Invoke-RoleSql 'master' $server 'SELECT name, state_desc FROM sys.databases ORDER BY database_id'
                $list = @()
                foreach ($row in $dbs.Rows) { $list += [pscustomobject]@{ name = [string]$row[0]; state = [string]$row[1] } }
                $instance.databases = $list
                try {
                    $mem = Invoke-RoleSql 'master' $server "SELECT CAST(value_in_use AS bigint), IS_SRVROLEMEMBER('sysadmin') FROM sys.configurations WHERE name = 'max server memory (MB)'"
                    if ($mem.Rows.Count -gt 0) {
                        $instance.maxMemoryMB = [long]$mem.Rows[0][0]
                        if ($mem.Rows[0][1] -isnot [DBNull]) { $instance.sysadmin = ([int]$mem.Rows[0][1] -eq 1) }
                    }
                } catch { $instance.memoryError = $_.Exception.Message }
                $queries = @()
                foreach ($db in $list) {
                    if ($db.state -ne 'ONLINE') { continue }
                    $started = Get-Date
                    try {
                        $null = Invoke-RoleSql $db.name $server 'SELECT TOP 1 name FROM sys.objects'
                        $queries += [pscustomobject]@{ db = $db.name; ok = $true; error = ''; seconds = [int]((Get-Date) - $started).TotalSeconds }
                    } catch { $queries += [pscustomobject]@{ db = $db.name; ok = $false; error = $_.Exception.Message; seconds = 0 } }
                }
                $instance.queries = $queries
                if ($CheckDb) {
                    $results = @()
                    foreach ($name in @('master', 'msdb', 'model')) {
                        $started = Get-Date
                        try {
                            $null = Invoke-RoleSql $name $server 'DBCC CHECKDB WITH PHYSICAL_ONLY, NO_INFOMSGS' 1800
                            $results += [pscustomobject]@{ db = $name; ok = $true; error = ''; seconds = [int]((Get-Date) - $started).TotalSeconds }
                        } catch { $results += [pscustomobject]@{ db = $name; ok = $false; error = $_.Exception.Message; seconds = [int]((Get-Date) - $started).TotalSeconds } }
                    }
                    $instance.checkdb = $results
                }
            } catch { $instance.connectError = $_.Exception.Message }
        }
        $instances += $instance
    }
    $facts.instances = $instances
    return $facts
}

function Invoke-RoleTool {
    param([string]$Name, [string[]]$Arguments)
    $path = Join-Path $env:SystemRoot ('System32\' + $Name)
    if (-not (Test-Path -LiteralPath $path)) { return @() }
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try { return @(& $path @Arguments 2>&1 | ForEach-Object { [string]$_ }) } finally { $ErrorActionPreference = $previous }
}

function Get-RoleDcFacts {
    $facts = [pscustomobject]@{ isDC = $false; domainName = ''; services = @(); shares = @(); sysvolReplication = ''; dfsrState = $null; dcdiagPassed = @(); dcdiagFailed = @(); dcdiagText = @(); replLinks = 0; replFailing = @(); timeSource = ''; nltestOk = $false; nltestText = ''; dnsOk = $false; dnsText = ''; rollbackEvents = @(); highestUSN = ''; errors = @() }
    $cs = Get-WmiObject -Class Win32_ComputerSystem
    if ([int]$cs.DomainRole -lt 4) { return $facts }
    $facts.isDC = $true
    $facts.domainName = [string]$cs.Domain
    $services = @()
    foreach ($n in @('NTDS', 'DNS', 'Netlogon', 'Kdc', 'DFSR', 'NtFrs')) { $s = Get-RoleService $n; if ($s) { $services += $s } }
    $facts.services = $services
    try { $facts.shares = @(Get-WmiObject -Class Win32_Share -ErrorAction Stop | ForEach-Object { [string]$_.Name }) } catch { $facts.errors += $_.Exception.Message }
    try {
        $folder = @(Get-WmiObject -Namespace 'root\MicrosoftDFS' -Class DfsrReplicatedFolderInfo -Filter "ReplicatedFolderName='SYSVOL Share'" -ErrorAction Stop)
        if ($folder.Count -gt 0) { $facts.sysvolReplication = 'DFSR'; $facts.dfsrState = [int]$folder[0].State }
    } catch { }
    if (-not $facts.sysvolReplication) {
        $frs = Get-RoleService 'NtFrs'
        if ($frs -and $frs.state -eq 'Running') { $facts.sysvolReplication = 'FRS' } else { $facts.sysvolReplication = 'unknown' }
    }
    $diag = Invoke-RoleTool 'dcdiag.exe' @('/q')
    $all = Invoke-RoleTool 'dcdiag.exe' @()
    foreach ($line in $all) {
        if ($line -match 'passed test (\S+)') { $facts.dcdiagPassed += $Matches[1] }
        elseif ($line -match 'failed test (\S+)') { $facts.dcdiagFailed += $Matches[1] }
    }
    if (-not $facts.dcdiagPassed.Count -and -not $facts.dcdiagFailed.Count) { $facts.dcdiagText = @($diag | Select-Object -First 20) }
    $csv = Invoke-RoleTool 'repadmin.exe' @('/showrepl', 'localhost', '/csv')
    # Columns by position because the headers are localized: 3 naming
    # context, 5 source DC, 7 number of failures.
    $rows = @($csv | Where-Object { $_ -match '^showrepl_' -and $_ -notmatch '^showrepl_COLUMNS' } | ConvertFrom-Csv -Header (0..10 | ForEach-Object { 'c' + $_ }))
    foreach ($row in $rows) {
        $facts.replLinks++
        $failures = 0
        [void][int]::TryParse([string]$row.c7, [ref]$failures)
        if ($failures -gt 0) { $facts.replFailing += ([string]$row.c3 + ' from ' + [string]$row.c5 + ': ' + $failures + ' failure(s)') }
    }
    $time = Invoke-RoleTool 'w32tm.exe' @('/query', '/source')
    $facts.timeSource = (($time | Where-Object { $_.Trim() }) -join ' ').Trim()
    $nl = Invoke-RoleTool 'nltest.exe' @('/dsgetdc:' + $facts.domainName)
    $facts.nltestOk = [bool]($nl | Where-Object { $_ -match 'completed successfully' })
    if (-not $facts.nltestOk) { $facts.nltestText = (($nl | Select-Object -First 3) -join ' ') }
    try {
        $answer = @([System.Net.Dns]::GetHostAddresses($facts.domainName))
        $facts.dnsOk = ($answer.Count -gt 0)
    } catch { $facts.dnsText = $_.Exception.Message }
    try {
        $boot = (Get-WmiObject -Class Win32_OperatingSystem).ConvertToDateTime((Get-WmiObject -Class Win32_OperatingSystem).LastBootUpTime)
        $events = @(Get-WinEvent -FilterHashtable @{ LogName = 'Directory Service'; Id = 2095, 1988; StartTime = $boot } -ErrorAction Stop)
        $facts.rollbackEvents = @($events | Select-Object -First 10 | ForEach-Object { [pscustomobject]@{ id = [int]$_.Id; time = $_.TimeCreated.ToUniversalTime().ToString('o'); message = ([string]$_.Message).Split("`n")[0] } })
    } catch { }
    try {
        $rootDse = [ADSI]'LDAP://localhost/RootDSE'
        $facts.highestUSN = [string]$rootDse.highestCommittedUSN
    } catch { $facts.errors += ('RootDSE: ' + $_.Exception.Message) }
    return $facts
}

function Invoke-SqlMemory {
    # Sets SQL Server's maximum memory on the new VM to the value the role
    # checks offered, only while it still holds the value they read. Needs a
    # login that is a sysadmin; changes nothing else (show advanced options
    # is put back as it was).
    $plan = Read-JsonFile $PlanPath
    $name = [string]$plan.instance
    if ($name -notmatch '^[A-Za-z0-9_$#]{1,32}$') { throw 'The SQL Server instance name is not valid.' }
    $target = [long]$plan.maxMB
    $expect = [long]$plan.expectMB
    if ($target -lt 512) { throw 'The maximum memory to set is too small.' }
    $server = '.'
    if ($name -ne 'MSSQLSERVER') { $server = '.\' + $name }
    $now = Invoke-RoleSql 'master' $server "SELECT CAST(value_in_use AS bigint), IS_SRVROLEMEMBER('sysadmin') FROM sys.configurations WHERE name = 'max server memory (MB)'"
    if ($now.Rows.Count -eq 0) { throw 'SQL Server did not report its maximum memory.' }
    $current = [long]$now.Rows[0][0]
    if ($now.Rows[0][1] -is [DBNull] -or [int]$now.Rows[0][1] -ne 1) { throw ('The account is not a sysadmin in SQL Server ' + $name + ', so its maximum memory was not changed.') }
    if ($current -ne $expect) { throw ('SQL Server ' + $name + ' maximum memory is now ' + $current + ' MB, not the ' + $expect + ' MB the check read, so it was not changed. Run the role checks again.') }
    $adv = Invoke-RoleSql 'master' $server "SELECT CAST(value_in_use AS int) FROM sys.configurations WHERE name = 'show advanced options'"
    $advanced = [int]$adv.Rows[0][0]
    try {
        if ($advanced -eq 0) { $null = Invoke-RoleSql 'master' $server "EXEC sys.sp_configure N'show advanced options', 1; RECONFIGURE;" }
        $null = Invoke-RoleSql 'master' $server ("EXEC sys.sp_configure N'max server memory (MB)', " + $target + "; RECONFIGURE;")
    } finally {
        if ($advanced -eq 0) { try { $null = Invoke-RoleSql 'master' $server "EXEC sys.sp_configure N'show advanced options', 0; RECONFIGURE;" } catch { Write-GuestLog ('Show advanced options could not be put back: ' + $_.Exception.Message) } }
    }
    $after = Invoke-RoleSql 'master' $server "SELECT CAST(value_in_use AS bigint) FROM sys.configurations WHERE name = 'max server memory (MB)'"
    $set = [long]$after.Rows[0][0]
    if ($set -ne $target) { throw ('SQL Server ' + $name + ' reports ' + $set + ' MB after the change, not ' + $target + ' MB.') }
    Write-GuestLog ('SQL Server ' + $name + ' maximum memory changed from ' + $current + ' MB to ' + $set + ' MB.')
    return [pscustomobject]@{ instance = $name; oldMB = $current; newMB = $set }
}

function Wait-SqlServiceState {
    param([string]$Name, [string]$State, [int]$Seconds = 180)
    $sc = New-Object System.ServiceProcess.ServiceController($Name)
    try { $sc.WaitForStatus($State, [TimeSpan]::FromSeconds($Seconds)) } catch { throw ('SQL Server service ' + $Name + ' did not reach ' + $State + ' within ' + $Seconds + ' seconds.') }
}

function Invoke-SqlMemoryRestart {
    # Microsoft's documented way in for a local administrator when no login
    # works: start the instance once with -m restricted to one program name;
    # the local Administrators group is then sysadmin for that one start. The
    # -m flag is never saved in the service, so any later restart clears it.
    Add-Type -AssemblyName System.ServiceProcess
    $plan = Read-JsonFile $PlanPath
    $name = [string]$plan.instance
    if ($name -notmatch '^[A-Za-z0-9_$#]{1,32}$') { throw 'The SQL Server instance name is not valid.' }
    $target = [long]$plan.maxMB
    $mode = [string]$plan.mode
    $expect = [long]$plan.expectMB
    if ($target -lt 512) { throw 'The maximum memory to set is too small.' }
    if ($mode -ne 'lower' -and $mode -ne 'restore') { throw 'The change to make is not valid.' }
    $serviceName = 'MSSQLSERVER'; $agentName = 'SQLSERVERAGENT'; $server = '.'
    if ($name -ne 'MSSQLSERVER') { $serviceName = 'MSSQL$' + $name; $agentName = 'SQLAgent$' + $name; $server = '.\' + $name }
    $svc = Get-RoleService $serviceName
    if (-not $svc -or $svc.state -ne 'Running') { throw ('SQL Server ' + $name + ' is not running, so nothing was changed.') }
    $root = ''
    try {
        $id = (Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Microsoft SQL Server\Instance Names\SQL' -ErrorAction Stop).$name
        if ($id) { $root = 'HKLM:\SOFTWARE\Microsoft\Microsoft SQL Server\' + $id }
    } catch { }
    if ($root -and (Test-Path -LiteralPath ($root + '\Cluster'))) { throw ('SQL Server ' + $name + ' is a failover cluster instance, so it is not restarted from here.') }
    # Refuse while anything outside this VM is connected to SQL Server.
    $procId = (Get-WmiObject -Class Win32_Service -Filter ("Name='" + ($serviceName -replace "'", "''") + "'")).ProcessId
    $outside = @()
    try {
        $outside = @(Get-NetTCPConnection -State Established -OwningProcess $procId -ErrorAction Stop | Where-Object { $_.RemoteAddress -notmatch '^(127\.|::1$|0\.0\.0\.0$|::$)' -and $_.RemoteAddress -ne $_.LocalAddress })
    } catch { throw ('The connections to SQL Server could not be read, so nothing was changed: ' + $_.Exception.Message) }
    if ($outside.Count -gt 0) { throw ('SQL Server ' + $name + ' has ' + $outside.Count + ' connection(s) from other computers (' + ((@($outside | ForEach-Object { [string]$_.RemoteAddress } | Select-Object -Unique) -join ', ')) + '), so it was not restarted. Try again before users come back, or set the maximum memory with a sysadmin login.') }
    $agent = Get-RoleService $agentName
    $agentWasRunning = ($agent -and $agent.state -eq 'Running')
    $app = 'ServerInventoryMaxMemory'
    $result = [pscustomobject]@{ instance = $name; oldMB = 0; newMB = 0; changed = $false; restarted = $false; listening = $false; note = '' }
    $failure = $null
    $touched = $false
    try {
        if ($agentWasRunning) { Stop-Service -Name $agentName -ErrorAction Stop; Wait-SqlServiceState $agentName 'Stopped' 120 }
        $touched = $true
        Stop-Service -Name $serviceName -ErrorAction Stop
        Wait-SqlServiceState $serviceName 'Stopped' 300
        Write-GuestLog ('SQL Server ' + $name + ' stopped; starting it once in single-user mode for ' + $app + '.')
        $sc = New-Object System.ServiceProcess.ServiceController($serviceName)
        $sc.Start(@('-m' + $app))
        Wait-SqlServiceState $serviceName 'Running' 300
        $connection = New-Object System.Data.SqlClient.SqlConnection
        $connection.ConnectionString = 'Server=' + $server + ';Database=master;Integrated Security=SSPI;Connect Timeout=15;Application Name=' + $app
        $opened = $false
        for ($i = 0; $i -lt 24 -and -not $opened; $i++) {
            try { $connection.Open(); $opened = $true } catch { Start-Sleep -Seconds 5 }
        }
        if (-not $opened) { throw ('SQL Server ' + $name + ' did not accept the single-user connection.') }
        try {
            $command = $connection.CreateCommand()
            $command.CommandTimeout = 60
            $command.CommandText = "SELECT CAST(value_in_use AS bigint) FROM sys.configurations WHERE name = 'max server memory (MB)'"
            $current = [long]$command.ExecuteScalar()
            $command.CommandText = "SELECT CAST(value_in_use AS int) FROM sys.configurations WHERE name = 'show advanced options'"
            $advanced = [int]$command.ExecuteScalar()
            $result.oldMB = $current
            $result.newMB = $current
            $change = ($mode -eq 'lower' -and $current -gt $target) -or ($mode -eq 'restore' -and $current -eq $expect -and $current -ne $target)
            if (-not $change) {
                $result.note = 'SQL Server ' + $name + ' maximum memory is ' + $current + ' MB, so it was left as it is.'
            } else {
                if ($advanced -eq 0) { $command.CommandText = "EXEC sys.sp_configure N'show advanced options', 1; RECONFIGURE;"; $null = $command.ExecuteNonQuery() }
                $command.CommandText = "EXEC sys.sp_configure N'max server memory (MB)', " + $target + "; RECONFIGURE;"
                $null = $command.ExecuteNonQuery()
                if ($advanced -eq 0) { $command.CommandText = "EXEC sys.sp_configure N'show advanced options', 0; RECONFIGURE;"; $null = $command.ExecuteNonQuery() }
                $command.CommandText = "SELECT CAST(value_in_use AS bigint) FROM sys.configurations WHERE name = 'max server memory (MB)'"
                $result.newMB = [long]$command.ExecuteScalar()
                $result.changed = $true
            }
        } finally { $connection.Dispose() }
    } catch { $failure = $_.Exception.Message }
    finally {
        # Always end with SQL Server started normally, and Agent as it was.
        try {
            if ($touched) {
                $state = (New-Object System.ServiceProcess.ServiceController($serviceName)).Status
                if ([string]$state -ne 'Stopped') { Stop-Service -Name $serviceName -Force -ErrorAction Stop; Wait-SqlServiceState $serviceName 'Stopped' 300 }
                Start-Service -Name $serviceName -ErrorAction Stop
                Wait-SqlServiceState $serviceName 'Running' 300
            }
            $result.restarted = $true
            if ($agentWasRunning) { Start-Service -Name $agentName -ErrorAction Stop }
        } catch {
            $failure = (@($failure, ('SQL Server ' + $name + ' did not start again normally: ' + $_.Exception.Message + ' Start it in Services, or restart the VM.')) | Where-Object { $_ }) -join ' '
        }
    }
    if ($result.restarted) {
        $port = ''
        if ($root) { try { $tcp = Get-ItemProperty -LiteralPath ($root + '\MSSQLServer\SuperSocketNetLib\Tcp\IPAll') -ErrorAction Stop; $port = [string]$tcp.TcpPort; if (-not $port) { $port = [string]$tcp.TcpDynamicPorts }; $port = ($port -split ',')[0].Trim() } catch { } }
        $procId = (Get-WmiObject -Class Win32_Service -Filter ("Name='" + ($serviceName -replace "'", "''") + "'")).ProcessId
        for ($i = 0; $i -lt 24 -and -not $result.listening; $i++) {
            try {
                $listen = @(Get-NetTCPConnection -State Listen -OwningProcess $procId -ErrorAction Stop)
                if ($port -match '^\d+$') { $listen = @($listen | Where-Object { $_.LocalPort -eq [int]$port }) }
                $result.listening = ($listen.Count -gt 0)
            } catch { }
            if (-not $result.listening) { Start-Sleep -Seconds 5 }
        }
    }
    if ($failure) { throw $failure }
    if (-not $result.listening) { throw ('SQL Server ' + $name + ' started again normally but is not listening for connections yet. Run the role checks again in a minute.') }
    Write-GuestLog ('SQL Server ' + $name + ' maximum memory ' + $result.oldMB + ' MB to ' + $result.newMB + ' MB; restarted normally.')
    return $result
}

function Invoke-RoleCheck {
    $plan = $null
    if ($PlanPath -and (Test-Path -LiteralPath $PlanPath)) { $plan = Read-JsonFile $PlanPath }
    $roles = @()
    if ($plan) { $roles = @($plan.roles) }
    $os = Get-WmiObject -Class Win32_OperatingSystem
    $cs = Get-WmiObject -Class Win32_ComputerSystem
    $profiles = @()
    try { $profiles = @(Get-NetConnectionProfile -ErrorAction Stop | ForEach-Object { [pscustomobject]@{ name = [string]$_.Name; category = [string]$_.NetworkCategory } }) } catch { }
    $result = [pscustomobject]@{ computer = $env:COMPUTERNAME; memoryMB = [long]([double]$cs.TotalPhysicalMemory / 1MB); bootTime = $os.ConvertToDateTime($os.LastBootUpTime).ToUniversalTime().ToString('o'); domain = [string]$cs.Domain; domainRole = [int]$cs.DomainRole; profiles = $profiles; sql = $null; dc = $null; otherServices = @() }
    if ($roles -contains 'sql') {
        $result.sql = Get-RoleSqlFacts ([bool]$plan.checkdb)
        # Services that share the VM's memory with SQL Server (read only).
        $others = @()
        try {
            foreach ($svc in @(Get-WmiObject -Class Win32_Service -Filter "State='Running'" -ErrorAction Stop | Where-Object { [string]$_.Name -match '^(MSSQLServerOLAPService|MSOLAP\$.+|ReportServer(\$.+)?|SQLServerReportingServices|PowerBIReportServer|MsDtsServer\d*)$' })) {
                $ws = [long]0
                try {
                    $proc = Get-WmiObject -Class Win32_Process -Filter ('ProcessId=' + [int]$svc.ProcessId) -ErrorAction Stop
                    if ($proc) { $ws = [long]([double]$proc.WorkingSetSize / 1MB) }
                } catch { }
                $others += [pscustomobject]@{ name = [string]$svc.Name; display = [string]$svc.DisplayName; workingSetMB = $ws }
            }
        } catch { }
        $result.otherServices = $others
    }
    if ($roles -contains 'dc') { $result.dc = Get-RoleDcFacts }
    Write-GuestLog ('Role checks read on ' + $env:COMPUTERNAME + '.')
    return $result
}

$exitCode = 0
$result = $null
try {
    if (-not (Test-Path -LiteralPath $WorkPath)) { New-Item -ItemType Directory -Path $WorkPath -Force | Out-Null }
    $principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
    if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Administrator rights are required.' }
    switch ($Mode) {
        'Capture' { $result = Invoke-Capture }
        'Status' { $result = Invoke-Status }
        'ApplyNetwork' { $result = Invoke-ApplyNetwork }
        'UndoNetwork' { $result = Invoke-UndoNetwork }
        'RemoveGhostNics' { $result = Invoke-RemoveGhostNics }
        'RemoveVmwareTools' { $result = Invoke-RemoveVmwareTools }
        'OnlineDisks' { $result = Invoke-OnlineDisks }
        'SaveBitLocker' { $result = Invoke-SaveBitLocker }
        'Activate' { $result = Invoke-Activate }
        'AutoFixup' { $result = Invoke-AutoFixup }
        'RoleCheck' { $result = Invoke-RoleCheck }
        'SqlMemory' { $result = Invoke-SqlMemory }
        'SqlMemoryRestart' { $result = Invoke-SqlMemoryRestart }
    }
    Write-JsonFile $ResultPath ([pscustomobject]@{ ok = $true; mode = $Mode; result = $result })
}
catch {
    $exitCode = 1
    Write-GuestLog ($Mode + ' failed: ' + $_.Exception.Message) 'ERROR'
    try { Write-JsonFile $ResultPath ([pscustomobject]@{ ok = $false; mode = $Mode; error = $_.Exception.Message }) } catch { }
}
if (-not $Embedded) { exit $exitCode }
