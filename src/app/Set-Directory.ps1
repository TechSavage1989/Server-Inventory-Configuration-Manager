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
#   mountdb, dismountdb     Mount-Database or Dismount-Database through
#                           Exchange's own endpoint
#
# Tree actions (rule 180), each on one object named by its DN in the domain:
#   gplinkon, gplinkoff, gplinkenforce, gplinkunenforce, gplinkremove
#                           change one Group Policy link of a domain or OU
#                           (gPLink; the policy itself is never touched)
#   gplinkset               put a gPLink back as it was (undo only, and only
#                           while it still holds what the change left)
#   blockinherit, unblockinherit
#                           set or clear gPOptions on a domain or OU
#   acctenable, acctdisable, acctunlock
#                           one user or computer account
#   move                    move one user, computer or group to an OU or
#                           container (MoveTo; the object is kept whole)
#   newou                   make one empty OU, protected from deletion
# Each change that can be undone carries the request that puts it back
# (undoReq), which Go keeps in the change record.
#
# Plan only reads and lists every change as target, what, now and after,
# with what is already as wanted (met) and what stops the change (blocks).
# Apply reads everything again, and changes nothing when that list differs
# from the one the operator approved (expect). It never deletes, moves or
# renames anything but the one object a tree action names, never touches the built-in Administrator, krbtgt or a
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
    param([string]$TargetName, [string]$What, [string]$Before, [string]$After, $Do, $Undo = $null)
    [void]$script:Changes.Add(@{ target = $TargetName; what = $What; before = $Before; after = $After; do = $Do; undo = $Undo })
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

# ------------------------------------------------------ tree actions ----

# An object of the domain named by its DN, read through a search so large
# integers (lockoutTime) and multi-valued attributes come back plainly.
function Test-InDomain {
    param($D, [string]$Dn)
    if (-not $Dn -or $Dn.Length -gt 2048 -or $Dn -match "[`r`n`0]") { return $false }
    $l = $Dn.ToLower(); $x = $D.domainDn.ToLower()
    return ($l -eq $x -or $l.EndsWith(',' + $x))
}
function Get-Object {
    param($D, [string]$Dn, [string[]]$Properties)
    if (-not (Test-InDomain $D $Dn)) { return $null }
    $found = @(Find-Entries $D.server $D.domainDn ('(distinguishedName=' + (Get-LdapEscaped $Dn) + ')') ($Properties + @('distinguishedName', 'objectClass')) 2)
    if ($found.Count -ne 1) { return $null }
    return $found[0].props
}
function Get-Classes { param($Props) return @($Props['objectclass'] | ForEach-Object { [string]$_ }) }
function Get-ShortName { param([string]$Dn) $first = ($Dn -split '(?<!\\),', 2)[0]; return (($first -split '=', 2)[-1]) -replace '\\', '' }
function Test-Container {
    param($Props)
    $c = Get-Classes $Props
    return ($c -contains 'organizationalUnit' -or $c -contains 'container' -or $c -contains 'domainDNS' -or $c -contains 'builtinDomain')
}

# gPLink entries in stored order (the last one is link order 1).
function Get-LinkEntries {
    param([string]$Value)
    $out = @()
    foreach ($m in [regex]::Matches($Value, '\[LDAP://([^\[\]]+);(\d+)\]')) { $out += , @{ raw = $m.Value; dn = $m.Groups[1].Value; option = [int]$m.Groups[2].Value } }
    return , $out
}
function Get-LinkText {
    param([int]$Option)
    if ($Option -lt 0) { return 'Not linked' }
    $t = $(if ($Option -band 1) { 'Linked, off' } else { 'Linked, on' })
    if ($Option -band 2) { $t += ', enforced' }
    return $t
}
function Get-GpoName {
    param($D, [string]$Guid)
    try {
        $g = @(Find-Entries $D.server ('CN=Policies,CN=System,' + $D.domainDn) ('(cn=' + (Get-LdapEscaped $Guid) + ')') @('displayName') 1)
        if ($g.Count) { $n = [string](Get-One $g[0].props 'displayName'); if ($n) { return $n } }
    } catch { }
    return $Guid
}

