#Requires -Version 3.0
param(
    [Parameter(Mandatory = $true)][ValidateSet('Plan', 'Apply')][string]$Mode,
    [Parameter(Mandatory = $true)][ValidateSet('AD', 'Exchange')][string]$Kind,
    [string]$Target = '',
    [Parameter(Mandatory = $true)][string]$ResultPath,
    [switch]$InputFromStdin
)

# Guided fixes for Active Directory and Exchange (AGENTS rule 176,
# 2026-12-05). Each run does one named change:
#
#   recyclebin              turn on the Active Directory Recycle Bin
#   gc / nogc               set or clear the global catalog option (bit 1 of
#                           options) on one domain controller's NTDS Settings
#   disableusers, enableusers, disablecomputers, enablecomputers
#                           set or clear ACCOUNTDISABLE (bit 2 of
#                           userAccountControl) on the listed accounts only
#   mountdb                 Mount-Database through Exchange's own endpoint
#
# Plan only reads and lists every change as target, what, now and after,
# with what is already as wanted (met) and what stops the change (blocks).
# Apply reads everything again, and changes nothing when that list differs
# from the one the operator approved (expect). It never deletes, moves or
# renames an object, never touches the built-in Administrator, krbtgt or a
# domain controller's account, and never turns off the last global catalog.
# AD is changed through LDAP (System.DirectoryServices, signed and sealed),
# no RSAT module; Exchange through http://<server>/PowerShell/ with
# Kerberos. Nothing is installed or run on any server.
#
# The account and the request arrive as one JSON line on standard input
# {"user","password","fix":{"kind","target","items"},"expect":[...]},
# never on a command line. Compatible with Windows PowerShell 3.0 and later.

$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

