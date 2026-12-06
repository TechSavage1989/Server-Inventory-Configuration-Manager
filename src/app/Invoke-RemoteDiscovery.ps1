param(
    [Parameter(Mandatory = $true)][string]$Target,
    [Parameter(Mandatory = $true)][ValidateSet('Check', 'Read', 'Directory')][string]$Mode,
    [Parameter(Mandatory = $true)][string]$ResultPath,
    [string]$CollectorPath = '',
    [string]$DestinationFolder = '',
    [string]$PackageName = '',
    [string]$RunId = '',
    [string]$InventoryCategoryList = 'All',
    [string]$ExportCategoryList = '',
    [ValidateRange(1, 365)][int]$EventLogDays = 7,
    [ValidateRange(30, 3600)][int]$AclExportTimeoutSeconds = 120,
    [string]$CancelPath = '',
    [switch]$InputFromStdin
)

# Reads another Windows server the way This server reads this computer
# (2026-12-02, owner request; AGENTS rule 172): the same protected inventory
# collector runs inside that server through PowerShell remoting, and the
# package it makes (HTML, Word, text summary and the restore package) is
# copied back here over the same WinRM connection.
# Check only reads: whether remoting answers, the account is an
# administrator there, Windows PowerShell 3.0 or later in 64-bit, and free
# space on the system drive.
# Read runs the collector's text as a script block inside one session and
# follows its log from a second session, so progress shows live; a stop
# request (-CancelPath on this computer) stops the remote pipeline.
# Only Invoke-Command over WinRM is used: no program or script file is
# copied to the server, no service, scheduled task or WMI process start is
# created, no administrative share is used, and neither credential
# delegation nor an encoded command is used. The server keeps data only in
# ProgramData\Server Inventory and Migration Manager\Remote-Discovery\<run>
# (protected to SYSTEM and Administrators), which is always removed when
# the run ends, so nothing is left behind.
# The account arrives as one JSON line on standard input {"user","password"},
# never on a command line. An empty account uses this Windows account.
# Directory only reads this computer's domain through LDAP (computer objects
# whose operating system names Windows Server, enabled, at most 5000) so
# servers can be picked from it; it connects to no server.
# Lines starting @@RD@@ carry JSON events for the application.
# Compatible with Windows PowerShell 3.0 and later.

$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }


# Kerberos only (AGENTS rule 185, 2026-12-06): a server reached by its IP
# address, or with Negotiate falling back, signs in with NTLM, which endpoint
# protection reports as pass the hash. On a domain-joined computer the server
# is reached by its DNS name with Kerberos only; an address is refused.
function Get-KerberosRemoting([string]$Computer) {
    $joined = $false
    try { $joined = [bool](Get-WmiObject -Class Win32_ComputerSystem -ErrorAction Stop).PartOfDomain } catch { }
    $bare = $Computer.Trim().Trim('[', ']')
    if (-not $joined -or $bare -eq 'localhost' -or $bare -eq $env:COMPUTERNAME) { return @{} }
    $parsed = $null
    if ([System.Net.IPAddress]::TryParse($bare, [ref]$parsed)) {
        throw ('Type the DNS name of ' + $Computer + ' instead of its address: Windows signs in to an address with NTLM, which endpoint protection reports as lateral movement.')
    }
    return @{ Authentication = 'Kerberos' }
}

