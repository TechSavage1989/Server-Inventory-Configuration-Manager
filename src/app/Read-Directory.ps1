param(
    [Parameter(Mandatory = $true)][ValidateSet('AD', 'Exchange', 'Browse', 'Object')][string]$Mode,
    [string]$Target = '',
    [string]$Container = '',
    [Parameter(Mandatory = $true)][string]$ResultPath,
    [ValidateRange(30, 3650)][int]$StaleDays = 90,
    [ValidateRange(100, 100000)][int]$MailboxLimit = 10000,
    [switch]$InputFromStdin
)

# Reads Active Directory or an on-premises Exchange organization (AGENTS
# rule 174, 2026-12-05, owner: "add active directory and exchange/Exchange
# online configuration and discovery features"; "The app needs to continue
# to be fully functional on systems as old as Server 2012").
#
# AD only reads, from this computer, through LDAP (System.DirectoryServices,
# signed and sealed): the forest and domain, functional levels, schema
# versions, domain controllers with their sites, global catalogs and each
# one's inbound replication (msDS-ReplAllInboundNeighbors, a read-only
# constructed attribute), FSMO owners, sites, subnets and site links, OUs,
# Group Policy objects and their links, trusts, AD-integrated DNS zones,
# authorized DHCP servers, the password policy, admin group members and
# user and computer accounts (counts and the stale ones). Nothing is
# installed or run on any domain controller and no RSAT module is needed.
#
# Exchange only reads, through Exchange's own PowerShell endpoint
# (http://<server>/PowerShell/, Kerberos, the session Exchange's management
# tools use), Get- cmdlets only: servers, databases, availability groups,
# mailboxes and their sizes, connectors, certificates, virtual directories,
# accepted domains and the hybrid configuration. Nothing is changed and no
# program or script is copied to the server.
#
# The account arrives as one JSON line on standard input
# {"user","password"}, never on a command line; an empty one uses this
# Windows account. Lines starting @@DX@@ carry progress for the
# application. Compatible with Windows PowerShell 3.0 and later.

$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