function Plan-GpLink {
    param($D, [string]$Op)
    $guid = $(if ($fixItems.Count -eq 1) { $fixItems[0] } else { '' })
    if ($guid -notmatch '^\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}$') { Add-Block 'Pick one Group Policy link.'; return }
    $props = Get-Object $D $fixTarget @('gPLink')
    if (-not $props) { Add-Block 'That OU or domain was not found in the domain.'; return }
    if (-not (Test-Container $props)) { Add-Block 'Group Policy links belong to a domain or an OU.'; return }
    $old = [string](Get-One $props 'gPLink')
    $entries = Get-LinkEntries $old
    $hit = -1
    for ($i = 0; $i -lt $entries.Count; $i++) { if ($entries[$i].dn.ToUpper().Contains($guid.ToUpper())) { $hit = $i } }
    $name = Get-GpoName $D $guid
    $where = Get-ShortName $fixTarget
    if ($hit -lt 0) {
        if ($Op -eq 'gplinkremove') { Add-Met ($name + ' is not linked to ' + $where + '.') } else { Add-Block ($name + ' is not linked to ' + $where + ' any more. Read the source again.') }
        return
    }
    $opt = $entries[$hit].option
    $newOpt = $opt
    switch ($Op) {
        'gplinkon' { $newOpt = $opt -band (-bnot 1) }
        'gplinkoff' { $newOpt = $opt -bor 1 }
        'gplinkenforce' { $newOpt = $opt -bor 2 }
        'gplinkunenforce' { $newOpt = $opt -band (-bnot 2) }
        'gplinkremove' { $newOpt = -1 }
    }
    if ($newOpt -eq $opt) { Add-Met ($name + ' on ' + $where + ' is already ' + (Get-LinkText $opt).ToLower() + '.'); return }
    $sb = New-Object System.Text.StringBuilder
    for ($i = 0; $i -lt $entries.Count; $i++) {
        if ($i -ne $hit) { [void]$sb.Append($entries[$i].raw) }
        elseif ($newOpt -ge 0) { [void]$sb.Append('[LDAP://' + $entries[$i].dn + ';' + $newOpt + ']') }
    }
    $new = $sb.ToString()
    Add-Change ($name + ' on ' + $where) 'Group Policy link' (Get-LinkText $opt) (Get-LinkText $newOpt) @{ kind = 'gplink'; server = $D.server; dn = $fixTarget; value = $new; expected = $old } @{ kind = 'gplinkset'; target = $fixTarget; items = @($new, $old) }
}

function Plan-GpLinkSet {
    param($D)
    if ($fixItems.Count -ne 2) { Add-Block 'That change record could not be read.'; return }
    foreach ($v in $fixItems) { if ($v -notmatch '^(\[LDAP://[^\[\]]+;\d+\])*$') { Add-Block 'That change record could not be read.'; return } }
    $props = Get-Object $D $fixTarget @('gPLink')
    if (-not $props) { Add-Block 'That OU or domain was not found in the domain.'; return }
    $now = [string](Get-One $props 'gPLink')
    $where = Get-ShortName $fixTarget
    if ($now -ceq $fixItems[1]) { Add-Met ('The Group Policy links of ' + $where + ' are already as they were.'); return }
    if ($now -cne $fixItems[0]) { Add-Block ('The Group Policy links of ' + $where + ' changed since; nothing is put back. Change them from the tree instead.'); return }
    Add-Change $where 'Group Policy links' ((Get-LinkEntries $now).Count.ToString() + ' links') ((Get-LinkEntries $fixItems[1]).Count.ToString() + ' links, as before') @{ kind = 'gplink'; server = $D.server; dn = $fixTarget; value = $fixItems[1]; expected = $now }
}

function Plan-Inherit {
    param($D, [bool]$Block)
    $props = Get-Object $D $fixTarget @('gPOptions')
    if (-not $props) { Add-Block 'That OU or domain was not found in the domain.'; return }
    if (-not (Test-Container $props)) { Add-Block 'Inheritance is blocked on a domain or an OU.'; return }
    $opt = 0; try { $opt = [int](Get-One $props 'gPOptions') } catch { }
    $blocked = ($opt -band 1) -ne 0
    $where = Get-ShortName $fixTarget
    if ($Block -eq $blocked) { Add-Met ($where + ' already ' + $(if ($blocked) { 'blocks' } else { 'allows' }) + ' inheritance.'); return }
    $new = $(if ($Block) { $opt -bor 1 } else { $opt -band (-bnot 1) })
    Add-Change $where 'Inheritance' $(if ($blocked) { 'Blocked' } else { 'Allowed' }) $(if ($Block) { 'Blocked' } else { 'Allowed' }) @{ kind = 'gpoptions'; server = $D.server; dn = $fixTarget; value = $new } @{ kind = $(if ($Block) { 'unblockinherit' } else { 'blockinherit' }); target = $fixTarget }
}