function Write-Line { param([string]$Text) [Console]::Out.WriteLine($Text); [Console]::Out.Flush() }
function Write-Log { param([string]$Level, [string]$Message) Write-Line ('{0} [{1}] {2}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $Level, $Message) }
function Write-Event { param($Value) Write-Line ('@@RD@@' + (ConvertTo-Json -InputObject $Value -Compress)) }
function Write-Result { param($Value) [IO.File]::WriteAllText($ResultPath, (ConvertTo-Json -InputObject $Value -Depth 6 -Compress), (New-Object System.Text.UTF8Encoding($false))) }
function New-Credential {
    param([string]$User, [string]$Password)
    if (-not $User) { return $null }
    $secure = New-Object System.Security.SecureString
    foreach ($character in $Password.ToCharArray()) { $secure.AppendChar($character) }
    $secure.MakeReadOnly()
    return New-Object System.Management.Automation.PSCredential($User, $secure)
}

if ($Target -notmatch '^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$') { Write-Log 'ERROR' 'The server name is not valid.'; exit 3 }
if ($Mode -eq 'Read') {
    if ($PackageName -notmatch '^[A-Za-z0-9.\-]{1,63}_ServerInventory_\d{8}_\d{6}_[0-9a-f]{8}$') { Write-Log 'ERROR' 'The package name is not valid.'; exit 3 }
    if ($RunId -notmatch '^[0-9a-f]{32}$') { Write-Log 'ERROR' 'The run ID is not valid.'; exit 3 }
    if (-not $DestinationFolder -or -not (Test-Path -LiteralPath $DestinationFolder -PathType Container)) { Write-Log 'ERROR' 'The folder to save the package in was not found.'; exit 3 }
    if ($InventoryCategoryList -notmatch '^[A-Za-z;]{1,2000}$' -or $ExportCategoryList -notmatch '^[A-Za-z;]{0,2000}$') { Write-Log 'ERROR' 'The categories are not valid.'; exit 3 }
}

# Runs on the server: reads what the checks need and, for a read, makes the
# run's folder (protected to SYSTEM and Administrators).
$prepare = {
    param([string]$RunId)
    $ErrorActionPreference = 'Stop'
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $admin = (New-Object Security.Principal.WindowsPrincipal($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
    $os = ''
    $free = [long]-1
    try {
        $info = Get-WmiObject -Class Win32_OperatingSystem
        $os = [string]$info.Caption
        $drive = Get-WmiObject -Class Win32_LogicalDisk -Filter ("DeviceID='" + $env:SystemDrive + "'")
        if ($drive) { $free = [long]$drive.FreeSpace }
    }
    catch { }
    $run = ''
    if ($RunId -and $admin) {
        $base = Join-Path $env:ProgramData 'Server Inventory and Migration Manager\Remote-Discovery'
        if (-not (Test-Path -LiteralPath $base)) {
            $security = New-Object System.Security.AccessControl.DirectorySecurity
            $security.SetAccessRuleProtection($true, $false)
            foreach ($sid in @('S-1-5-18', 'S-1-5-32-544')) {
                $owner = New-Object System.Security.Principal.SecurityIdentifier($sid)
                $security.AddAccessRule((New-Object System.Security.AccessControl.FileSystemAccessRule($owner, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow')))
            }
            $parent = Split-Path -Path $base -Parent
            if (-not (Test-Path -LiteralPath $parent)) { New-Item -ItemType Directory -Path $parent -Force | Out-Null }
            [void][System.IO.Directory]::CreateDirectory($base, $security)
        }
        $run = Join-Path $base $RunId
        if (Test-Path -LiteralPath $run) { throw 'The run folder already exists on the server.' }
        New-Item -ItemType Directory -Path $run -Force | Out-Null
    }
    return @{
        computer = [string]$env:COMPUTERNAME
        domain = [string]$env:USERDNSDOMAIN
        admin = [bool]$admin
        is64 = [bool]([Environment]::Is64BitProcess -or -not [Environment]::Is64BitOperatingSystem)
        psVersion = [string]$PSVersionTable.PSVersion
        os = $os
        freeBytes = $free
        run = $run
    }
}

# Runs on the server: the protected collector, as script block text, writing
# its package and ZIP inside the run's folder. Its console lines are left out
# here (the log file is followed instead).
$read = {
    param([string]$Text, [string]$Run, [string]$Package, [string]$RunId, [string]$Inventory, [string]$Exports, [int]$Days, [int]$AclSeconds)
    $ErrorActionPreference = 'Stop'
    function Write-Host { }
    try {
        $collector = [scriptblock]::Create($Text)
        $Text = $null
        $null = & $collector -OutputRoot $Run -PackageName $Package -RunId $RunId -CreateZip $true -InventoryCategoryList $Inventory -ExportCategoryList $Exports -EventLogDays $Days -AclExportTimeoutSeconds $AclSeconds
        $packagePath = Join-Path $Run $Package
        $zip = $packagePath + '.zip'
        $marker = Join-Path $packagePath '00-Summary\COLLECTION-COMPLETED.json'
        if (-not (Test-Path -LiteralPath $marker)) { throw 'The collector finished without its completion marker.' }
        if (-not (Test-Path -LiteralPath $zip)) { throw 'The collector finished without its ZIP archive.' }
        $hashText = ''
        if (Test-Path -LiteralPath ($zip + '.sha256.txt')) { $hashText = [IO.File]::ReadAllText($zip + '.sha256.txt') }
        return @{ done = $true; marker = [IO.File]::ReadAllText($marker); zip = $zip; size = [long](Get-Item -LiteralPath $zip).Length; hash = $hashText }
    }
    catch { return @{ done = $true; error = $_.Exception.Message } }
}

# Runs on the server: returns the collector's new complete log lines.
$poll = {
    param([string]$Log, [long]$Offset)
    $text = ''
    $next = $Offset
    if (Test-Path -LiteralPath $Log) {
        $stream = New-Object System.IO.FileStream($Log, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::ReadWrite)
        try {
            if ($stream.Length -gt $Offset) {
                [void]$stream.Seek($Offset, [System.IO.SeekOrigin]::Begin)
                $count = [int][Math]::Min([long]4194304, $stream.Length - $Offset)
                $buffer = New-Object byte[] $count
                $got = $stream.Read($buffer, 0, $count)
                $end = -1
                for ($i = $got - 1; $i -ge 0; $i--) { if ($buffer[$i] -eq 10) { $end = $i; break } }
                if ($end -ge 0) {
                    $text = (New-Object System.Text.UTF8Encoding($false)).GetString($buffer, 0, $end + 1)
                    $next = $Offset + $end + 1
                }
            }
        }
        finally { $stream.Dispose() }
    }
    return @{ offset = $next; text = $text }
}

# Runs on the server: one piece of the ZIP archive, read only.
$chunk = {
    param([string]$Path, [long]$Offset, [int]$Count)
    $stream = New-Object System.IO.FileStream($Path, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::Read)
    try {
        [void]$stream.Seek($Offset, [System.IO.SeekOrigin]::Begin)
        $buffer = New-Object byte[] $Count
        $got = 0
        while ($got -lt $Count) {
            $n = $stream.Read($buffer, $got, $Count - $got)
            if ($n -le 0) { break }
            $got += $n
        }
        if ($got -lt $Count) { $part = New-Object byte[] $got; [Array]::Copy($buffer, $part, $got); $buffer = $part }
        return ,$buffer
    }
    finally { $stream.Dispose() }
}

$cleanup = {
    param([string]$Run)
    if ($Run -and $Run -match 'Remote-Discovery\\[0-9a-f]{32}$') { Remove-Item -LiteralPath $Run -Recurse -Force -ErrorAction SilentlyContinue }
}

if ($Mode -eq 'Directory') {
    try {
        $inputs = @{ user = ''; password = '' }
        if ($InputFromStdin) {
            $line = [Console]::In.ReadLine()
            if ($line) {
                $parsed = $line | ConvertFrom-Json
                foreach ($name in @('user', 'password')) { if ($parsed.$name) { $inputs[$name] = [string]$parsed.$name } }
                $parsed = $null
            }
            $line = $null
        }
        $domain = [System.DirectoryServices.ActiveDirectory.Domain]::GetComputerDomain()
        $root = New-Object System.DirectoryServices.DirectoryEntry('LDAP://' + $domain.Name)
        if ($inputs.user) { $root = New-Object System.DirectoryServices.DirectoryEntry(('LDAP://' + $domain.Name), $inputs.user, $inputs.password) }
        $inputs = $null
        $searcher = New-Object System.DirectoryServices.DirectorySearcher($root)
        $searcher.Filter = '(&(objectCategory=computer)(operatingSystem=*Server*)(!(userAccountControl:1.2.840.113556.1.4.803:=2)))'
        $searcher.PageSize = 500
        $searcher.SizeLimit = 5000
        foreach ($property in @('name', 'dNSHostName', 'operatingSystem', 'lastLogonTimestamp')) { [void]$searcher.PropertiesToLoad.Add($property) }
        $computers = @()
        foreach ($item in $searcher.FindAll()) {
            $last = ''
            if ($item.Properties['lastlogontimestamp'].Count) { $last = [DateTime]::FromFileTimeUtc([long]$item.Properties['lastlogontimestamp'][0]).ToString('o') }
            $computers += @{ name = [string]($item.Properties['name'] | Select-Object -First 1); dns = [string]($item.Properties['dnshostname'] | Select-Object -First 1); os = [string]($item.Properties['operatingsystem'] | Select-Object -First 1); lastLogon = $last }
        }
        Write-Result @{ domain = $domain.Name; computers = $computers }
        exit 0
    }
    catch {
        Write-Result @{ error = $_.Exception.Message }
        exit 3
    }
}

$sessions = @()
$watch = $null
$info = $null
$partial = ''
try {
    $inputs = @{ user = ''; password = '' }
    if ($InputFromStdin) {
        $line = [Console]::In.ReadLine()
        if ($line) {
            $parsed = $line | ConvertFrom-Json
            foreach ($name in @('user', 'password')) { if ($parsed.$name) { $inputs[$name] = [string]$parsed.$name } }
            $parsed = $null
        }
        $line = $null
    }
    $credential = New-Credential $inputs.user $inputs.password
    $label = 'this Windows account'
    if ($credential) { $label = $inputs.user }
    $inputs = $null

    Write-Log 'INFO' ('Connecting to ' + $Target + ' through PowerShell remoting as ' + $label + '.')
    Write-Event @{ event = 'step'; step = 'connect' }
    $sessionArguments = @{ ComputerName = $Target; ErrorAction = 'Stop' }
    $kerberos = Get-KerberosRemoting $Target
    foreach ($key in $kerberos.Keys) { $sessionArguments[$key] = $kerberos[$key] }
    if ($credential) { $sessionArguments['Credential'] = $credential }
    $watch = New-PSSession @sessionArguments
    $sessions += $watch
    $runFolder = ''
    if ($Mode -eq 'Read') { $runFolder = $RunId }
    $info = Invoke-Command -Session $watch -ScriptBlock $prepare -ArgumentList @($runFolder) -ErrorAction Stop
    $facts = @{ connected = $true; computer = [string]$info.computer; domain = [string]$info.domain; admin = [bool]$info.admin; is64 = [bool]$info.is64; psVersion = [string]$info.psVersion; os = [string]$info.os; freeBytes = [long]$info.freeBytes; account = $label }
    Write-Event (@{ event = 'facts' } + $facts)
    if ($Mode -eq 'Check') {
        Write-Log 'INFO' ('Connected to ' + [string]$info.computer + ' (' + [string]$info.os + ', Windows PowerShell ' + [string]$info.psVersion + ').')
        Write-Result $facts
        foreach ($session in $sessions) { Remove-PSSession -Session $session -ErrorAction SilentlyContinue }
        exit 0
    }
    if (-not $info.admin) { throw ($label + ' is not an administrator on ' + $Target + '. Reading a server needs an administrator account there.') }
    if (-not $info.is64) { throw ('PowerShell remoting on ' + $Target + ' runs 32-bit Windows PowerShell; the inventory needs the 64-bit one.') }
    if (([version]$info.psVersion).Major -lt 3) { throw ($Target + ' has Windows PowerShell ' + [string]$info.psVersion + '; the inventory needs 3.0 or later.') }
    Write-Log 'INFO' ('Connected to ' + [string]$info.computer + '. Starting inventory collection...')
    Write-Event @{ event = 'step'; step = 'collect' }

    $collectorText = [IO.File]::ReadAllText($CollectorPath)
    $main = New-PSSession @sessionArguments
    $sessions += $main
    $job = Invoke-Command -Session $main -ScriptBlock $read -ArgumentList @($collectorText, [string]$info.run, $PackageName, $RunId, $InventoryCategoryList, $ExportCategoryList, $EventLogDays, $AclExportTimeoutSeconds) -AsJob
    $collectorText = $null
    $logPath = Join-Path ([string]$info.run) ($PackageName + '\Logs\Collection.log')
    $script:offsetValue = [long]0
    $emit = {
        param($Chunk)
        if (-not $Chunk) { return }
        foreach ($text in ([string]$Chunk.text -split "`r?`n")) { if ($text) { Write-Line $text } }
        $script:offsetValue = [long]$Chunk.offset
    }
    $stopped = $false
    while ($job.State -eq 'Running' -or $job.State -eq 'NotStarted') {
        Start-Sleep -Seconds 2
        if ($CancelPath -and (Test-Path -LiteralPath $CancelPath)) {
            Stop-Job -Job $job -ErrorAction SilentlyContinue
            $stopped = $true
            break
        }
        try { & $emit (Invoke-Command -Session $watch -ScriptBlock $poll -ArgumentList @($logPath, $script:offsetValue) -ErrorAction Stop) }
        catch { Write-Log 'WARN' ('Could not read the progress from ' + $Target + ': ' + $_.Exception.Message) }
    }
    try { & $emit (Invoke-Command -Session $watch -ScriptBlock $poll -ArgumentList @($logPath, $script:offsetValue) -ErrorAction Stop) } catch { }
    if ($stopped) {
        Remove-Job -Job $job -Force -ErrorAction SilentlyContinue
        throw 'Stopped before the read finished.'
    }
    $reply = @(Receive-Job -Job $job -ErrorAction SilentlyContinue | Where-Object { $_ -and $_.done }) | Select-Object -Last 1
    $jobError = ''
    if ($job.ChildJobs.Count -and $job.ChildJobs[0].JobStateInfo.Reason) { $jobError = $job.ChildJobs[0].JobStateInfo.Reason.Message }
    Remove-Job -Job $job -Force -ErrorAction SilentlyContinue
    if (-not $reply) {
        if (-not $jobError) { $jobError = 'the connection ended before the collector finished' }
        throw ('The inventory on ' + $Target + ' did not finish: ' + $jobError + '.')
    }
    if ([string]$reply.error) { throw ('The inventory on ' + $Target + ' failed: ' + [string]$reply.error) }

    Write-Log 'INFO' ('Collector returned. Copying the package from ' + $Target + '...')
    Write-Event @{ event = 'step'; step = 'copy' }
    $zipLocal = Join-Path $DestinationFolder ($PackageName + '.zip')
    if (Test-Path -LiteralPath $zipLocal) { throw ('The ZIP file already exists here: ' + $zipLocal) }
    $partial = $zipLocal + '.partial'
    $total = [long]$reply.size
    $done = [long]0
    $size = 4194304
    $out = New-Object System.IO.FileStream($partial, [System.IO.FileMode]::CreateNew, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
    try {
        while ($done -lt $total) {
            if ($CancelPath -and (Test-Path -LiteralPath $CancelPath)) { throw 'Stopped before the copy finished.' }
            $count = [int][Math]::Min([long]$size, $total - $done)
            $bytes = [byte[]](Invoke-Command -Session $watch -ScriptBlock $chunk -ArgumentList @([string]$reply.zip, $done, $count) -ErrorAction Stop)
            if (-not $bytes -or $bytes.Length -ne $count) { throw ('The copy from ' + $Target + ' ended early.') }
            $out.Write($bytes, 0, $bytes.Length)
            $done += $bytes.Length
            Write-Event @{ event = 'copy'; done = $done; total = $total }
        }
    }
    finally { $out.Dispose() }
    Move-Item -LiteralPath $partial -Destination $zipLocal
    $partial = ''
    Write-Log 'INFO' ('Copied ' + $total + ' bytes from ' + $Target + '.')
    Write-Result @{ zip = $zipLocal; marker = [string]$reply.marker; hash = [string]$reply.hash; size = $total; computer = [string]$info.computer }
    try { Invoke-Command -Session $watch -ScriptBlock $cleanup -ArgumentList @([string]$info.run) -ErrorAction Stop } catch { }
    foreach ($session in $sessions) { Remove-PSSession -Session $session -ErrorAction SilentlyContinue }
    exit 0
}
catch {
    $text = $_.Exception.Message
    $kind = 'failed'
    if ($text -match 'Access is denied|user name or password|logon failure|credential is invalid|not an administrator') {
        $kind = 'access'
        $text += ' Use an account that is an administrator on ' + $Target + '. A local account other than the built-in Administrator is filtered by Windows when used remotely; use a domain account, or the built-in Administrator.'
    }
    elseif ($text -match 'TrustedHosts|Kerberos|WinRM cannot|WinRM client cannot|cannot find the computer|cannot complete the operation|could not resolve|cannot connect|connecting to remote server') {
        $kind = 'winrm'
        $text += ' PowerShell remoting must be allowed on ' + $Target + ' (it is on by default on Windows Server 2012 and later; otherwise run Enable-PSRemoting there). Use its DNS name in the domain; by IP address or outside the domain, this computer''s WinRM TrustedHosts list must include it.'
    }
    elseif ($text -match '^Stopped') { $kind = 'stopped' }
    Write-Log 'ERROR' $text
    if ($partial) { Remove-Item -LiteralPath $partial -Force -ErrorAction SilentlyContinue }
    try { Write-Result @{ connected = [bool]$info; error = $text; kind = $kind } } catch { }
    if ($watch -and $info -and $info.run) { try { Invoke-Command -Session $watch -ScriptBlock $cleanup -ArgumentList @([string]$info.run) -ErrorAction Stop } catch { } }
    foreach ($session in $sessions) { Remove-PSSession -Session $session -ErrorAction SilentlyContinue }
    if ($kind -eq 'stopped') { exit 4 }
    exit 3
}