function Write-Line { param([string]$Text) [Console]::Out.WriteLine($Text); [Console]::Out.Flush() }
function Write-Log { param([string]$Level, [string]$Message) Write-Line ('{0} [{1}] {2}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $Level, $Message) }
function Write-Step { param([string]$Step, [int]$Percent) Write-Line ('@@DX@@' + (ConvertTo-Json -InputObject @{ step = $Step; percent = $Percent } -Compress)) }
function Write-Result { param($Value) [IO.File]::WriteAllText($ResultPath, (ConvertTo-Json -InputObject $Value -Depth 6 -Compress), (New-Object System.Text.UTF8Encoding($false))) }

$inputs = @{ user = ''; password = '' }
$fix = $null
$expect = @()
if ($InputFromStdin) {
    $line = [Console]::In.ReadLine()
    if ($line) {
        $parsed = $line | ConvertFrom-Json
        foreach ($name in @('user', 'password')) { if ($parsed.$name) { $inputs[$name] = [string]$parsed.$name } }
        $fix = $parsed.fix
        if ($parsed.expect) { $expect = @($parsed.expect) }
        $parsed = $null
    }
    $line = $null
}
if ($Target -and $Target -notmatch '^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$') {
    Write-Result @{ ok = $false; error = 'The name is not valid.' }
    exit 3
}
if (-not $fix -or -not $fix.kind) {
    Write-Result @{ ok = $false; error = 'No change was asked for.' }
    exit 3
}
$fixKind = [string]$fix.kind
$fixTarget = [string]$fix.target
$fixItems = @()
if ($fix.items) { foreach ($i in $fix.items) { $fixItems += [string]$i } }
if ($fixItems.Count -gt 200) {
    Write-Result @{ ok = $false; error = 'At most 200 accounts can be changed at a time.' }
    exit 3
}

$script:Changes = New-Object System.Collections.ArrayList
$script:Met = New-Object System.Collections.ArrayList
$script:Blocks = New-Object System.Collections.ArrayList
function Add-Change {
    param([string]$TargetName, [string]$What, [string]$Before, [string]$After, $Do)
    [void]$script:Changes.Add(@{ target = $TargetName; what = $What; before = $Before; after = $After; do = $Do })
}
function Add-Met { param([string]$Text) [void]$script:Met.Add($Text) }
function Add-Block { param([string]$Text) [void]$script:Blocks.Add($Text) }

# ---------------------------------------------------------------- AD ----

$script:Auth = [System.DirectoryServices.AuthenticationTypes]'Secure, Signing, Sealing'
function New-Entry {
    param([string]$Path)
    if ($inputs.user) { return New-Object System.DirectoryServices.DirectoryEntry($Path, $inputs.user, $inputs.password, $script:Auth) }
    # No account typed: this Windows sign-in. Never pass $null for the user
    # and password: PowerShell turns $null into an empty string for a .NET
    # string argument, and an empty user name binds as nobody, so every
    # search then fails with "An operations error occurred" (owner on
    # 3.5.8, signed in as a domain admin).
    $entry = New-Object System.DirectoryServices.DirectoryEntry($Path)
    $entry.AuthenticationType = $script:Auth
    return $entry
}
function Get-One { param($Properties, [string]$Name) $v = $Properties[$Name.ToLower()]; if ($v -and $v.Count) { return $v[0] } return $null }
function Find-Entries {
    param([string]$Server, [string]$Base, [string]$Filter, [string[]]$Properties, [int]$Limit = 0)
    $root = New-Entry ('LDAP://' + $Server + '/' + $Base)
    $searcher = New-Object System.DirectoryServices.DirectorySearcher($root)
    $searcher.Filter = $Filter
    $searcher.PageSize = 500
    $searcher.ClientTimeout = New-TimeSpan -Minutes 2
    if ($Limit -gt 0) { $searcher.SizeLimit = $Limit }
    foreach ($p in $Properties) { [void]$searcher.PropertiesToLoad.Add($p) }
    $results = $searcher.FindAll()
    try { foreach ($r in $results) { , @{ path = $r.Path; props = $r.Properties } } } finally { $results.Dispose(); $root.Dispose() }
}
function Get-LdapEscaped {
    param([string]$Text)
    $out = New-Object System.Text.StringBuilder
    foreach ($ch in $Text.ToCharArray()) {
        switch ($ch) {
            '\' { [void]$out.Append('\5c') }
            '*' { [void]$out.Append('\2a') }
            '(' { [void]$out.Append('\28') }
            ')' { [void]$out.Append('\29') }
            ([char]0) { [void]$out.Append('\00') }
            default { [void]$out.Append($ch) }
        }
    }
    return $out.ToString()
}
function Get-ParentDn { param([string]$Dn) $parts = $Dn -split '(?<!\\),', 2; if ($parts.Count -gt 1) { return $parts[1] } return '' }

function Connect-Domain {
    $server = $Target
    if (-not $server) {
        try { $server = [System.DirectoryServices.ActiveDirectory.Domain]::GetComputerDomain().Name }
        catch { throw 'This computer is not in a domain. Type the domain or a domain controller name.' }
    }
    $rootDse = New-Entry ('LDAP://' + $server + '/RootDSE')
    try { $rootDse.RefreshCache() }
    catch {
        $msg = $_.Exception.Message
        if ($msg -match 'password|credential|logon|unknown user') { throw ('The domain refused the account: ' + $msg) }
        throw ('No domain controller of ' + $server + ' answered over LDAP (TCP 389): ' + $msg)
    }
    $p = $rootDse.Properties
    $d = @{
        server = [string]$p['dnsHostName'][0]
        domainDn = [string]$p['defaultNamingContext'][0]
        configDn = [string]$p['configurationNamingContext'][0]
        forestLevel = [int]$p['forestFunctionality'][0]
    }
    $rootDse.Dispose()
    return $d
}

# The DNS name of the domain controller whose NTDS Settings DN is given.
function Get-DcFromNtds {
    param($D, [string]$NtdsDn)
    $serverDn = Get-ParentDn $NtdsDn
    $e = New-Entry ('LDAP://' + $D.server + '/' + $serverDn)
    try { $e.RefreshCache(@('dNSHostName', 'cn')); $name = [string]$e.Properties['dNSHostName'][0]; if (-not $name) { $name = [string]$e.Properties['cn'][0] }; return $name }
    finally { $e.Dispose() }
}

function Plan-RecycleBin {
    param($D)
    if ($D.forestLevel -lt 4) { Add-Block 'The forest functional level is below Windows Server 2008 R2, which the Recycle Bin needs.'; return }
    $feature = @(Find-Entries $D.server ('CN=Optional Features,CN=Directory Service,CN=Windows NT,CN=Services,' + $D.configDn) '(cn=Recycle Bin Feature)' @('msDS-EnabledFeatureBL') 1)
    if (-not $feature.Count) { Add-Block 'The Recycle Bin feature object was not found in the configuration partition.'; return }
    if ($feature[0].props['msds-enabledfeaturebl'].Count) { Add-Met 'The Recycle Bin is already on.'; return }
    $part = New-Entry ('LDAP://' + $D.server + '/CN=Partitions,' + $D.configDn)
    try { $part.RefreshCache(@('fSMORoleOwner')); $owner = [string]$part.Properties['fSMORoleOwner'][0] } finally { $part.Dispose() }
    if (-not $owner -or $owner -match '\\0ADEL|DEL:') { Add-Block 'The domain naming master is not a working domain controller; move or seize that role first.'; return }
    $dnm = Get-DcFromNtds $D $owner
    $value = 'CN=Partitions,' + $D.configDn + ':766ddcd8-acd0-445e-f3b9-a7f9b6744f2a'
    Add-Change ('Forest (on ' + $dnm + ')') 'Recycle Bin' 'Off' 'On' @{ kind = 'recyclebin'; server = $dnm; value = $value }
}

function Plan-GlobalCatalog {
    param($D, [bool]$On)
    if ($fixTarget -notmatch '^[A-Za-z0-9][A-Za-z0-9\-]{0,62}$') { Add-Block 'The domain controller name is not valid.'; return }
    $servers = @(Find-Entries $D.server ('CN=Sites,' + $D.configDn) ('(&(objectClass=server)(cn=' + (Get-LdapEscaped $fixTarget) + '))') @('dNSHostName', 'distinguishedName'))
    if ($servers.Count -ne 1) { Add-Block ($fixTarget + ' was not found among the domain controllers of the forest.'); return }
    $serverDn = [string](Get-One $servers[0].props 'distinguishedName')
    $dns = [string](Get-One $servers[0].props 'dNSHostName')
    $ntds = @(Find-Entries $D.server $serverDn '(objectClass=nTDSDSA)' @('options', 'distinguishedName', 'objectClass'))
    if ($ntds.Count -ne 1) { Add-Block ($fixTarget + ' has no NTDS Settings: it is not a working domain controller.'); return }
    $classes = @($ntds[0].props['objectclass'] | ForEach-Object { [string]$_ })
    if ($classes -contains 'nTDSDSARO') { Add-Block ($fixTarget + ' is a read-only domain controller.'); return }
    $options = [int](Get-One $ntds[0].props 'options')
    $isGc = ($options -band 1) -ne 0
    if ($On -and $isGc) { Add-Met ($fixTarget + ' is already a global catalog.'); return }
    if (-not $On -and -not $isGc) { Add-Met ($fixTarget + ' is already not a global catalog.'); return }
    if (-not $On) {
        $gcs = 0
        foreach ($n in (Find-Entries $D.server ('CN=Sites,' + $D.configDn) '(objectClass=nTDSDSA)' @('options'))) { if (([int](Get-One $n.props 'options') -band 1) -ne 0) { $gcs++ } }
        if ($gcs -le 1) { Add-Block ($fixTarget + ' is the only global catalog of the forest; it stays one.'); return }
    }
    $writeTo = $dns
    if (-not $writeTo) { $writeTo = $D.server }
    $after = $options -bxor 1
    Add-Change $fixTarget 'Global catalog' $(if ($isGc) { 'Yes' } else { 'No' }) $(if ($On) { 'Yes' } else { 'No' }) @{ kind = 'gc'; server = $writeTo; dn = [string](Get-One $ntds[0].props 'distinguishedName'); value = $after }
}

function Plan-Accounts {
    param($D, [bool]$Computers, [bool]$Disable)
    if (-not $fixItems.Count) { Add-Block 'No accounts were ticked.'; return }
    $domainSidPrefix = ''
    foreach ($item in $fixItems) {
        if (-not $item -or $item.Length -gt 256) { Add-Block 'An account name is not valid.'; continue }
        $sam = $item
        if ($Computers -and -not $sam.EndsWith('$')) { $sam = $sam + '$' }
        $category = $(if ($Computers) { 'computer' } else { 'person' })
        $filter = '(&(objectCategory=' + $category + ')(sAMAccountName=' + (Get-LdapEscaped $sam) + '))'
        $found = @(Find-Entries $D.server $D.domainDn $filter @('userAccountControl', 'objectSid', 'distinguishedName', 'sAMAccountName') 2)
        if ($found.Count -eq 0) { Add-Block ($item + ' was not found in the domain.'); continue }
        if ($found.Count -gt 1) { Add-Block ('More than one account answers to ' + $item + '.'); continue }
        $props = $found[0].props
        $uac = [int](Get-One $props 'userAccountControl')
        $sidBytes = Get-One $props 'objectSid'
        $sid = ''
        try { $sid = (New-Object System.Security.Principal.SecurityIdentifier($sidBytes, 0)).Value } catch { }
        if ($sid -match '-500$') { Add-Block ($item + ' is the built-in Administrator account, which is never changed here.'); continue }
        if ($sid -match '-502$' -or $sam -eq 'krbtgt') { Add-Block ($item + ' is the krbtgt account, which is never changed here.'); continue }
        if (($uac -band 8192) -ne 0 -or ($uac -band 67108864) -ne 0) { Add-Block ($item + ' is a domain controller''s account, which is never disabled here.'); continue }
        $disabled = ($uac -band 2) -ne 0
        if ($Disable -and $disabled) { Add-Met ($item + ' is already disabled.'); continue }
        if (-not $Disable -and -not $disabled) { Add-Met ($item + ' is already enabled.'); continue }
        $new = $(if ($Disable) { $uac -bor 2 } else { $uac -band (-bnot 2) })
        Add-Change $item 'Account' $(if ($disabled) { 'Disabled' } else { 'Enabled' }) $(if ($Disable) { 'Disabled' } else { 'Enabled' }) @{ kind = 'uac'; server = $D.server; dn = [string](Get-One $props 'distinguishedName'); value = $new }
    }
}

function Invoke-AdChange {
    param($Do)
    switch ($Do.kind) {
        'recyclebin' {
            $e = New-Entry ('LDAP://' + $Do.server + '/RootDSE')
            try { $e.Put('enableOptionalFeature', $Do.value); $e.SetInfo() } finally { $e.Dispose() }
        }
        'gc' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try { $e.Put('options', [int]$Do.value); $e.SetInfo() } finally { $e.Dispose() }
        }
        'uac' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try { $e.Put('userAccountControl', [int]$Do.value); $e.SetInfo() } finally { $e.Dispose() }
        }
    }
}