# The checks every account change makes: user or computer, not a built-in
# Administrator, krbtgt or domain controller account.
function Get-AccountProps {
    param($D, [string]$What)
    $props = Get-Object $D $fixTarget @('userAccountControl', 'objectSid', 'sAMAccountName', 'lockoutTime')
    if (-not $props) { Add-Block 'That account was not found in the domain.'; return $null }
    $c = Get-Classes $props
    if (-not ($c -contains 'user' -or $c -contains 'computer')) { Add-Block ('Only user and computer accounts can be ' + $What + ' here.'); return $null }
    $uac = [int](Get-One $props 'userAccountControl')
    $sid = ''
    try { $sid = (New-Object System.Security.Principal.SecurityIdentifier((Get-One $props 'objectSid'), 0)).Value } catch { }
    $sam = [string](Get-One $props 'sAMAccountName')
    if ($sid -match '-500$') { Add-Block ($sam + ' is the built-in Administrator account, which is never changed here.'); return $null }
    if ($sid -match '-502$' -or $sam -eq 'krbtgt') { Add-Block ($sam + ' is the krbtgt account, which is never changed here.'); return $null }
    if (($uac -band 8192) -ne 0 -or ($uac -band 67108864) -ne 0) { Add-Block ($sam + ' is a domain controller''s account, which is never changed here.'); return $null }
    return $props
}

function Plan-Account {
    param($D, [string]$Op)
    $props = Get-AccountProps $D $(if ($Op -eq 'acctunlock') { 'unlocked' } else { 'enabled or disabled' })
    if (-not $props) { return }
    $sam = [string](Get-One $props 'sAMAccountName')
    $uac = [int](Get-One $props 'userAccountControl')
    if ($Op -eq 'acctunlock') {
        $lock = [long]0; try { $lock = [long](Get-One $props 'lockoutTime') } catch { }
        if ($lock -le 0) { Add-Met ($sam + ' is not locked out.'); return }
        Add-Change $sam 'Lockout' 'Locked out' 'Not locked out' @{ kind = 'lockout'; server = $D.server; dn = $fixTarget }
        return
    }
    $disable = ($Op -eq 'acctdisable')
    $disabled = ($uac -band 2) -ne 0
    if ($disable -eq $disabled) { Add-Met ($sam + ' is already ' + $(if ($disabled) { 'disabled' } else { 'enabled' }) + '.'); return }
    $new = $(if ($disable) { $uac -bor 2 } else { $uac -band (-bnot 2) })
    Add-Change $sam 'Account' $(if ($disabled) { 'Disabled' } else { 'Enabled' }) $(if ($disable) { 'Disabled' } else { 'Enabled' }) @{ kind = 'uac'; server = $D.server; dn = $fixTarget; value = $new } @{ kind = $(if ($disable) { 'acctenable' } else { 'acctdisable' }); target = $fixTarget }
}

function Plan-Move {
    param($D)
    $dest = $(if ($fixItems.Count -eq 1) { $fixItems[0] } else { '' })
    $props = Get-Object $D $fixTarget @('userAccountControl', 'objectSid', 'sAMAccountName')
    if (-not $props) { Add-Block 'That object was not found in the domain.'; return }
    $c = Get-Classes $props
    if (-not ($c -contains 'user' -or $c -contains 'computer' -or $c -contains 'group')) { Add-Block 'Only users, computers and groups are moved here.'; return }
    if ($c -contains 'user' -or $c -contains 'computer') {
        $uac = 0; try { $uac = [int](Get-One $props 'userAccountControl') } catch { }
        $sid = ''; try { $sid = (New-Object System.Security.Principal.SecurityIdentifier((Get-One $props 'objectSid'), 0)).Value } catch { }
        if ($sid -match '-50[02]$') { Add-Block 'The built-in Administrator and krbtgt accounts are never moved here.'; return }
        if (($uac -band 8192) -ne 0 -or ($uac -band 67108864) -ne 0) { Add-Block 'Domain controllers are never moved here.'; return }
    }
    $to = Get-Object $D $dest @()
    if (-not $to) { Add-Block 'The OU or container to move it to was not found in the domain.'; return }
    if (-not (Test-Container $to)) { Add-Block 'Objects are moved to an OU or a container.'; return }
    $dest = [string](Get-One $to 'distinguishedName')
    $parent = Get-ParentDn $fixTarget
    $name = Get-ShortName $fixTarget
    if ($parent -ieq $dest) { Add-Met ($name + ' is already in ' + (Get-ShortName $dest) + '.'); return }
    $rdn = ($fixTarget -split '(?<!\\),', 2)[0]
    $newDn = $rdn + ',' + $dest
    Add-Change $name 'Place' $parent $dest @{ kind = 'move'; server = $D.server; dn = $fixTarget; to = $dest } @{ kind = 'move'; target = $newDn; items = @($parent) }
}

