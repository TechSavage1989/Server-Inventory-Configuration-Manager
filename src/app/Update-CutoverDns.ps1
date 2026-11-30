param(
    [Parameter(Mandatory = $true)][ValidateSet('Read', 'Apply')][string]$Mode,
    [Parameter(Mandatory = $true)][string]$ResultPath
)

# Moves DNS records at a migration plan's cutover (cutover_actions.go,
# AGENTS.md rule 109). It reaches one Windows DNS server through
# Invoke-Command -ComputerName (WinRM) with the Windows account running this
# application, and only uses the DnsServer module there:
#   Read   reads the A records of each name and the PTR records of each old
#          and new address. It changes nothing.
#   Apply  makes the changes listed, in order, each only while the server
#          still holds what the change expects (an add only when the record
#          is missing, a remove only of that exact record). It never removes
#          a zone, a name or a record that is not in the list, and stops at
#          the first change that fails.
# Nothing is installed, copied, started as a service or task, or run
# through WMI; no account is passed on (no delegation), and no encoded command.
# The request (server, names, addresses and changes) arrives as one JSON
# line on standard input. The result is written to -ResultPath as JSON.
# Windows PowerShell 3.0 or later.

$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

function Write-Line { param([string]$Text) [Console]::Out.WriteLine($Text); [Console]::Out.Flush() }
function Write-Log { param([string]$Message) Write-Line ('{0} [INFO] {1}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $Message) }
function Write-Result {
    param($Value)
    $json = ConvertTo-Json -InputObject $Value -Depth 8 -Compress
    [IO.File]::WriteAllText($ResultPath, $json, (New-Object System.Text.UTF8Encoding($false)))
}

# Runs on the DNS server. Returns JSON text.
$onServer = {
    param([string]$Mode, [string]$RequestJson)
    $ErrorActionPreference = 'Stop'
    Import-Module DnsServer -ErrorAction Stop
    $request = $RequestJson | ConvertFrom-Json
    $zones = @(Get-DnsServerZone -ErrorAction Stop)
    function Get-ReverseName {
        param([string]$Address)
        $octets = $Address.Split('.')
        foreach ($keep in 3, 2, 1) {
            $zoneName = ((@($octets[0..($keep - 1)]))[($keep - 1)..0] -join '.') + '.in-addr.arpa'
            $zone = @($zones | Where-Object { $_.IsReverseLookupZone -and $_.ZoneName -eq $zoneName }) | Select-Object -First 1
            if ($zone) {
                $rest = @($octets[$keep..3])
                [array]::Reverse($rest)
                return @{ zone = $zoneName; name = ($rest -join '.') }
            }
        }
        return $null
    }
    function Get-A { param([string]$Zone, [string]$Name)
        @(Get-DnsServerResourceRecord -ZoneName $Zone -Name $Name -RRType A -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.RecordData.IPv4Address.IPAddressToString })
    }
    function Get-Ptr { param([string]$Zone, [string]$Name)
        @(Get-DnsServerResourceRecord -ZoneName $Zone -Name $Name -RRType Ptr -ErrorAction SilentlyContinue | ForEach-Object { ([string]$_.RecordData.PtrDomainName).TrimEnd('.') })
    }
    function Test-Same { param([string]$A, [string]$B) return ($A.TrimEnd('.') -ieq $B.TrimEnd('.')) }
    if ($Mode -eq 'Read') {
        $out = @()
        foreach ($item in @($request.items)) {
            $entry = @{ key = [string]$item.key; zoneFound = $false; a = @(); oldReverse = ''; oldPtrName = ''; oldPtr = @(); newReverse = ''; newPtrName = ''; newPtr = @() }
            try {
                $entry.zoneFound = [bool](@($zones | Where-Object { -not $_.IsReverseLookupZone -and $_.ZoneName -eq [string]$item.zone }).Count)
                if ($entry.zoneFound) { $entry.a = @(Get-A ([string]$item.zone) ([string]$item.name)) }
                $old = Get-ReverseName ([string]$item.old)
                if ($old) { $entry.oldReverse = $old.zone; $entry.oldPtrName = $old.name; $entry.oldPtr = @(Get-Ptr $old.zone $old.name) }
                $new = Get-ReverseName ([string]$item.new)
                if ($new) { $entry.newReverse = $new.zone; $entry.newPtrName = $new.name; $entry.newPtr = @(Get-Ptr $new.zone $new.name) }
            } catch { $entry.error = $_.Exception.Message }
            $out += $entry
        }
        return (ConvertTo-Json -InputObject @{ items = $out } -Depth 6 -Compress)
    }
    $results = @()
    $stopped = $false
    foreach ($change in @($request.changes)) {
        $r = @{ op = [string]$change.op; type = [string]$change.type; zone = [string]$change.zone; name = [string]$change.name; data = [string]$change.data; state = ''; message = '' }
        if ($stopped) { $r.state = 'skipped'; $r.message = 'Not made because an earlier change failed.'; $results += $r; continue }
        try {
            if ($r.type -eq 'A') { $now = @(Get-A $r.zone $r.name) } else { $now = @(Get-Ptr $r.zone $r.name) }
            $has = @($now | Where-Object { Test-Same $_ $r.data }).Count -gt 0
            if ($r.op -eq 'add' -and $has) { $r.state = 'met'; $r.message = 'Already there.' }
            elseif ($r.op -eq 'remove' -and -not $has) { $r.state = 'met'; $r.message = 'Already gone.' }
            elseif ($r.op -eq 'add' -and $r.type -eq 'A') { Add-DnsServerResourceRecordA -ZoneName $r.zone -Name $r.name -IPv4Address $r.data -ErrorAction Stop; $r.state = 'done' }
            elseif ($r.op -eq 'add') { Add-DnsServerResourceRecordPtr -ZoneName $r.zone -Name $r.name -PtrDomainName ($r.data.TrimEnd('.') + '.') -ErrorAction Stop; $r.state = 'done' }
            elseif ($r.type -eq 'A') { Remove-DnsServerResourceRecord -ZoneName $r.zone -Name $r.name -RRType A -RecordData $r.data -Force -ErrorAction Stop; $r.state = 'done' }
            else { Remove-DnsServerResourceRecord -ZoneName $r.zone -Name $r.name -RRType Ptr -RecordData ($r.data.TrimEnd('.') + '.') -Force -ErrorAction Stop; $r.state = 'done' }
        } catch { $r.state = 'failed'; $r.message = $_.Exception.Message; $stopped = $true }
        $results += $r
    }
    return (ConvertTo-Json -InputObject @{ changes = $results } -Depth 6 -Compress)
}

try {
    $line = [Console]::In.ReadLine()
    if (-not $line) { throw 'No request arrived on standard input.' }
    $request = $line | ConvertFrom-Json
    $server = [string]$request.server
    if (-not $server) { throw 'No DNS server was named.' }
    Write-Log ($Mode + ' DNS records on ' + $server + '.')
    $text = Invoke-Command -ComputerName $server -ScriptBlock $onServer -ArgumentList $Mode, $line -ErrorAction Stop
    $value = ([string]$text) | ConvertFrom-Json
    Write-Result @{ ok = $true; result = $value }
}
catch {
    $message = $_.Exception.Message
    Write-Log ('DNS ' + $Mode + ' stopped: ' + $message)
    Write-Result @{ ok = $false; error = $message }
}