# ---------------------------------------------------------- Exchange ----

$script:Session = $null
function Connect-Exchange {
    if (-not $Target) { throw 'Type the name of an Exchange server.' }
    if ($Target -match '^\d{1,3}(\.\d{1,3}){3}$') { throw 'Exchange signs in with Kerberos, which needs the server''s name: type its DNS name, not its address.' }
    $options = @{ ConfigurationName = 'Microsoft.Exchange'; ConnectionUri = ('http://' + $Target + '/PowerShell/'); Authentication = 'Kerberos'; ErrorAction = 'Stop' }
    if ($inputs.user) {
        $secure = New-Object System.Security.SecureString
        foreach ($ch in $inputs.password.ToCharArray()) { $secure.AppendChar($ch) }
        $secure.MakeReadOnly()
        $options.Credential = New-Object System.Management.Automation.PSCredential($inputs.user, $secure)
    }
    try { $script:Session = New-PSSession @options }
    catch {
        $msg = $_.Exception.Message
        if ($msg -match 'Access is denied|access denied|logon failure|unknown user') { throw ('Exchange refused the account: ' + $msg) }
        throw ('Exchange''s PowerShell endpoint on ' + $Target + ' did not answer (http://' + $Target + '/PowerShell/, TCP 80): ' + $msg)
    }
}
function Invoke-Exchange { param([string]$Command) return @(Invoke-Command -Session $script:Session -ScriptBlock ([ScriptBlock]::Create($Command)) -ErrorAction Stop) }
function Get-Quoted { param([string]$Text) return "'" + $Text.Replace("'", "''") + "'" }