function Plan-NewOu {
    param($D)
    $name = $(if ($fixItems.Count -eq 1) { $fixItems[0].Trim() } else { '' })
    if ($name -notmatch '^[^,+"\\<>;=#/\x00-\x1f]{1,64}$') { Add-Block 'The OU name is not valid.'; return }
    $props = Get-Object $D $fixTarget @()
    if (-not $props) { Add-Block 'That OU or domain was not found in the domain.'; return }
    $c = Get-Classes $props
    if (-not ($c -contains 'organizationalUnit' -or $c -contains 'domainDNS')) { Add-Block 'A new OU is made in the domain or in another OU.'; return }
    $parent = [string](Get-One $props 'distinguishedName')
    $exists = @(Find-Entries $D.server $D.domainDn ('(distinguishedName=' + (Get-LdapEscaped ('OU=' + $name + ',' + $parent)) + ')') @('name') 1)
    if ($exists.Count) { Add-Met ('An OU named ' + $name + ' is already in ' + (Get-ShortName $parent) + '.'); return }
    Add-Change ($name + ' in ' + (Get-ShortName $parent)) 'OU' 'None' 'New, empty, protected from accidental deletion' @{ kind = 'newou'; server = $D.server; dn = $parent; name = $name }
}

function Invoke-TreeChange {
    param($Do)
    switch ($Do.kind) {
        'gplink' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try {
                $e.RefreshCache(@('gPLink'))
                $now = ''; if ($e.Properties['gPLink'].Count) { $now = [string]$e.Properties['gPLink'][0] }
                if ($now -cne [string]$Do.expected) { throw 'The links changed since the preview; nothing was changed.' }
                if ([string]$Do.value) { $e.Put('gPLink', [string]$Do.value) } else { $e.PutEx(1, 'gPLink', $null) }
                $e.SetInfo()
            } finally { $e.Dispose() }
        }
        'gpoptions' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try { $e.Put('gPOptions', [int]$Do.value); $e.SetInfo() } finally { $e.Dispose() }
        }
        'lockout' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try { $e.Put('lockoutTime', 0); $e.SetInfo() } finally { $e.Dispose() }
        }
        'move' {
            $e = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            $to = New-Entry ('LDAP://' + $Do.server + '/' + $Do.to)
            try { $e.MoveTo($to) } finally { $e.Dispose(); $to.Dispose() }
        }
        'newou' {
            $parent = New-Entry ('LDAP://' + $Do.server + '/' + $Do.dn)
            try {
                $ou = $parent.Children.Add(('OU=' + $Do.name), 'organizationalUnit')
                $ou.CommitChanges()
                # Protect it from accidental deletion: deny Everyone delete
                # and delete subtree on the OU itself.
                $everyone = New-Object System.Security.Principal.SecurityIdentifier('S-1-1-0')
                $rule = New-Object System.DirectoryServices.ActiveDirectoryAccessRule($everyone, ([System.DirectoryServices.ActiveDirectoryRights]'Delete, DeleteTree'), ([System.Security.AccessControl.AccessControlType]::Deny))
                $ou.ObjectSecurity.AddAccessRule($rule)
                $ou.CommitChanges()
                $ou.Dispose()
            } finally { $parent.Dispose() }
        }
        default { Invoke-AdChange $Do }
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

function Plan-DismountDatabase {
    if ($fixTarget -notmatch '^[A-Za-z0-9 _.\-()]{1,64}$') { Add-Block 'The database name is not valid.'; return }
    $db = @(Invoke-Exchange ('Get-MailboxDatabase -Identity ' + (Get-Quoted $fixTarget) + ' -Status'))
    if ($db.Count -ne 1) { Add-Block ('Exchange has no single database named ' + $fixTarget + '.'); return }
    if (-not $db[0].Mounted) { Add-Met ($fixTarget + ' is already dismounted.'); return }
    Add-Change $fixTarget 'Database' 'Mounted' 'Not mounted' @{ kind = 'dismount'; name = $fixTarget } @{ kind = 'mountdb'; target = $fixTarget }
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
            { $_ -in @('gplinkon', 'gplinkoff', 'gplinkenforce', 'gplinkunenforce', 'gplinkremove') } { Plan-GpLink $d $fixKind }
            'gplinkset' { Plan-GpLinkSet $d }
            'blockinherit' { Plan-Inherit $d $true }
            'unblockinherit' { Plan-Inherit $d $false }
            { $_ -in @('acctenable', 'acctdisable', 'acctunlock') } { Plan-Account $d $fixKind }
            'move' { Plan-Move $d }
            'newou' { Plan-NewOu $d }
            default { throw ('This change is not known: ' + $fixKind) }
        }
    }
    else {
        if ($fixKind -ne 'mountdb' -and $fixKind -ne 'dismountdb') { throw ('This change is not known: ' + $fixKind) }
        if (-not $script:Session) { Connect-Exchange }
        if ($fixKind -eq 'mountdb') { Plan-MountDatabase } else { Plan-DismountDatabase }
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
                elseif ($c.do.kind -eq 'dismount') { [void](Invoke-Exchange ('Dismount-Database -Identity ' + (Get-Quoted $c.do.name) + ' -Confirm:$false')) }
                else { Invoke-TreeChange $c.do }
                $row.ok = $true
                if ($c.undo) { $row.undoReq = $c.undo }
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