function Write-Line { param([string]$Text) [Console]::Out.WriteLine($Text); [Console]::Out.Flush() }
function Write-Log { param([string]$Level, [string]$Message) Write-Line ('{0} [{1}] {2}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $Level, $Message) }
function Write-Step { param([string]$Step, [int]$Percent) Write-Line ('@@DX@@' + (ConvertTo-Json -InputObject @{ step = $Step; percent = $Percent } -Compress)) }
function Write-Result { param($Value) [IO.File]::WriteAllText($ResultPath, (ConvertTo-Json -InputObject $Value -Depth 8 -Compress), (New-Object System.Text.UTF8Encoding($false))) }
function Get-Iso { param($Value) if ($Value -is [DateTime] -and $Value.Year -gt 1601) { return $Value.ToUniversalTime().ToString('o') } return '' }
function Get-FileTimeIso {
    param($Value)
    try { $n = [long]$Value; if ($n -gt 0 -and $n -lt 2650467743999999999) { return [DateTime]::FromFileTimeUtc($n).ToString('o') } } catch { }
    return ''
}

$script:Warnings = New-Object System.Collections.ArrayList
function Add-Warning { param([string]$Text) [void]$script:Warnings.Add($Text); Write-Log 'WARN' $Text }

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
if ($Target -and $Target -notmatch '^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$') {
    Write-Result @{ error = 'The name is not valid.' }
    exit 3
}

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
function Find-All {
    param([string]$Server, [string]$Base, [string]$Filter, [string[]]$Properties, [int]$Limit = 0, [string]$Scope = 'Subtree')
    $root = New-Entry ('LDAP://' + $Server + '/' + $Base)
    $searcher = New-Object System.DirectoryServices.DirectorySearcher($root)
    $searcher.Filter = $Filter
    $searcher.PageSize = 1000
    $searcher.SearchScope = $Scope
    $searcher.ClientTimeout = New-TimeSpan -Minutes 5
    if ($Limit -gt 0) { $searcher.SizeLimit = $Limit }
    foreach ($p in $Properties) { [void]$searcher.PropertiesToLoad.Add($p) }
    $results = $searcher.FindAll()
    try { foreach ($r in $results) { , $r.Properties } } finally { $results.Dispose(); $root.Dispose() }
}
function Get-ServerFromNtdsDn {
    param([string]$Dn)
    if (-not $Dn) { return '' }
    $parts = $Dn -split '(?<!\\),'
    if ($parts.Count -gt 1) { return ($parts[1] -replace '^CN=', '') }
    return $Dn
}
function Test-Port {
    param([string]$HostName, [int]$Port)
    $client = New-Object System.Net.Sockets.TcpClient
    try {
        $wait = $client.BeginConnect($HostName, $Port, $null, $null)
        if (-not $wait.AsyncWaitHandle.WaitOne(3000)) { return $false }
        $client.EndConnect($wait)
        return $true
    }
    catch { return $false }
    finally { $client.Close() }
}
function Read-Neighbors {
    param([string]$Server, [string]$Nc)
    $list = @()
    $entry = New-Entry ('LDAP://' + $Server + '/' + $Nc)
    try {
        $entry.RefreshCache(@('msDS-ReplAllInboundNeighbors'))
        foreach ($text in $entry.Properties['msDS-ReplAllInboundNeighbors']) {
            try {
                $x = [xml]([string]$text)
                $n = $x.DS_REPL_NEIGHBOR
                $list += @{
                    nc          = [string]$n.pszNamingContext
                    partner     = (Get-ServerFromNtdsDn ([string]$n.pszSourceDsaDN))
                    lastSuccess = [string]$n.ftimeLastSyncSuccess
                    lastAttempt = [string]$n.ftimeLastSyncAttempt
                    result      = [int]$n.dwLastSyncResult
                    failures    = [int]$n.cNumConsecutiveSyncFailures
                }
            }
            catch { }
        }
    }
    finally { $entry.Dispose() }
    return , $list
}
function Get-GpLinks {
    param([string]$Value)
    $out = @()
    if (-not $Value) { return , $out }
    # gPLink lists the links lowest precedence first: the last one is link
    # order 1. Option bit 1 turns the link off, bit 2 enforces it.
    $found = @([regex]::Matches($Value, '\[LDAP://([^;\]]+);(\d+)\]'))
    $i = 0
    foreach ($m in $found) {
        $dn = $m.Groups[1].Value
        $id = ''
        if ($dn -match '\{[0-9A-Fa-f\-]{36}\}') { $id = $Matches[0].ToUpper() }
        $opt = [int]$m.Groups[2].Value
        $out += @{ id = $id; option = $opt; order = ($found.Count - $i); enforced = [bool]($opt -band 2); disabled = [bool]($opt -band 1) }
        $i++
    }
    return , $out
}

function Read-AD {
    $server = $Target
    if (-not $server) {
        try { $server = [System.DirectoryServices.ActiveDirectory.Domain]::GetComputerDomain().Name }
        catch { throw 'This computer is not in a domain. Type the domain or a domain controller name.' }
    }
    Write-Step 'connect' 2
    $rootDse = New-Entry ('LDAP://' + $server + '/RootDSE')
    try { $rootDse.RefreshCache() }
    catch {
        $msg = $_.Exception.Message
        if ($msg -match 'password|credential|logon|unknown user') { throw ('The domain refused the account: ' + $msg) }
        throw ('No domain controller of ' + $server + ' answered over LDAP (TCP 389): ' + $msg)
    }
    $p = $rootDse.Properties
    $domainDn = [string]$p['defaultNamingContext'][0]
    $configDn = [string]$p['configurationNamingContext'][0]
    $schemaDn = [string]$p['schemaNamingContext'][0]
    $forestDn = [string]$p['rootDomainNamingContext'][0]
    $readFrom = [string]$p['dnsHostName'][0]
    $ad = @{
        server        = $server
        readFrom      = $readFrom
        domainDn      = $domainDn
        forestLevel   = [int]$p['forestFunctionality'][0]
        domainLevel   = [int]$p['domainFunctionality'][0]
        readAs        = $(if ($inputs.user) { $inputs.user } else { [Security.Principal.WindowsIdentity]::GetCurrent().Name })
    }
    $rootDse.Dispose()
    $s = $readFrom
    if (-not $s) { $s = $server }

    # RootDSE answers anyone; the first real search shows whether the domain
    # accepted the account. 0x80072020 (an operations error) means it treated
    # the reader as nobody: a local account of this computer, or a sign-in
    # with no domain credentials for the network (Remote Desktop's restricted
    # admin mode, runas /netonly gone wrong).
    try { $null = @(Find-All $s $domainDn '(objectClass=domainDNS)' @('distinguishedName') 1 'Base') }
    catch {
        $msg = $_.Exception.Message
        $code = 0; try { $code = $_.Exception.InnerException.ErrorCode } catch { }
        if ($msg -match 'operations error|successful bind' -or $code -eq -2147016672) {
            $who = $ad.readAs
            $local = $false
            if (-not $inputs.user) {
                $role = 0; try { $role = [int](Get-WmiObject -Class Win32_ComputerSystem -ErrorAction Stop).DomainRole } catch { }
                $local = ($role -lt 4) -and ($who -like ($env:COMPUTERNAME + '\*'))
            }
            throw ('DXNOBIND|' + $(if ($local) { 'local' } elseif ($inputs.user) { 'typed' } else { 'current' }) + '|' + $who + '|' + $msg)
        }
        if ($msg -match 'password|credential|logon|unknown user') { throw ('The domain refused the account: ' + $msg) }
        throw
    }

    Write-Step 'forest' 6
    $ad.domains = @()
    foreach ($r in (Find-All $s ('CN=Partitions,' + $configDn) '(&(objectClass=crossRef)(nETBIOSName=*))' @('dnsRoot', 'nETBIOSName', 'nCName', 'systemFlags'))) {
        $nc = [string](Get-One $r 'nCName')
        $item = @{ name = [string](Get-One $r 'dnsRoot'); netbios = [string](Get-One $r 'nETBIOSName'); dn = $nc }
        $ad.domains += $item
        if ($nc -eq $domainDn) { $ad.domain = $item.name; $ad.netbios = $item.netbios }
        if ($nc -eq $forestDn) { $ad.forest = $item.name }
    }
    try {
        $schema = New-Entry ('LDAP://' + $s + '/' + $schemaDn); $schema.RefreshCache(@('objectVersion')); $ad.schemaVersion = [int]$schema.Properties['objectVersion'][0]; $schema.Dispose()
    } catch { Add-Warning ('The schema version was not read: ' + $_.Exception.Message) }
    try {
        $ex = @(Find-All $s $schemaDn '(cn=ms-Exch-Schema-Version-Pt)' @('rangeUpper') 1 'OneLevel')
        if ($ex.Count) { $ad.exchangeSchema = [int](Get-One $ex[0] 'rangeUpper') }
    } catch { }
    try {
        $rb = @(Find-All $s ('CN=Optional Features,CN=Directory Service,CN=Windows NT,CN=Services,' + $configDn) '(cn=Recycle Bin Feature)' @('msDS-EnabledFeatureBL'))
        $ad.recycleBin = [bool]($rb.Count -and $rb[0]['msds-enabledfeaturebl'].Count)
    } catch { Add-Warning ('The Recycle Bin state was not read: ' + $_.Exception.Message) }
    try {
        $dfsr = @(Find-All $s ('CN=DFSR-GlobalSettings,CN=System,' + $domainDn) '(cn=Domain System Volume)' @('cn') 1)
        $ad.sysvol = $(if ($dfsr.Count) { 'DFSR' } else { 'FRS' })
    } catch { $ad.sysvol = 'FRS' }

    Write-Step 'policy' 10
    $head = New-Entry ('LDAP://' + $s + '/' + $domainDn)
    $head.RefreshCache(@('minPwdLength', 'maxPwdAge', 'pwdHistoryLength', 'pwdProperties', 'lockoutThreshold', 'lockoutDuration', 'fSMORoleOwner', 'objectSid', 'gPLink', 'gPOptions', 'ms-DS-MachineAccountQuota'))
    $hp = $head.Properties
    $age = 0; try { $age = [long]$head.ConvertLargeIntegerToInt64($hp['maxPwdAge'][0]) } catch { }
    $lock = 0; try { $lock = [long]$head.ConvertLargeIntegerToInt64($hp['lockoutDuration'][0]) } catch { }
    $ad.passwordPolicy = @{
        minLength        = [int]$hp['minPwdLength'][0]
        maxAgeDays       = $(if ($age -eq [long]::MinValue -or $age -eq 0) { 0 } else { [int]([math]::Abs($age) / 864000000000) })
        history          = [int]$hp['pwdHistoryLength'][0]
        complexity       = [bool]([int]$hp['pwdProperties'][0] -band 1)
        lockoutThreshold = [int]$hp['lockoutThreshold'][0]
        lockoutMinutes   = $(if ($lock -eq [long]::MinValue) { -1 } else { [int]([math]::Abs($lock) / 600000000) })
    }
    try { $ad.machineAccountQuota = [int]$hp['ms-DS-MachineAccountQuota'][0] } catch { }
    $domainSid = (New-Object System.Security.Principal.SecurityIdentifier($hp['objectSid'][0], 0)).Value
    $ad.domainSid = $domainSid
    $links = @{}
    $linkDetail = @{}
    function Add-LinkDetail { param($Link, [string]$TargetDn, [string]$Label) if (-not $linkDetail[$Link.id]) { $linkDetail[$Link.id] = @() }; $linkDetail[$Link.id] += @{ target = $TargetDn; label = $Label; order = $Link.order; enforced = $Link.enforced; disabled = $Link.disabled } }
    $ad.domainLinks = @()
    foreach ($l in (Get-GpLinks ([string]$hp['gPLink'][0]))) { $links[$l.id] = @($domainDn); Add-LinkDetail $l $domainDn ''; $ad.domainLinks += @{ id = $l.id; order = $l.order; enforced = $l.enforced; disabled = $l.disabled } }
    $ad.domainBlocked = $false; try { $ad.domainBlocked = ([int]$hp['gPOptions'][0] -eq 1) } catch { }
    $fsmo = @{ pdc = (Get-ServerFromNtdsDn ([string]$hp['fSMORoleOwner'][0])) }
    $head.Dispose()
    foreach ($pair in @(@('rid', ('CN=RID Manager$,CN=System,' + $domainDn)), @('infrastructure', ('CN=Infrastructure,' + $domainDn)), @('domainNaming', ('CN=Partitions,' + $configDn)), @('schema', $schemaDn))) {
        try { $e = New-Entry ('LDAP://' + $s + '/' + $pair[1]); $e.RefreshCache(@('fSMORoleOwner')); $fsmo[$pair[0]] = Get-ServerFromNtdsDn ([string]$e.Properties['fSMORoleOwner'][0]); $e.Dispose() }
        catch { Add-Warning ('The ' + $pair[0] + ' role owner was not read: ' + $_.Exception.Message) }
    }
    $ad.fsmo = $fsmo
    try { $ad.fineGrainedPolicies = @(Find-All $s ('CN=Password Settings Container,CN=System,' + $domainDn) '(objectClass=msDS-PasswordSettings)' @('cn')).Count } catch { $ad.fineGrainedPolicies = 0 }

    Write-Step 'sites' 14
    $sites = @{}
    foreach ($r in (Find-All $s ('CN=Sites,' + $configDn) '(objectClass=site)' @('name', 'gPLink') 0 'OneLevel')) {
        $name = [string](Get-One $r 'name')
        $sites[$name] = @{ name = $name; subnets = @(); dcs = @() }
        foreach ($l in (Get-GpLinks ([string](Get-One $r 'gPLink')))) { if (-not $links[$l.id]) { $links[$l.id] = @() }; $links[$l.id] += ('Site ' + $name); Add-LinkDetail $l ('CN=' + $name + ',CN=Sites,' + $configDn) ('Site ' + $name) }
    }
    foreach ($r in (Find-All $s ('CN=Subnets,CN=Sites,' + $configDn) '(objectClass=subnet)' @('name', 'siteObject') 0 'OneLevel')) {
        $site = ([string](Get-One $r 'siteObject') -split '(?<!\\),')[0] -replace '^CN=', ''
        if ($site -and $sites[$site]) { $sites[$site].subnets += [string](Get-One $r 'name') }
        elseif (-not $site) { if (-not $sites['']) { $sites[''] = @{ name = ''; subnets = @(); dcs = @() } }; $sites[''].subnets += [string](Get-One $r 'name') }
    }
    $ad.siteLinks = @()
    foreach ($r in (Find-All $s ('CN=IP,CN=Inter-Site Transports,CN=Sites,' + $configDn) '(objectClass=siteLink)' @('name', 'cost', 'replInterval', 'siteList') 0 'OneLevel')) {
        $members = @(); foreach ($x in $r['sitelist']) { $members += (([string]$x -split '(?<!\\),')[0] -replace '^CN=', '') }
        $ad.siteLinks += @{ name = [string](Get-One $r 'name'); cost = [int](Get-One $r 'cost'); interval = [int](Get-One $r 'replInterval'); sites = $members }
    }
    $gcs = @{}
    $dcSite = @{}
    foreach ($r in (Find-All $s ('CN=Sites,' + $configDn) '(objectClass=nTDSDSA)' @('distinguishedName', 'options'))) {
        $dn = [string](Get-One $r 'distinguishedName')
        $parts = $dn -split '(?<!\\),'
        $srv = ($parts[1] -replace '^CN=', '').ToUpper()
        $dcSite[$srv] = ($parts[3] -replace '^CN=', '')
        $gcs[$srv] = [bool]([int](Get-One $r 'options') -band 1)
    }

    Write-Step 'dcs' 18
    $ad.dcs = @()
    $dcList = @(Find-All $s $domainDn '(&(objectCategory=computer)(userAccountControl:1.2.840.113556.1.4.803:=8192))' @('name', 'dNSHostName', 'operatingSystem', 'operatingSystemVersion', 'primaryGroupID', 'lastLogonTimestamp') 500)
    $dcList += @(Find-All $s $domainDn '(&(objectCategory=computer)(primaryGroupID=521))' @('name', 'dNSHostName', 'operatingSystem', 'operatingSystemVersion', 'primaryGroupID', 'lastLogonTimestamp') 500)
    $seen = @{}
    $i = 0
    foreach ($r in $dcList) {
        $name = [string](Get-One $r 'name')
        if ($seen[$name.ToUpper()]) { continue }
        $seen[$name.ToUpper()] = $true
        $i++
        $dns = [string](Get-One $r 'dNSHostName')
        if (-not $dns) { $dns = $name }
        Write-Step ('dc:' + $name) ([int](18 + 30 * $i / [math]::Max(1, $dcList.Count)))
        $dc = @{
            name     = $name
            dns      = $dns
            os       = [string](Get-One $r 'operatingSystem')
            version  = [string](Get-One $r 'operatingSystemVersion')
            rodc     = ([int](Get-One $r 'primaryGroupID') -eq 521)
            site     = [string]$dcSite[$name.ToUpper()]
            gc       = [bool]$gcs[$name.ToUpper()]
            lastLogon = (Get-FileTimeIso (Get-One $r 'lastLogonTimestamp'))
            addresses = @()
            reachable = $false
            replication = @()
            error    = ''
        }
        try { foreach ($a in [System.Net.Dns]::GetHostAddresses($dns)) { if ($a.AddressFamily -eq 'InterNetwork') { $dc.addresses += $a.ToString() } } } catch { $dc.error = 'Its name does not resolve in DNS from this computer.' }
        if ($dc.site -and $sites[$dc.site]) { $sites[$dc.site].dcs += $name }
        if (-not $dc.error) {
            if (Test-Port $dns 389) {
                $dc.reachable = $true
                foreach ($nc in @($domainDn, $configDn, $schemaDn)) {
                    try { $dc.replication += (Read-Neighbors $dns $nc) }
                    catch { $dc.error = 'Its replication was not read: ' + $_.Exception.Message; break }
                }
            }
            else { $dc.error = 'It does not answer on LDAP (TCP 389) from this computer.' }
        }
        $ad.dcs += $dc
        if ($i -ge 100) { Add-Warning 'Only the first 100 domain controllers were read.'; break }
    }
    $ad.sites = @(); foreach ($k in $sites.Keys) { $ad.sites += $sites[$k] }

    Write-Step 'ous' 50
    $ad.ous = @(); $ouCount = 0
    foreach ($r in (Find-All $s $domainDn '(objectCategory=organizationalUnit)' @('distinguishedName', 'name', 'gPLink', 'gPOptions', 'whenCreated'))) {
        $ouCount++
        $dn = [string](Get-One $r 'distinguishedName')
        $ouLinks = Get-GpLinks ([string](Get-One $r 'gPLink'))
        foreach ($l in $ouLinks) { if (-not $links[$l.id]) { $links[$l.id] = @() }; $links[$l.id] += $dn; Add-LinkDetail $l $dn '' }
        $gl = @(); foreach ($l in $ouLinks) { $gl += @{ id = $l.id; order = $l.order; enforced = $l.enforced; disabled = $l.disabled } }
        if ($ad.ous.Count -lt 5000) { $ad.ous += @{ dn = $dn; name = [string](Get-One $r 'name'); links = $ouLinks.Count; blocked = ([int](Get-One $r 'gPOptions') -eq 1); gpLinks = $gl } }
    }
    $ad.ouCount = $ouCount

    Write-Step 'gpos' 56
    $ad.gpos = @()
    foreach ($r in (Find-All $s ('CN=Policies,CN=System,' + $domainDn) '(objectClass=groupPolicyContainer)' @('displayName', 'name', 'whenCreated', 'whenChanged', 'flags', 'versionNumber', 'gPCWQLFilter') 0 'OneLevel')) {
        $id = ([string](Get-One $r 'name')).ToUpper()
        $ad.gpos += @{
            name    = [string](Get-One $r 'displayName')
            id      = $id
            created = (Get-Iso (Get-One $r 'whenCreated'))
            changed = (Get-Iso (Get-One $r 'whenChanged'))
            flags   = [int](Get-One $r 'flags')
            version = [int](Get-One $r 'versionNumber')
            wmi     = [bool](Get-One $r 'gPCWQLFilter')
            links   = $(if ($links[$id]) { @($links[$id]) } else { @() })
            linkDetails = $(if ($linkDetail[$id]) { @($linkDetail[$id]) } else { @() })
        }
    }

    # A policy whose permissions hide it from the reading account (security
    # filtering that took Authenticated Users' Read away) is left out of the
    # search without an error: matchc.org showed 2 of its policies on 3.5.9.
    # Its links still name it, and SYSVOL lists a folder for every policy, so
    # the tree can say how many it could not read instead of looking whole.
    # A deleted policy can leave a link or a folder behind too, so these are
    # "not readable", not proven hidden.
    $seen = @{}; foreach ($g in $ad.gpos) { $seen[$g.id] = $true }
    $ad.gpoCheck = $true
    $hidden = 0
    foreach ($k in @($links.Keys)) {
        if ($k -and -not $seen[$k]) {
            $ad.gpos += @{ name = ('Policy ' + $k + ' (not readable)'); id = $k; hidden = $true; links = @($links[$k]); linkDetails = $(if ($linkDetail[$k]) { @($linkDetail[$k]) } else { @() }) }
            $seen[$k] = $true; $hidden++
        }
    }
    $ad.gpoFoldersRead = $false
    $ad.gpoFolders = 0
    $dnsDomain = $ad.domain
    if (-not $dnsDomain) { $dnsDomain = (($domainDn -replace '^DC=', '') -replace ',DC=', '.') }
    $drive = $null
    try {
        $root = '\\' + $s + '\SYSVOL'
        if ($inputs.user) {
            $secure = ConvertTo-SecureString $inputs.password -AsPlainText -Force
            $pc = New-Object System.Management.Automation.PSCredential($inputs.user, $secure)
            $drive = New-PSDrive -Name ('SIMMGP' + [Guid]::NewGuid().ToString('N').Substring(0, 8)) -PSProvider FileSystem -Root $root -Credential $pc -Scope Script -ErrorAction Stop
            $root = $drive.Name + ':'
        }
        $folders = @(Get-ChildItem -LiteralPath ($root + '\' + $dnsDomain + '\Policies') -Directory -ErrorAction Stop | Where-Object { $_.Name -match '^\{[0-9A-Fa-f\-]{36}\}$' })
        $ad.gpoFolders = $folders.Count
        $ad.gpoFoldersRead = $true
        foreach ($f in $folders) {
            $k = $f.Name.ToUpper()
            if (-not $seen[$k]) { $ad.gpos += @{ name = ('Policy ' + $k + ' (not readable)'); id = $k; hidden = $true; links = @(); linkDetails = @() }; $seen[$k] = $true; $hidden++ }
        }
    }
    catch { Add-Warning ('The policy folders in SYSVOL were not listed, so policies hidden from this account and linked nowhere cannot be counted: ' + $_.Exception.Message) }
    finally { if ($drive) { try { Remove-PSDrive -Name $drive.Name -Force -ErrorAction SilentlyContinue } catch { } } }
    $ad.gposHidden = $hidden
    if ($hidden) { Add-Warning ([string]$hidden + ' group policies are linked or have a SYSVOL folder but could not be read with this account: their permissions hide them from it, or they were deleted and left a link or folder behind.') }

    Write-Step 'trusts' 60
    $ad.trusts = @()
    foreach ($r in (Find-All $s ('CN=System,' + $domainDn) '(objectClass=trustedDomain)' @('trustPartner', 'trustDirection', 'trustType', 'trustAttributes', 'whenChanged') 0 'OneLevel')) {
        $ad.trusts += @{ name = [string](Get-One $r 'trustPartner'); direction = [int](Get-One $r 'trustDirection'); type = [int](Get-One $r 'trustType'); attributes = [int](Get-One $r 'trustAttributes'); changed = (Get-Iso (Get-One $r 'whenChanged')) }
    }

    Write-Step 'dns' 63
    $ad.dnsZones = @()
    $zoneBases = @(@('Domain', ('DC=DomainDnsZones,' + $domainDn)), @('Forest', ('DC=ForestDnsZones,' + $forestDn)), @('Domain (legacy)', ('CN=MicrosoftDNS,CN=System,' + $domainDn)))
    foreach ($z in $zoneBases) {
        try {
            foreach ($r in (Find-All $s $z[1] '(objectClass=dnsZone)' @('name', 'whenChanged', 'dNSProperty'))) {
                $zn = [string](Get-One $r 'name')
                if ($zn -eq 'RootDNSServers' -or $zn -like '..*') { continue }
                $ad.dnsZones += @{ name = $zn; partition = $z[0]; reverse = ($zn -like '*.in-addr.arpa' -or $zn -like '*.ip6.arpa'); changed = (Get-Iso (Get-One $r 'whenChanged')) }
            }
        }
        catch { if ($z[0] -ne 'Domain (legacy)') { Add-Warning ('The DNS zones in the ' + $z[0].ToLower() + ' partition were not read: ' + $_.Exception.Message) } }
    }
    $ad.dhcpServers = @()
    try {
        foreach ($r in (Find-All $s ('CN=NetServices,CN=Services,' + $configDn) '(objectClass=dHCPClass)' @('name') 0 'OneLevel')) {
            $n = [string](Get-One $r 'name'); if ($n -and $n -ne 'DhcpRoot') { $ad.dhcpServers += $n }
        }
    } catch { }

    Write-Step 'admins' 66
    $ad.admins = @()
    foreach ($g in @(@('Domain Admins', ($domainSid + '-512')), @('Enterprise Admins', ($domainSid + '-519')), @('Schema Admins', ($domainSid + '-518')), @('Administrators', 'S-1-5-32-544'))) {
        try {
            $grp = @(Find-All $s $domainDn ('(objectSid=' + $g[1] + ')') @('distinguishedName') 1)
            if (-not $grp.Count) { continue }
            $gdn = [string](Get-One $grp[0] 'distinguishedName')
            $esc = $gdn -replace '\\', '\5c' -replace '\(', '\28' -replace '\)', '\29' -replace '\*', '\2a'
            foreach ($m in (Find-All $s $domainDn ('(&(objectCategory=person)(memberOf:1.2.840.113556.1.4.1941:=' + $esc + '))') @('sAMAccountName', 'displayName', 'userAccountControl', 'lastLogonTimestamp', 'pwdLastSet') 500)) {
                $ad.admins += @{ group = $g[0]; account = [string](Get-One $m 'sAMAccountName'); name = [string](Get-One $m 'displayName'); enabled = -not ([int](Get-One $m 'userAccountControl') -band 2); lastLogon = (Get-FileTimeIso (Get-One $m 'lastLogonTimestamp')); passwordSet = (Get-FileTimeIso (Get-One $m 'pwdLastSet')) }
            }
        }
        catch { Add-Warning ('The members of ' + $g[0] + ' were not read: ' + $_.Exception.Message) }
    }
    try {
        $k = @(Find-All $s $domainDn '(sAMAccountName=krbtgt)' @('pwdLastSet') 1)
        if ($k.Count) { $ad.krbtgtPasswordSet = (Get-FileTimeIso (Get-One $k[0] 'pwdLastSet')) }
    } catch { }

    $cut = [DateTime]::UtcNow.AddDays(-$StaleDays).ToFileTimeUtc()
    Write-Step 'users' 70
    $u = @{ total = 0; enabled = 0; disabled = 0; stale = 0; neverSignedIn = 0; passwordNeverExpires = 0; locked = 0 }
    $staleUsers = New-Object System.Collections.ArrayList
    foreach ($r in (Find-All $s $domainDn '(&(objectCategory=person)(objectClass=user))' @('sAMAccountName', 'displayName', 'userAccountControl', 'lastLogonTimestamp', 'whenCreated', 'lockoutTime'))) {
        $u.total++
        $uac = [int](Get-One $r 'userAccountControl')
        if ($uac -band 2) { $u.disabled++; continue }
        $u.enabled++
        if ($uac -band 65536) { $u.passwordNeverExpires++ }
        $lt = Get-One $r 'lockoutTime'; if ($lt -and [long]$lt -gt 0) { $u.locked++ }
        $last = Get-One $r 'lastLogonTimestamp'
        if (-not $last) {
            $u.neverSignedIn++
            $created = Get-One $r 'whenCreated'
            if ($created -is [DateTime] -and $created.ToUniversalTime() -gt [DateTime]::UtcNow.AddDays(-$StaleDays)) { continue }
        }
        elseif ([long]$last -ge $cut) { continue }
        $u.stale++
        if ($staleUsers.Count -lt 500) { [void]$staleUsers.Add(@{ account = [string](Get-One $r 'sAMAccountName'); name = [string](Get-One $r 'displayName'); lastLogon = (Get-FileTimeIso $last) }) }
    }
    $ad.users = $u
    $ad.staleUsers = @($staleUsers)

    Write-Step 'computers' 85
    $c = @{ total = 0; enabled = 0; servers = 0; stale = 0; byOs = @{} }
    $staleComputers = New-Object System.Collections.ArrayList
    foreach ($r in (Find-All $s $domainDn '(objectCategory=computer)' @('name', 'operatingSystem', 'userAccountControl', 'lastLogonTimestamp', 'whenCreated'))) {
        $c.total++
        $uac = [int](Get-One $r 'userAccountControl')
        if ($uac -band 2) { continue }
        $c.enabled++
        $os = [string](Get-One $r 'operatingSystem'); if (-not $os) { $os = 'Not reported' }
        if ($os -match 'Server') { $c.servers++ }
        if ($c.byOs.ContainsKey($os)) { $c.byOs[$os]++ } else { $c.byOs[$os] = 1 }
        $last = Get-One $r 'lastLogonTimestamp'
        if ($last -and [long]$last -ge $cut) { continue }
        if (-not $last) { $created = Get-One $r 'whenCreated'; if ($created -is [DateTime] -and $created.ToUniversalTime() -gt [DateTime]::UtcNow.AddDays(-$StaleDays)) { continue } }
        $c.stale++
        if ($staleComputers.Count -lt 500) { [void]$staleComputers.Add(@{ name = [string](Get-One $r 'name'); os = $os; lastLogon = (Get-FileTimeIso $last) }) }
    }
    $ad.computers = $c
    $ad.staleComputers = @($staleComputers)

    Write-Step 'exchange' 95
    try {
        $org = @(Find-All $s ('CN=Microsoft Exchange,CN=Services,' + $configDn) '(objectClass=msExchOrganizationContainer)' @('name') 1 'OneLevel')
        if ($org.Count) {
            $ad.exchangeOrg = [string](Get-One $org[0] 'name')
            $ad.exchangeServers = @()
            foreach ($r in (Find-All $s ('CN=Microsoft Exchange,CN=Services,' + $configDn) '(objectClass=msExchExchangeServer)' @('name', 'serialNumber', 'msExchCurrentServerRoles', 'networkAddress'))) {
                $fqdn = ''
                foreach ($na in $r['networkaddress']) { if ([string]$na -like 'ncacn_ip_tcp:*') { $fqdn = ([string]$na).Substring(13) } }
                $ad.exchangeServers += @{ name = [string](Get-One $r 'name'); version = [string](Get-One $r 'serialNumber'); roles = [int](Get-One $r 'msExchCurrentServerRoles'); fqdn = $fqdn }
            }
        }
    } catch { }
    Write-Step 'done' 100
    return $ad
}

# ---------------------------------------------------------- Exchange ----

function Get-Bytes {
    param($Value)
    if ($null -eq $Value) { return [long]-1 }
    $t = [string]$Value
    if ($t -match '\(([\d,\. ]+) bytes\)') { return [long](($Matches[1]) -replace '[^\d]', '') }
    try { return [long]$Value.ToBytes() } catch { }
    return [long]-1
}
function Get-List { param($Value) $out = @(); foreach ($v in @($Value)) { if ($null -ne $v -and [string]$v -ne '') { $out += [string]$v } }; return , $out }
function Quote { param([string]$Value) return "'" + ($Value -replace "'", "''") + "'" }

function Read-Exchange {
    if (-not $Target) { throw 'Type the name of an Exchange server.' }
    if ($Target -match '^\d{1,3}(\.\d{1,3}){3}$') { throw 'Exchange signs in with Kerberos, which needs the server''s name: type its DNS name, not its address.' }
    Write-Step 'connect' 2
    $options = @{ ConfigurationName = 'Microsoft.Exchange'; ConnectionUri = ('http://' + $Target + '/PowerShell/'); Authentication = 'Kerberos'; ErrorAction = 'Stop' }
    if ($inputs.user) {
        $secure = New-Object System.Security.SecureString
        foreach ($ch in $inputs.password.ToCharArray()) { $secure.AppendChar($ch) }
        $secure.MakeReadOnly()
        $options.Credential = New-Object System.Management.Automation.PSCredential($inputs.user, $secure)
    }
    $session = $null
    try { $session = New-PSSession @options }
    catch {
        $msg = $_.Exception.Message
        if ($msg -match 'Access is denied|access denied|logon failure|unknown user') { throw ('Exchange refused the account: ' + $msg) }
        throw ('Exchange''s PowerShell endpoint on ' + $Target + ' did not answer (http://' + $Target + '/PowerShell/, TCP 80): ' + $msg)
    }
    $options = $null
    $ex = @{ server = $Target; readAs = $(if ($inputs.user) { $inputs.user } else { [Security.Principal.WindowsIdentity]::GetCurrent().Name }) }
    function Run {
        param([string]$Command, [string]$What)
        try { return @(Invoke-Command -Session $session -ScriptBlock ([ScriptBlock]::Create($Command)) -ErrorAction Stop) }
        catch { Add-Warning ($What + ' was not read: ' + $_.Exception.Message); return @() }
    }
    try {
        Write-Step 'organization' 6
        $org = Run 'Get-OrganizationConfig' 'The organization'
        if ($org.Count) { $ex.organization = [string]$org[0].Name }
        Write-Step 'servers' 10
        $ex.servers = @()
        $names = @()
        foreach ($x in (Run 'Get-ExchangeServer' 'The servers')) {
            $names += [string]$x.Name
            $ex.servers += @{ name = [string]$x.Name; fqdn = [string]$x.Fqdn; edition = [string]$x.Edition; version = [string]$x.AdminDisplayVersion; roles = [string]$x.ServerRole; site = ([string]$x.Site -split '/')[-1] }
        }
        Write-Step 'databases' 18
        $ex.databases = @()
        foreach ($d in (Run 'Get-MailboxDatabase -Status' 'The databases')) {
            $ex.databases += @{
                name = [string]$d.Name; server = [string]$d.Server; mounted = [bool]$d.Mounted; sizeBytes = (Get-Bytes $d.DatabaseSize); whitespaceBytes = (Get-Bytes $d.AvailableNewMailboxSpace)
                edbPath = [string]$d.EdbFilePath; logPath = [string]$d.LogFolderPath; lastFullBackup = (Get-Iso $d.LastFullBackup); lastIncrementalBackup = (Get-Iso $d.LastIncrementalBackup)
                circularLogging = [bool]$d.CircularLoggingEnabled; dag = [string]$d.MasterServerOrAvailabilityGroup; mailboxes = 0; usedBytes = [long]0
            }
        }
        $ex.dags = @()
        foreach ($g in (Run 'Get-DatabaseAvailabilityGroup' 'The availability groups')) { $ex.dags += @{ name = [string]$g.Name; servers = (Get-List $g.Servers); witness = [string]$g.WitnessServer } }

        Write-Step 'mailboxes' 26
        $types = @{}
        $byGuid = @{}
        $boxes = Run ('Get-Mailbox -ResultSize ' + $MailboxLimit) 'The mailboxes'
        $ex.mailboxCount = $boxes.Count
        $ex.mailboxLimitHit = ($boxes.Count -ge $MailboxLimit)
        foreach ($m in $boxes) {
            $t = [string]$m.RecipientTypeDetails; if (-not $t) { $t = 'Mailbox' }
            if ($types.ContainsKey($t)) { $types[$t]++ } else { $types[$t] = 1 }
            $byGuid[[string]$m.ExchangeGuid] = @{ primary = [string]$m.PrimarySmtpAddress; type = $t; hidden = [bool]$m.HiddenFromAddressListsEnabled; archive = ([string]$m.ArchiveStatus -eq 'Active') }
        }
        $boxes = $null
        $ex.mailboxTypes = $types
        $sizes = New-Object System.Collections.ArrayList
        $i = 0
        foreach ($d in $ex.databases) {
            $i++
            Write-Step ('stats:' + $d.name) ([int](30 + 40 * $i / [math]::Max(1, $ex.databases.Count)))
            if (-not $d.mounted) { continue }
            foreach ($st in (Run ('Get-MailboxStatistics -Database ' + (Quote $d.name)) ('The mailbox sizes of ' + $d.name))) {
                if ([string]$st.DisconnectReason) { continue }
                $bytes = Get-Bytes $st.TotalItemSize
                $d.mailboxes++
                if ($bytes -gt 0) { $d.usedBytes += $bytes }
                $info = $byGuid[[string]$st.MailboxGuid]
                [void]$sizes.Add(@{ name = [string]$st.DisplayName; primary = $(if ($info) { $info.primary } else { '' }); type = $(if ($info) { $info.type } else { '' }); bytes = $bytes; items = [long]$st.ItemCount; lastLogon = (Get-Iso $st.LastLogonTime); database = $d.name; archive = $(if ($info) { $info.archive } else { $false }) })
            }
        }
        $ex.mailboxes = @($sizes | Sort-Object -Property @{ Expression = { $_.bytes } } -Descending | Select-Object -First 2000)
        $total = [long]0; foreach ($x in $sizes) { if ($x.bytes -gt 0) { $total += $x.bytes } }
        $ex.mailboxBytes = $total
        $sizes = $null

        Write-Step 'connectors' 74
        $ex.sendConnectors = @()
        foreach ($c in (Run 'Get-SendConnector' 'The send connectors')) { $ex.sendConnectors += @{ name = [string]$c.Name; addressSpaces = (Get-List $c.AddressSpaces); smartHosts = (Get-List $c.SmartHosts); enabled = [bool]$c.Enabled; sources = (Get-List $c.SourceTransportServers); tls = [bool]$c.RequireTLS } }
        $ex.receiveConnectors = @()
        foreach ($c in (Run 'Get-ReceiveConnector' 'The receive connectors')) { $ex.receiveConnectors += @{ name = [string]$c.Name; server = [string]$c.Server; bindings = (Get-List $c.Bindings); remoteRanges = (Get-List $c.RemoteIPRanges); auth = [string]$c.AuthMechanism; permissions = [string]$c.PermissionGroups; enabled = [bool]$c.Enabled; role = [string]$c.TransportRole } }

        Write-Step 'certificates' 80
        $ex.certificates = @()
        foreach ($n in $names) {
            foreach ($c in (Run ('Get-ExchangeCertificate -Server ' + (Quote $n)) ('The certificates of ' + $n))) {
                $ex.certificates += @{ server = $n; subject = [string]$c.Subject; thumbprint = [string]$c.Thumbprint; notAfter = (Get-Iso $c.NotAfter); services = [string]$c.Services; selfSigned = [bool]$c.IsSelfSigned; domains = (Get-List $c.CertificateDomains) }
            }
        }

        Write-Step 'urls' 86
        $ex.urls = @()
        foreach ($v in @(@('OWA', 'Get-OwaVirtualDirectory'), @('ECP', 'Get-EcpVirtualDirectory'), @('EWS', 'Get-WebServicesVirtualDirectory'), @('ActiveSync', 'Get-ActiveSyncVirtualDirectory'), @('OAB', 'Get-OabVirtualDirectory'), @('MAPI', 'Get-MapiVirtualDirectory'))) {
            $rows = @()
            try { $rows = @(Invoke-Command -Session $session -ScriptBlock ([ScriptBlock]::Create($v[1] + ' -ADPropertiesOnly')) -ErrorAction Stop) }
            catch { $rows = Run $v[1] ('The ' + $v[0] + ' addresses') }
            foreach ($r in $rows) { $ex.urls += @{ kind = $v[0]; server = [string]$r.Server; internal = [string]$r.InternalUrl; external = [string]$r.ExternalUrl } }
        }
        foreach ($r in (Run 'Get-OutlookAnywhere' 'The Outlook Anywhere names')) { $ex.urls += @{ kind = 'Outlook Anywhere'; server = [string]$r.Server; internal = [string]$r.InternalHostname; external = [string]$r.ExternalHostname } }
        $cas = @()
        try { $cas = @(Invoke-Command -Session $session -ScriptBlock ([ScriptBlock]::Create('Get-ClientAccessService')) -ErrorAction Stop) }
        catch { $cas = Run 'Get-ClientAccessServer' 'The Autodiscover addresses' }
        foreach ($r in $cas) { $ex.urls += @{ kind = 'Autodiscover'; server = [string]$r.Name; internal = [string]$r.AutoDiscoverServiceInternalUri; external = '' } }

        Write-Step 'domains' 94
        $ex.acceptedDomains = @()
        foreach ($d in (Run 'Get-AcceptedDomain' 'The accepted domains')) { $ex.acceptedDomains += @{ name = [string]$d.DomainName; type = [string]$d.DomainType; default = [bool]$d.Default } }
        $hy = Run 'Get-HybridConfiguration' 'The hybrid configuration'
        if ($hy.Count) { $ex.hybrid = @{ domains = (Get-List $hy[0].Domains); features = (Get-List $hy[0].Features); onPremisesSmartHost = [string]$hy[0].OnPremisesSmartHost } }
    }
    finally { if ($session) { Remove-PSSession -Session $session -ErrorAction SilentlyContinue } }
    Write-Step 'done' 100
    return $ex
}

# ------------------------------------------------------------ browse ----

# Browse and Object read one container's children, or one object, when the
# tree in the application opens it (rule 177). Read only, over LDAP, with
# the same account as the read.
function Get-BrowseServer {
    $server = $Target
    if (-not $server) {
        try { $server = [System.DirectoryServices.ActiveDirectory.Domain]::GetComputerDomain().Name }
        catch { throw 'This computer is not in a domain. Type the domain or a domain controller name.' }
    }
    if (-not $Container -or $Container.Length -gt 2048 -or $Container -match '[\r\n]') { throw 'The container name is not valid.' }
    return $server
}
function Get-ClassOf { param($Properties) $c = $Properties['objectclass']; if ($c -and $c.Count) { return [string]$c[$c.Count - 1] } return '' }
function Get-Uac { param($Properties) $u = 0; try { $u = [int](Get-One $Properties 'userAccountControl') } catch { }; return $u }
function Get-GroupScope { param([int]$Type) if ($Type -band 2) { return 'Global' } if ($Type -band 4) { return 'Domain local' } if ($Type -band 8) { return 'Universal' } if ($Type -band 1) { return 'Built-in' } return '' }
function Read-Browse {
    $server = Get-BrowseServer
    $limit = 2000
    $props = @('name', 'distinguishedName', 'objectClass', 'sAMAccountName', 'userAccountControl', 'lastLogonTimestamp', 'description', 'operatingSystem', 'groupType', 'mail', 'whenCreated', 'displayName', 'lockoutTime')
    $filter = '(|(objectClass=organizationalUnit)(objectClass=container)(objectClass=builtinDomain)(objectClass=user)(objectClass=computer)(objectClass=group)(objectClass=contact)(objectClass=msDS-ManagedServiceAccount)(objectClass=msDS-GroupManagedServiceAccount))'
    $items = @()
    foreach ($r in (Find-All $server $Container $filter $props ($limit + 1) 'OneLevel')) {
        $cls = Get-ClassOf $r
        $uac = Get-Uac $r
        $lock = 0; try { $lock = [long](Get-One $r 'lockoutTime') } catch { }
        $items += @{
            dn          = [string](Get-One $r 'distinguishedName')
            name        = [string](Get-One $r 'name')
            class       = $cls
            account     = [string](Get-One $r 'sAMAccountName')
            displayName = [string](Get-One $r 'displayName')
            disabled    = [bool]($uac -band 2)
            locked      = ($lock -gt 0)
            lastLogon   = (Get-FileTimeIso (Get-One $r 'lastLogonTimestamp'))
            description = [string](Get-One $r 'description')
            os          = [string](Get-One $r 'operatingSystem')
            scope       = $(if ($cls -eq 'group') { Get-GroupScope ([int](Get-One $r 'groupType')) } else { '' })
            security    = $(if ($cls -eq 'group') { [bool]([int](Get-One $r 'groupType') -band 0x80000000) } else { $false })
            mail        = [string](Get-One $r 'mail')
            created     = (Get-Iso (Get-One $r 'whenCreated'))
        }
    }
    $more = $items.Count -gt $limit
    if ($more) { $items = @($items[0..($limit - 1)]) }
    return @{ container = $Container; items = @($items); more = $more }
}
function Read-Object {
    $server = Get-BrowseServer
    $entry = New-Entry ('LDAP://' + $server + '/' + $Container)
    # The attributes Active Directory Users and Computers shows on its
    # property tabs (General, Address, Account, Profile, Telephones,
    # Organization, Member Of, Dial-in, Managed By, Object). Read only.
    $want = @('name', 'distinguishedName', 'objectClass', 'objectGUID', 'sAMAccountName', 'userPrincipalName', 'displayName', 'description', 'mail', 'title', 'department', 'company', 'telephoneNumber', 'manager', 'managedBy', 'memberOf', 'member', 'userAccountControl', 'lastLogonTimestamp', 'pwdLastSet', 'lockoutTime', 'accountExpires', 'whenCreated', 'whenChanged', 'dNSHostName', 'operatingSystem', 'operatingSystemVersion', 'operatingSystemServicePack', 'location', 'groupType', 'gPLink', 'gPOptions', 'objectSid',
        'givenName', 'initials', 'sn', 'physicalDeliveryOfficeName', 'wWWHomePage', 'url', 'otherTelephone', 'streetAddress', 'postOfficeBox', 'l', 'st', 'postalCode', 'co', 'c',
        'homePhone', 'otherHomePhone', 'pager', 'otherPager', 'mobile', 'otherMobile', 'facsimileTelephoneNumber', 'otherFacsimileTelephoneNumber', 'ipPhone', 'otherIpPhone', 'info',
        'directReports', 'primaryGroupID', 'profilePath', 'scriptPath', 'homeDirectory', 'homeDrive', 'userWorkstations', 'logonHours', 'badPwdCount', 'badPasswordTime', 'logonCount',
        'msNPAllowDialin', 'msNPCallingStationID', 'msRADIUSCallbackNumber', 'msRADIUSFramedIPAddress', 'msRADIUSServiceType', 'employeeID', 'employeeNumber', 'employeeType', 'uSNCreated', 'uSNChanged', 'mailNickname', 'proxyAddresses', 'servicePrincipalName')
    try {
        $entry.RefreshCache($want)
        $p = $entry.Properties
        $get = { param($n) $v = $p[$n]; if ($v -and $v.Count) { [string]$v[0] } else { '' } }
        $all = { param($n) @($p[$n] | Select-Object -First 200 | ForEach-Object { [string]$_ }) }
        $cls = ''; if ($p['objectClass'].Count) { $cls = [string]$p['objectClass'][$p['objectClass'].Count - 1] }
        $uac = 0; try { $uac = [int]$p['userAccountControl'][0] } catch { }
        $o = @{
            dn = (& $get 'distinguishedName'); name = (& $get 'name'); class = $cls
            account = (& $get 'sAMAccountName'); upn = (& $get 'userPrincipalName'); displayName = (& $get 'displayName')
            description = (& $get 'description'); mail = (& $get 'mail'); title = (& $get 'title'); department = (& $get 'department')
            company = (& $get 'company'); phone = (& $get 'telephoneNumber'); manager = (& $get 'manager'); managedBy = (& $get 'managedBy')
            dnsName = (& $get 'dNSHostName'); os = (& $get 'operatingSystem'); osVersion = (& $get 'operatingSystemVersion'); osServicePack = (& $get 'operatingSystemServicePack'); location = (& $get 'location')
            disabled = [bool]($uac -band 2); passwordNeverExpires = [bool]($uac -band 0x10000); uac = $uac
            created = (Get-Iso $p['whenCreated'][0]); changed = (Get-Iso $p['whenChanged'][0])
            memberOf = @($p['memberOf'] | ForEach-Object { [string]$_ })
            members = @($p['member'] | Select-Object -First 1500 | ForEach-Object { [string]$_ })
            membersMore = ($p['member'].Count -gt 1500)
            givenName = (& $get 'givenName'); initials = (& $get 'initials'); sn = (& $get 'sn'); office = (& $get 'physicalDeliveryOfficeName')
            webPage = (& $get 'wWWHomePage'); otherWebPages = (& $all 'url'); otherPhones = (& $all 'otherTelephone')
            street = (& $get 'streetAddress'); poBox = (& $get 'postOfficeBox'); city = (& $get 'l'); state = (& $get 'st'); postalCode = (& $get 'postalCode'); country = (& $get 'co'); countryCode = (& $get 'c')
            homePhone = (& $get 'homePhone'); otherHomePhones = (& $all 'otherHomePhone'); pager = (& $get 'pager'); otherPagers = (& $all 'otherPager')
            mobile = (& $get 'mobile'); otherMobiles = (& $all 'otherMobile'); fax = (& $get 'facsimileTelephoneNumber'); otherFaxes = (& $all 'otherFacsimileTelephoneNumber')
            ipPhone = (& $get 'ipPhone'); otherIpPhones = (& $all 'otherIpPhone'); notes = (& $get 'info')
            directReports = (& $all 'directReports')
            profilePath = (& $get 'profilePath'); logonScript = (& $get 'scriptPath'); homeDirectory = (& $get 'homeDirectory'); homeDrive = (& $get 'homeDrive')
            workstations = (& $get 'userWorkstations')
            badPasswordCount = 0; logonCount = 0
            dialin = (& $get 'msNPAllowDialin'); callingStation = (& $all 'msNPCallingStationID'); callback = (& $get 'msRADIUSCallbackNumber'); serviceType = (& $get 'msRADIUSServiceType')
            employeeId = (& $get 'employeeID'); employeeNumber = (& $get 'employeeNumber'); employeeType = (& $get 'employeeType')
            usnCreated = (& $get 'uSNCreated'); usnChanged = (& $get 'uSNChanged'); alias = (& $get 'mailNickname')
            proxyAddresses = (& $all 'proxyAddresses'); spns = (& $all 'servicePrincipalName')
        }
        try { $o.badPasswordCount = [int]$p['badPwdCount'][0] } catch { }
        try { $o.logonCount = [int]$p['logonCount'][0] } catch { }
        $o.framedIp = ''
        try { if ($p['msRADIUSFramedIPAddress'].Count) { $ipv = [long]$p['msRADIUSFramedIPAddress'][0]; if ($ipv -lt 0) { $ipv += 4294967296 }; $o.framedIp = ('{0}.{1}.{2}.{3}' -f (($ipv -shr 24) -band 255), (($ipv -shr 16) -band 255), (($ipv -shr 8) -band 255), ($ipv -band 255)) } } catch { }
        # Logon hours: 21 bytes, one bit per hour from Sunday 00:00 UTC.
        $o.logonHours = ''
        try { $lh = [byte[]]$p['logonHours'][0]; if ($lh -and $lh.Length -eq 21) { $o.logonHours = (($lh | ForEach-Object { $_.ToString('x2') }) -join '') } } catch { }
        foreach ($pair in @(@('lastLogon', 'lastLogonTimestamp'), @('passwordSet', 'pwdLastSet'), @('lockedAt', 'lockoutTime'), @('badPasswordAt', 'badPasswordTime'))) {
            $o[$pair[0]] = ''
            try { $o[$pair[0]] = Get-FileTimeIso ($entry.ConvertLargeIntegerToInt64($p[$pair[1]][0])) } catch { }
        }
        # pwdLastSet 0 means the user must change the password at the next sign-in.
        $o.mustChangePassword = $false
        try { $o.mustChangePassword = ($entry.ConvertLargeIntegerToInt64($p['pwdLastSet'][0]) -eq 0) } catch { }
        # accountExpires 0 or the largest value means never.
        $o.accountExpires = ''
        try { $o.accountExpires = Get-FileTimeIso ($entry.ConvertLargeIntegerToInt64($p['accountExpires'][0])) } catch { }
        # Constructed attributes, read one at a time because a domain
        # controller older than Windows Server 2008 does not know them.
        $o.passwordExpires = ''; $o.passwordExpired = $false
        try {
            $entry.RefreshCache(@('msDS-UserPasswordExpiryTimeComputed'))
            $n = $entry.ConvertLargeIntegerToInt64($entry.Properties['msDS-UserPasswordExpiryTimeComputed'][0])
            if ($n -gt 0 -and $n -lt 2650467743999999999) { $t = [DateTime]::FromFileTimeUtc($n); $o.passwordExpires = $t.ToString('o'); $o.passwordExpired = ($t -lt [DateTime]::UtcNow) }
        } catch { }
        $o.canonicalName = ''
        try { $entry.RefreshCache(@('canonicalName')); $o.canonicalName = [string]$entry.Properties['canonicalName'][0] } catch { }
        if ($cls -eq 'group') { $o.scope = Get-GroupScope ([int]$p['groupType'][0]); $o.security = [bool]([int]$p['groupType'][0] -band 0x80000000) }
        try { $o.sid = (New-Object System.Security.Principal.SecurityIdentifier($p['objectSid'][0], 0)).Value } catch { }
        try { $o.guid = (New-Object System.Guid -ArgumentList (, [byte[]]$p['objectGUID'][0])).ToString() } catch { }
        # Primary group: the domain's SID plus primaryGroupID, found by SID.
        $o.primaryGroup = ''
        try {
            $rid = [int]$p['primaryGroupID'][0]
            if ($rid -gt 0 -and $o.sid) {
                $gsid = ($o.sid -replace '-\d+$', '') + '-' + $rid
                $ge = New-Entry ('LDAP://' + $server + '/<SID=' + $gsid + '>')
                try { $ge.RefreshCache(@('distinguishedName')); $o.primaryGroup = [string]$ge.Properties['distinguishedName'][0] } finally { $ge.Dispose() }
            }
        } catch { }
        # Managed by: the name, office and phones of the manager, as ADUC shows them.
        $o.managedByInfo = $null
        if ($o.managedBy) {
            try {
                $me = New-Entry ('LDAP://' + $server + '/' + $o.managedBy)
                try {
                    $me.RefreshCache(@('displayName', 'name', 'physicalDeliveryOfficeName', 'streetAddress', 'l', 'st', 'co', 'telephoneNumber', 'facsimileTelephoneNumber', 'mail', 'objectClass'))
                    $mp = $me.Properties
                    $mg = { param($n) $v = $mp[$n]; if ($v -and $v.Count) { [string]$v[0] } else { '' } }
                    $o.managedByInfo = @{ name = $(if (& $mg 'displayName') { & $mg 'displayName' } else { & $mg 'name' }); office = (& $mg 'physicalDeliveryOfficeName'); street = (& $mg 'streetAddress'); city = (& $mg 'l'); state = (& $mg 'st'); country = (& $mg 'co'); phone = (& $mg 'telephoneNumber'); fax = (& $mg 'facsimileTelephoneNumber'); mail = (& $mg 'mail') }
                } finally { $me.Dispose() }
            } catch { }
        }
        $o.gpLinks = @(); foreach ($l in (Get-GpLinks (& $get 'gPLink'))) { $o.gpLinks += @{ id = $l.id; order = $l.order; enforced = $l.enforced; disabled = $l.disabled } }
        $o.blocked = $false; try { $o.blocked = ([int]$p['gPOptions'][0] -eq 1) } catch { }
        return @{ object = $o }
    }
    finally { $entry.Dispose() }
}

try {
    switch ($Mode) {
        'AD' { $data = Read-AD }
        'Browse' { $data = Read-Browse }
        'Object' { $data = Read-Object }
        default { $data = Read-Exchange }
    }
    $inputs = $null
    Write-Result @{ ok = $true; data = $data; warnings = @($script:Warnings) }
    exit 0
}
catch {
    $inputs = $null
    Write-Log 'ERROR' $_.Exception.Message
    Write-Result @{ ok = $false; error = $_.Exception.Message; warnings = @($script:Warnings) }
    exit 3
}