function Plan-MountDatabase {
    if ($fixTarget -notmatch '^[A-Za-z0-9 _.\-()]{1,64}$') { Add-Block 'The database name is not valid.'; return }
    $db = @(Invoke-Exchange ('Get-MailboxDatabase -Identity ' + (Get-Quoted $fixTarget) + ' -Status'))
    if ($db.Count -ne 1) { Add-Block ('Exchange has no single database named ' + $fixTarget + '.'); return }
    if ($db[0].Mounted) { Add-Met ($fixTarget + ' is already mounted.'); return }
    Add-Change $fixTarget 'Database' 'Not mounted' 'Mounted' @{ kind = 'mount'; name = $fixTarget }
}

# -------------------------------------------------------------- main ----

function Get-Plan {
    $script:Changes.Clear(); $script:Met.Clear(); $script:Blocks.Clear()
    if ($Kind -eq 'AD') {
        $d = Connect-Domain
        switch ($fixKind) {
            'recyclebin' { Plan-RecycleBin $d }
            'gc' { Plan-GlobalCatalog $d $true }
            'nogc' { Plan-GlobalCatalog $d $false }
            'disableusers' { Plan-Accounts $d $false $true }
            'enableusers' { Plan-Accounts $d $false $false }
            'disablecomputers' { Plan-Accounts $d $true $true }
            'enablecomputers' { Plan-Accounts $d $true $false }
            default { throw ('This change is not known: ' + $fixKind) }
        }
    }
    else {
        if ($fixKind -ne 'mountdb') { throw ('This change is not known: ' + $fixKind) }
        if (-not $script:Session) { Connect-Exchange }
        Plan-MountDatabase
    }
}
function Get-Plain {
    $list = @()
    foreach ($c in $script:Changes) { $list += @{ target = $c.target; what = $c.what; before = $c.before; after = $c.after } }
    return , $list
}
function Test-SameAsExpected {
    if ($script:Changes.Count -ne $expect.Count) { return $false }
    for ($i = 0; $i -lt $expect.Count; $i++) {
        $a = $script:Changes[$i]; $b = $expect[$i]
        if ($a.target -cne [string]$b.target -or $a.what -cne [string]$b.what -or $a.before -cne [string]$b.before -or $a.after -cne [string]$b.after) { return $false }
    }
    return $true
}

try {
    try {
        Write-Step 'read' 10
        Get-Plan
        if ($Mode -eq 'Plan') {
            $inputs = $null
            Write-Step 'done' 100
            Write-Result @{ ok = $true; changes = (Get-Plain); met = @($script:Met); blocks = @($script:Blocks); applied = $false }
            exit 0
        }
        if ($script:Blocks.Count) { throw ('The change was not made: ' + $script:Blocks[0]) }
        if (-not (Test-SameAsExpected)) { throw 'What the server holds changed since the preview, so nothing was changed. Preview the changes again.' }
        $done = @()
        $n = 0
        foreach ($c in $script:Changes) {
            $n++
            Write-Step 'change' ([int](10 + 85 * $n / [Math]::Max(1, $script:Changes.Count)))
            $row = @{ target = $c.target; what = $c.what; before = $c.before; after = $c.after; ok = $false; error = '' }
            try {
                if ($c.do.kind -eq 'mount') { [void](Invoke-Exchange ('Mount-Database -Identity ' + (Get-Quoted $c.do.name) + ' -Confirm:$false')) }
                else { Invoke-AdChange $c.do }
                $row.ok = $true
                Write-Log 'INFO' ($c.target + ': ' + $c.what + ' ' + $c.before + ' -> ' + $c.after)
            }
            catch {
                $row.error = $_.Exception.Message
                Write-Log 'WARN' ($c.target + ': ' + $row.error)
            }
            $done += $row
        }
        $inputs = $null
        Write-Step 'done' 100
        Write-Result @{ ok = $true; changes = $done; met = @($script:Met); blocks = @(); applied = $true }
        exit 0
    }
    finally { if ($script:Session) { Remove-PSSession -Session $script:Session -ErrorAction SilentlyContinue } }
}
catch {
    $inputs = $null
    Write-Log 'ERROR' $_.Exception.Message
    Write-Result @{ ok = $false; error = $_.Exception.Message }
    exit 3
}
