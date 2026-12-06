package main

// Active Directory and Exchange (AGENTS rule 174, 2026-12-05, owner: "add
// active directory and exchange/Exchange online configuration and discovery
// features"; "The app needs to continue to be fully functional on systems as
// old as Server 2012"). Discovery's Directory and Exchange tool reads three
// kinds of source, from the admin computer, and changes nothing:
//
//   - ad: a domain through LDAP (Read-Directory.ps1 -Mode AD)
//   - exchange: an on-premises Exchange organization through Exchange's own
//     PowerShell endpoint (Read-Directory.ps1 -Mode Exchange)
//   - online: a Microsoft 365 tenant through Microsoft Graph (directory_graph.go)
//
// Every read is kept as directory.json in <output folder>\Directory\<kind>_<name>
// (rule 163), the one it replaces moved to History (newest 20). The list of
// sources is Settings\directory-sources.json with names and user names only:
// passwords and tokens stay in this runner's memory until Forget or exit.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	dxKindAD       = "ad"
	dxKindExchange = "exchange"
	dxKindOnline   = "online"

	dxScriptName   = "Read-Directory.ps1"
	dxMaxSources   = 64
	dxHistoryKeep  = 20
	dxMessageLimit = 400
	dxStaleDays    = 90
)

var dxNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$`)

// ---------------------------------------------------------------- data ----

type dxDomainRef struct {
	Name    string `json:"name"`
	NetBIOS string `json:"netbios"`
	DN      string `json:"dn"`
}

type dxNeighbor struct {
	NC          string `json:"nc"`
	Partner     string `json:"partner"`
	LastSuccess string `json:"lastSuccess"`
	LastAttempt string `json:"lastAttempt"`
	Result      int    `json:"result"`
	Failures    int    `json:"failures"`
}

type dxDC struct {
	Name        string             `json:"name"`
	DNS         string             `json:"dns"`
	OS          string             `json:"os"`
	Version     string             `json:"version"`
	RODC        bool               `json:"rodc"`
	Site        string             `json:"site"`
	GC          bool               `json:"gc"`
	LastLogon   string             `json:"lastLogon"`
	Addresses   dxList[string]     `json:"addresses"`
	Reachable   bool               `json:"reachable"`
	Replication dxList[dxNeighbor] `json:"replication"`
	Error       string             `json:"error"`
}

type dxSite struct {
	Name    string         `json:"name"`
	Subnets dxList[string] `json:"subnets"`
	DCs     dxList[string] `json:"dcs"`
}

type dxSiteLink struct {
	Name     string         `json:"name"`
	Cost     int            `json:"cost"`
	Interval int            `json:"interval"`
	Sites    dxList[string] `json:"sites"`
}

type dxOU struct {
	DN      string           `json:"dn"`
	Name    string           `json:"name"`
	Links   int              `json:"links"`
	Blocked bool             `json:"blocked"`
	GPLinks dxList[dxGPLink] `json:"gpLinks"`
}

// dxGPLink is one Group Policy link of a domain, site or OU, in link order.
type dxGPLink struct {
	ID       string `json:"id"`
	Order    int    `json:"order"`
	Enforced bool   `json:"enforced"`
	Disabled bool   `json:"disabled"`
}

// dxLinkDetail is one place a GPO is linked.
type dxLinkDetail struct {
	Target   string `json:"target"`
	Label    string `json:"label"`
	Order    int    `json:"order"`
	Enforced bool   `json:"enforced"`
	Disabled bool   `json:"disabled"`
}

type dxGPO struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Created string `json:"created"`
	Changed string `json:"changed"`
	Flags   int    `json:"flags"`
	Version int    `json:"version"`
	WMI     bool   `json:"wmi"`
	// Hidden marks a policy its links or its SYSVOL folder name, whose
	// object the reading account may not read (its name is then
	// "Policy {GUID} (not readable)"); a deleted policy's leftover link or
	// folder shows the same way.
	Hidden      bool                 `json:"hidden,omitempty"`
	Links       dxList[string]       `json:"links"`
	LinkDetails dxList[dxLinkDetail] `json:"linkDetails"`
}

type dxTrust struct {
	Name       string `json:"name"`
	Direction  int    `json:"direction"`
	Type       int    `json:"type"`
	Attributes int    `json:"attributes"`
	Changed    string `json:"changed"`
}

type dxZone struct {
	Name      string `json:"name"`
	Partition string `json:"partition"`
	Reverse   bool   `json:"reverse"`
	Changed   string `json:"changed"`
}

type dxAdmin struct {
	Group       string `json:"group"`
	Account     string `json:"account"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	LastLogon   string `json:"lastLogon"`
	PasswordSet string `json:"passwordSet"`
}

type dxPasswordPolicy struct {
	MinLength        int  `json:"minLength"`
	MaxAgeDays       int  `json:"maxAgeDays"`
	History          int  `json:"history"`
	Complexity       bool `json:"complexity"`
	LockoutThreshold int  `json:"lockoutThreshold"`
	LockoutMinutes   int  `json:"lockoutMinutes"`
}

type dxUserCounts struct {
	Total                int `json:"total"`
	Enabled              int `json:"enabled"`
	Disabled             int `json:"disabled"`
	Stale                int `json:"stale"`
	NeverSignedIn        int `json:"neverSignedIn"`
	PasswordNeverExpires int `json:"passwordNeverExpires"`
	Locked               int `json:"locked"`
}

type dxComputerCounts struct {
	Total   int            `json:"total"`
	Enabled int            `json:"enabled"`
	Servers int            `json:"servers"`
	Stale   int            `json:"stale"`
	ByOS    map[string]int `json:"byOs"`
}

type dxStaleAccount struct {
	Account   string `json:"account,omitempty"`
	Name      string `json:"name"`
	OS        string `json:"os,omitempty"`
	LastLogon string `json:"lastLogon"`
}

type dxExchangeServerAD struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Roles   int    `json:"roles"`
	FQDN    string `json:"fqdn"`
}

type dxAD struct {
	Server              string                     `json:"server"`
	ReadFrom            string                     `json:"readFrom"`
	ReadAs              string                     `json:"readAs"`
	Forest              string                     `json:"forest"`
	Domain              string                     `json:"domain"`
	NetBIOS             string                     `json:"netbios"`
	DomainDN            string                     `json:"domainDn"`
	DomainLinks         dxList[dxGPLink]           `json:"domainLinks"`
	DomainBlocked       bool                       `json:"domainBlocked"`
	DomainSID           string                     `json:"domainSid"`
	ForestLevel         int                        `json:"forestLevel"`
	DomainLevel         int                        `json:"domainLevel"`
	SchemaVersion       int                        `json:"schemaVersion"`
	ExchangeSchema      int                        `json:"exchangeSchema"`
	RecycleBin          bool                       `json:"recycleBin"`
	SYSVOL              string                     `json:"sysvol"`
	Domains             dxList[dxDomainRef]        `json:"domains"`
	FSMO                map[string]string          `json:"fsmo"`
	PasswordPolicy      dxPasswordPolicy           `json:"passwordPolicy"`
	FineGrainedPolicies int                        `json:"fineGrainedPolicies"`
	MachineAccountQuota int                        `json:"machineAccountQuota"`
	DCs                 dxList[dxDC]               `json:"dcs"`
	Sites               dxList[dxSite]             `json:"sites"`
	SiteLinks           dxList[dxSiteLink]         `json:"siteLinks"`
	OUCount             int                        `json:"ouCount"`
	OUs                 dxList[dxOU]               `json:"ous"`
	GPOs                dxList[dxGPO]              `json:"gpos"`
	GPOsHidden          int                        `json:"gposHidden"`
	GPOCheck            bool                       `json:"gpoCheck"`
	GPOFoldersRead      bool                       `json:"gpoFoldersRead"`
	GPOFolders          int                        `json:"gpoFolders"`
	Trusts              dxList[dxTrust]            `json:"trusts"`
	DNSZones            dxList[dxZone]             `json:"dnsZones"`
	DHCPServers         dxList[string]             `json:"dhcpServers"`
	Admins              dxList[dxAdmin]            `json:"admins"`
	KrbtgtPasswordSet   string                     `json:"krbtgtPasswordSet"`
	Users               dxUserCounts               `json:"users"`
	StaleUsers          dxList[dxStaleAccount]     `json:"staleUsers"`
	Computers           dxComputerCounts           `json:"computers"`
	StaleComputers      dxList[dxStaleAccount]     `json:"staleComputers"`
	ExchangeOrg         string                     `json:"exchangeOrg"`
	ExchangeServers     dxList[dxExchangeServerAD] `json:"exchangeServers"`
}

type dxExServer struct {
	Name    string `json:"name"`
	FQDN    string `json:"fqdn"`
	Edition string `json:"edition"`
	Version string `json:"version"`
	Roles   string `json:"roles"`
	Site    string `json:"site"`
}

type dxDatabase struct {
	Name                  string `json:"name"`
	Server                string `json:"server"`
	Mounted               bool   `json:"mounted"`
	SizeBytes             int64  `json:"sizeBytes"`
	WhitespaceBytes       int64  `json:"whitespaceBytes"`
	EdbPath               string `json:"edbPath"`
	LogPath               string `json:"logPath"`
	LastFullBackup        string `json:"lastFullBackup"`
	LastIncrementalBackup string `json:"lastIncrementalBackup"`
	CircularLogging       bool   `json:"circularLogging"`
	DAG                   string `json:"dag"`
	Mailboxes             int    `json:"mailboxes"`
	UsedBytes             int64  `json:"usedBytes"`
}

type dxDAG struct {
	Name    string         `json:"name"`
	Servers dxList[string] `json:"servers"`
	Witness string         `json:"witness"`
}

type dxMailbox struct {
	Name      string `json:"name"`
	Primary   string `json:"primary"`
	Type      string `json:"type"`
	Bytes     int64  `json:"bytes"`
	Items     int64  `json:"items"`
	LastLogon string `json:"lastLogon"`
	Database  string `json:"database"`
	Archive   bool   `json:"archive"`
}

type dxSendConnector struct {
	Name          string         `json:"name"`
	AddressSpaces dxList[string] `json:"addressSpaces"`
	SmartHosts    dxList[string] `json:"smartHosts"`
	Enabled       bool           `json:"enabled"`
	Sources       dxList[string] `json:"sources"`
	TLS           bool           `json:"tls"`
}

type dxReceiveConnector struct {
	Name         string         `json:"name"`
	Server       string         `json:"server"`
	Bindings     dxList[string] `json:"bindings"`
	RemoteRanges dxList[string] `json:"remoteRanges"`
	Auth         string         `json:"auth"`
	Permissions  string         `json:"permissions"`
	Enabled      bool           `json:"enabled"`
	Role         string         `json:"role"`
}

type dxCertificate struct {
	Server     string         `json:"server"`
	Subject    string         `json:"subject"`
	Thumbprint string         `json:"thumbprint"`
	NotAfter   string         `json:"notAfter"`
	Services   string         `json:"services"`
	SelfSigned bool           `json:"selfSigned"`
	Domains    dxList[string] `json:"domains"`
}

type dxURL struct {
	Kind     string `json:"kind"`
	Server   string `json:"server"`
	Internal string `json:"internal"`
	External string `json:"external"`
}

type dxAccepted struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Default bool   `json:"default"`
}

type dxHybrid struct {
	Domains             dxList[string] `json:"domains"`
	Features            dxList[string] `json:"features"`
	OnPremisesSmartHost string         `json:"onPremisesSmartHost"`
}

type dxExchange struct {
	Server            string                     `json:"server"`
	ReadAs            string                     `json:"readAs"`
	Organization      string                     `json:"organization"`
	Servers           dxList[dxExServer]         `json:"servers"`
	Databases         dxList[dxDatabase]         `json:"databases"`
	DAGs              dxList[dxDAG]              `json:"dags"`
	MailboxCount      int                        `json:"mailboxCount"`
	MailboxLimitHit   bool                       `json:"mailboxLimitHit"`
	MailboxTypes      map[string]int             `json:"mailboxTypes"`
	MailboxBytes      int64                      `json:"mailboxBytes"`
	Mailboxes         dxList[dxMailbox]          `json:"mailboxes"`
	SendConnectors    dxList[dxSendConnector]    `json:"sendConnectors"`
	ReceiveConnectors dxList[dxReceiveConnector] `json:"receiveConnectors"`
	Certificates      dxList[dxCertificate]      `json:"certificates"`
	URLs              dxList[dxURL]              `json:"urls"`
	AcceptedDomains   dxList[dxAccepted]         `json:"acceptedDomains"`
	Hybrid            *dxHybrid                  `json:"hybrid"`
}

type dxFinding struct {
	Severity string `json:"severity"` // bad, warn, info
	Area     string `json:"area"`
	Say      string `json:"say"`
	Do       string `json:"do,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Fix      string `json:"fix,omitempty"`
}

// dxResult is one saved read.
type dxResult struct {
	Schema   int         `json:"schema"`
	Kind     string      `json:"kind"`
	Name     string      `json:"name"`
	ReadAt   time.Time   `json:"readAt"`
	ReadAs   string      `json:"readAs"`
	AD       *dxAD       `json:"ad,omitempty"`
	Exchange *dxExchange `json:"exchange,omitempty"`
	Online   *dxTenant   `json:"online,omitempty"`
	Warnings []string    `json:"warnings"`
	Findings []dxFinding `json:"findings"`
}

// ------------------------------------------------------------ helpers ----

func dxKindName(kind string) string {
	switch kind {
	case dxKindAD:
		return "Active Directory"
	case dxKindExchange:
		return "Exchange Server"
	case dxKindOnline:
		return "Exchange Online"
	}
	return kind
}

func dxCleanName(kind, name string) (string, error) {
	name = strings.TrimSpace(name)
	switch kind {
	case dxKindAD:
		if name == "" {
			return "", nil // this computer's domain
		}
		if kerberosIsAddress(name) {
			return "", errors.New("Type the domain's name (example.com) or a domain controller's DNS name, not an address: Windows signs in to an address with NTLM, which endpoint protection reports as lateral movement.")
		}
	case dxKindExchange:
		if name == "" {
			return "", errors.New("Type the name of an Exchange server.")
		}
		if net4Pattern.MatchString(name) {
			return "", errors.New("Exchange signs in with Kerberos, which needs the server's name. Type its DNS name, not its address.")
		}
	case dxKindOnline:
		if name == "" {
			return "organizations", nil // the tenant of the account that signs in
		}
		if !dxTenantPattern.MatchString(name) {
			return "", errors.New("Type the tenant's domain (contoso.onmicrosoft.com) or its tenant ID, or leave it empty.")
		}
		return strings.ToLower(name), nil
	default:
		return "", errors.New("That kind of source is not known.")
	}
	if !dxNamePattern.MatchString(name) {
		return "", errors.New("Type a DNS name such as corp.example.com or exch01.corp.example.com.")
	}
	return strings.ToLower(name), nil
}

var net4Pattern = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
var dxTenantPattern = regexp.MustCompile(`^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[A-Za-z0-9][A-Za-z0-9.\-]{0,252}|organizations)$`)

func dxSafeFolderName(s string) string {
	b := strings.Builder{}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	out := b.String()
	if out == "" {
		out = "this-domain"
	}
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func dxFolderFor(root, kind, name string) string {
	prefix := map[string]string{dxKindAD: "AD", dxKindExchange: "Exchange", dxKindOnline: "ExchangeOnline"}[kind]
	return filepath.Join(root, "Directory", prefix+"_"+dxSafeFolderName(name))
}

func dxCut(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > dxMessageLimit {
		return text[:dxMessageLimit] + "…"
	}
	return text
}

func dxParseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04:05.0000000"} {
		if t, err := time.Parse(layout, s); err == nil {
			if t.Year() <= 1601 {
				return time.Time{}, false
			}
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// dxLevelName turns a functional level number into its Windows Server name.
func dxLevelName(level int) string {
	switch level {
	case 0:
		return "Windows 2000"
	case 1:
		return "Windows Server 2003 interim"
	case 2:
		return "Windows Server 2003"
	case 3:
		return "Windows Server 2008"
	case 4:
		return "Windows Server 2008 R2"
	case 5:
		return "Windows Server 2012"
	case 6:
		return "Windows Server 2012 R2"
	case 7:
		return "Windows Server 2016"
	case 10:
		return "Windows Server 2025"
	}
	return "Level " + strconv.Itoa(level)
}

// dxSchemaName turns the AD schema objectVersion into the Windows Server
// release that brought it.
func dxSchemaName(v int) string {
	names := map[int]string{13: "Windows 2000", 30: "Windows Server 2003", 31: "Windows Server 2003 R2", 44: "Windows Server 2008", 47: "Windows Server 2008 R2", 56: "Windows Server 2012", 69: "Windows Server 2012 R2", 87: "Windows Server 2016", 88: "Windows Server 2019 or 2022", 91: "Windows Server 2025"}
	if n, ok := names[v]; ok {
		return n + " (" + strconv.Itoa(v) + ")"
	}
	if v == 0 {
		return "Not read"
	}
	return strconv.Itoa(v)
}

// dxExchangeVersion names an Exchange release from AdminDisplayVersion
// ("Version 15.2 (Build 1544.4)") or the AD serialNumber, and says whether
// Microsoft still supports it.
func dxExchangeVersion(text string) (name string, supported bool) {
	m := regexp.MustCompile(`(\d+)\.(\d+)\s*\(Build\s*(\d+)`).FindStringSubmatch(text)
	if m == nil {
		m = regexp.MustCompile(`(\d+)\.(\d+)`).FindStringSubmatch(text)
	}
	if m == nil {
		return text, true
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	build := 0
	if len(m) > 3 {
		build, _ = strconv.Atoi(m[3])
	}
	switch {
	case major < 14:
		return "Exchange 2007 or older", false
	case major == 14:
		return "Exchange 2010", false
	case major == 15 && minor == 0:
		return "Exchange 2013", false
	case major == 15 && minor == 1:
		return "Exchange 2016", false
	case major == 15 && minor == 2 && build >= 2562:
		return "Exchange Server Subscription Edition", true
	case major == 15 && minor == 2:
		return "Exchange 2019", false
	}
	return text, true
}

func dxBytes(n int64) string {
	if n < 0 {
		return "Not read"
	}
	return formatBytesShort(n)
}

func formatBytesShort(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return strconv.FormatInt(n, 10) + " B"
	}
	return strconv.FormatFloat(f, 'f', 1, 64) + " " + units[i]
}

// ----------------------------------------------------------- findings ----

func dxFindings(r dxResult, now time.Time) []dxFinding {
	var out []dxFinding
	add := func(sev, area, say, do, evidence string) {
		out = append(out, dxFinding{Severity: sev, Area: area, Say: say, Do: do, Evidence: dxCut(evidence)})
	}
	if ad := r.AD; ad != nil {
		if ad.DomainLevel > 0 && ad.DomainLevel < 6 {
			add("warn", "Domain", "The domain functional level is "+dxLevelName(ad.DomainLevel)+".", "Raise it once every domain controller runs a newer Windows Server; Windows Server 2025 domain controllers need 2016.", "")
		}
		if ad.ForestLevel > 0 && ad.ForestLevel < 6 {
			add("warn", "Forest", "The forest functional level is "+dxLevelName(ad.ForestLevel)+".", "Raise it after the domain levels.", "")
		}
		if !ad.RecycleBin {
			if ad.ForestLevel >= 4 {
				add("warn", "Forest", "The Active Directory Recycle Bin is off, so deleted objects can only come back from a backup.", "Turn it on with Turn on the Recycle Bin (it cannot be turned off again).", "")
				out[len(out)-1].Fix = dxFixRecycleBin
			} else {
				add("warn", "Forest", "The Active Directory Recycle Bin is off, so deleted objects can only come back from a backup.", "Raise the forest functional level to Windows Server 2008 R2 or later, then turn it on (it cannot be turned off again).", "")
			}
		}
		if ad.SYSVOL == "FRS" {
			add("bad", "Domain", "SYSVOL still replicates with FRS, which Windows Server 2019 and later domain controllers cannot use.", "Migrate SYSVOL to DFSR with dfsrmig before adding a newer domain controller.", "")
		}
		dcNames := map[string]bool{}
		writable := 0
		gcs := 0
		for _, dc := range ad.DCs {
			dcNames[strings.ToUpper(dc.Name)] = true
			if !dc.RODC {
				writable++
			}
			if dc.GC {
				gcs++
			}
		}
		for role, owner := range ad.FSMO {
			o := strings.ToUpper(owner)
			if strings.Contains(o, "\\0ADEL") || strings.Contains(o, "DEL:") {
				add("bad", "Roles", "The "+dxFSMOName(role)+" role is held by a deleted domain controller.", "Seize the role onto a working domain controller.", owner)
			} else if owner != "" && len(dcNames) > 0 && !dcNames[o] {
				add("warn", "Roles", "The "+dxFSMOName(role)+" role is held by "+owner+", which was not found among the domain controllers of this domain.", "Check it in another domain of the forest, or move the role.", "")
			}
		}
		if writable == 1 {
			add("warn", "Domain controllers", "The domain has only one writable domain controller.", "Add a second domain controller so the domain survives the loss of one server.", "")
		}
		if len(ad.DCs) > 0 && gcs <= 1 {
			if dc := dxGCCandidate(ad); dc != "" {
				add("info", "Domain controllers", "Only one domain controller is a global catalog.", "Make "+dc+" a global catalog.", "")
				out[len(out)-1].Fix = dxFixGC + ":" + dc
			} else {
				add("info", "Domain controllers", "Only one domain controller is a global catalog.", "Make a second domain controller a global catalog.", "")
			}
		}
		for _, dc := range ad.DCs {
			if dc.Error != "" {
				add("bad", "Domain controllers", dc.Name+" could not be read from this computer.", "Check it is running and that TCP 389 is open from this computer.", dc.Error)
				continue
			}
			if strings.Contains(dc.OS, "2003") || strings.Contains(dc.OS, "2008") {
				add("warn", "Domain controllers", dc.Name+" runs "+dc.OS+", which Microsoft no longer supports.", "Replace it with a domain controller on a supported Windows Server.", "")
			}
			for _, n := range dc.Replication {
				ok, okSeen := dxParseTime(n.LastSuccess)
				if n.Result != 0 || n.Failures > 0 {
					add("bad", "Replication", dc.Name+" fails to replicate "+dxNCName(n.NC, ad)+" from "+n.Partner+" (error "+strconv.Itoa(n.Result)+", "+strconv.Itoa(n.Failures)+" failures in a row).", "Run repadmin /showrepl "+dc.Name+" and fix the error it names.", dxReplErrorText(n.Result))
				} else if okSeen && now.Sub(ok) > 24*time.Hour {
					add("warn", "Replication", dc.Name+" last replicated "+dxNCName(n.NC, ad)+" from "+n.Partner+" "+dxAgo(now.Sub(ok))+".", "Check the partner is running and the site link schedule.", "")
				}
			}
		}
		if ad.Users.Stale > 0 {
			add("info", "Accounts", strconv.Itoa(ad.Users.Stale)+" enabled user accounts have not signed in for "+strconv.Itoa(dxStaleDays)+" days.", "Review them and disable those no longer used.", "")
			if len(ad.StaleUsers) > 0 {
				out[len(out)-1].Fix = dxFixDisableUsers
			}
		}
		if ad.Computers.Stale > 0 {
			add("info", "Accounts", strconv.Itoa(ad.Computers.Stale)+" enabled computer accounts have not signed in for "+strconv.Itoa(dxStaleDays)+" days.", "Review them and disable those no longer in use.", "")
			if len(ad.StaleComputers) > 0 {
				out[len(out)-1].Fix = dxFixDisableComputers
			}
		}
		p := ad.PasswordPolicy
		if p.MinLength > 0 && p.MinLength < 8 || p.MinLength == 0 && ad.DomainDN != "" {
			add("warn", "Security", "The domain password policy allows passwords shorter than 8 characters ("+strconv.Itoa(p.MinLength)+").", "Set a minimum length of at least 12 in the Default Domain Policy.", "")
		}
		if p.LockoutThreshold == 0 && ad.DomainDN != "" {
			add("info", "Security", "Accounts are never locked out after wrong passwords.", "Set an account lockout threshold in the Default Domain Policy.", "")
		}
		if t, ok := dxParseTime(ad.KrbtgtPasswordSet); ok && now.Sub(t) > 180*24*time.Hour {
			add("warn", "Security", "The krbtgt account's password was last changed "+dxAgo(now.Sub(t))+".", "Reset it twice, some hours apart, with Microsoft's krbtgt reset procedure.", "")
		}
		admins := map[string]bool{}
		for _, a := range ad.Admins {
			if a.Group == "Domain Admins" && a.Enabled {
				admins[strings.ToLower(a.Account)] = true
			}
		}
		if len(admins) > 10 {
			add("warn", "Security", strconv.Itoa(len(admins))+" enabled accounts are Domain Admins.", "Keep that group to the few people who need it.", "")
		}
		unlinked := 0
		for _, g := range ad.GPOs {
			if len(g.Links) == 0 && !g.Hidden {
				unlinked++
			}
		}
		if ad.GPOsHidden > 0 {
			add("warn", "Group Policy", strconv.Itoa(ad.GPOsHidden)+" Group Policy objects are linked or have a SYSVOL folder but could not be read with "+dxOr(ad.ReadAs, "this account")+": their permissions hide them from it, or they were deleted and left a link or folder behind.", "Read again with a Domain Admin account, or give this account Read on those policies in Group Policy Management (Delegation tab). Any still listed after that are leftovers to remove.", "")
		} else if ad.GPOCheck && !ad.GPOFoldersRead {
			add("info", "Group Policy", "The policy folders in SYSVOL could not be listed, so a policy hidden from this account and linked nowhere would not be counted.", "Read again with a Domain Admin account to be sure every policy is listed.", "")
		}
		if unlinked > 0 {
			add("info", "Group Policy", strconv.Itoa(unlinked)+" Group Policy objects are not linked anywhere.", "Review and remove the ones no longer needed.", "")
		}
		for _, s := range ad.Sites {
			if s.Name != "" && len(s.Subnets) == 0 && len(ad.Sites) > 1 {
				add("info", "Sites", "Site "+s.Name+" has no subnets, so no computer is placed in it.", "Add its subnets in Active Directory Sites and Services.", "")
			}
		}
		for _, x := range ad.ExchangeServers {
			if name, ok := dxExchangeVersion(x.Version); !ok {
				add("warn", "Exchange", "Exchange server "+x.Name+" runs "+name+", which Microsoft no longer supports.", "Plan its move to Exchange Server Subscription Edition or Exchange Online.", x.Version)
			}
		}
	}
	if ex := r.Exchange; ex != nil {
		for _, s := range ex.Servers {
			if name, ok := dxExchangeVersion(s.Version); !ok {
				add("warn", "Servers", s.Name+" runs "+name+", which Microsoft no longer supports.", "Plan its move to Exchange Server Subscription Edition or Exchange Online.", s.Version)
			}
		}
		for _, d := range ex.Databases {
			if !d.Mounted {
				add("bad", "Databases", "Database "+d.Name+" is not mounted, so its mailboxes cannot be used.", "Mount it with Mount "+d.Name+"; if Exchange refuses, the Application log says why it dismounted.", "")
				out[len(out)-1].Fix = dxFixMountDB + ":" + d.Name
				continue
			}
			last, ok := dxParseTime(d.LastFullBackup)
			if inc, ok2 := dxParseTime(d.LastIncrementalBackup); ok2 && (!ok || inc.After(last)) {
				last, ok = inc, true
			}
			if !d.CircularLogging && (!ok || now.Sub(last) > 7*24*time.Hour) {
				when := "has never been backed up"
				if ok {
					when = "was last backed up " + dxAgo(now.Sub(last))
				}
				add("bad", "Databases", "Database "+d.Name+" "+when+", so its transaction logs keep growing.", "Back it up with an Exchange-aware backup, which also truncates the logs.", "")
			}
		}
		for _, c := range ex.Certificates {
			t, ok := dxParseTime(c.NotAfter)
			if !ok || c.Services == "" || c.Services == "None" {
				continue
			}
			if t.Before(now) {
				add("bad", "Certificates", "The certificate "+dxCertName(c)+" on "+c.Server+" expired "+dxAgo(now.Sub(t))+" and is used for "+c.Services+".", "Renew it and assign the new one to the same services.", c.Thumbprint)
			} else if t.Sub(now) < 30*24*time.Hour {
				add("warn", "Certificates", "The certificate "+dxCertName(c)+" on "+c.Server+" expires "+dxIn(t.Sub(now))+".", "Renew it before then.", c.Thumbprint)
			}
		}
		if ex.MailboxLimitHit {
			add("info", "Mailboxes", "Only the first "+strconv.Itoa(ex.MailboxCount)+" mailboxes were counted.", "", "")
		}
	}
	if t := r.Online; t != nil {
		out = append(out, dxTenantFindings(t, now)...)
	}
	for _, w := range r.Warnings {
		add("info", "Read", w, "", "")
	}
	rank := map[string]int{"bad": 0, "warn": 1, "info": 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Severity] < rank[out[j].Severity] })
	return out
}

func dxFSMOName(role string) string {
	return map[string]string{"pdc": "PDC emulator", "rid": "RID master", "infrastructure": "infrastructure master", "domainNaming": "domain naming master", "schema": "schema master"}[role]
}

func dxNCName(nc string, ad *dxAD) string {
	l := strings.ToLower(nc)
	switch {
	case strings.HasPrefix(l, "cn=schema,"):
		return "the schema"
	case strings.HasPrefix(l, "cn=configuration,"):
		return "the configuration"
	case strings.HasPrefix(l, "dc=domaindnszones,"), strings.HasPrefix(l, "dc=forestdnszones,"):
		return "DNS zones"
	}
	if ad != nil && strings.EqualFold(nc, ad.DomainDN) {
		return "the domain"
	}
	return nc
}

func dxReplErrorText(code int) string {
	m := map[int]string{1722: "The RPC server is unavailable.", 1256: "The remote system is not available.", 8524: "The DSA operation is unable to proceed because of a DNS lookup failure.", 8453: "Replication access was denied.", 1908: "Could not find the domain controller for this domain.", 8606: "Insufficient attributes were given to create an object (lingering objects).", 8614: "The directory service cannot replicate with this server because the time since the last replication exceeds the tombstone lifetime.", 5: "Access is denied.", 1396: "Logon failure: the target account name is incorrect.", 8456: "The source server is currently rejecting replication requests.", 8457: "The destination server is currently rejecting replication requests."}
	if t, ok := m[code]; ok {
		return t
	}
	if code == 0 {
		return ""
	}
	return "Windows error " + strconv.Itoa(code) + "."
}

func dxCertName(c dxCertificate) string {
	s := c.Subject
	if i := strings.Index(strings.ToUpper(s), "CN="); i >= 0 {
		s = s[i+3:]
		if j := strings.Index(s, ","); j >= 0 {
			s = s[:j]
		}
	}
	if s == "" {
		s = c.Thumbprint
	}
	return s
}

func dxAgo(d time.Duration) string {
	days := int(d.Hours() / 24)
	switch {
	case days >= 365:
		return strconv.Itoa(days/365) + " years ago"
	case days >= 2:
		return strconv.Itoa(days) + " days ago"
	case d >= time.Hour:
		return strconv.Itoa(int(d.Hours())) + " hours ago"
	}
	return "less than an hour ago"
}

func dxIn(d time.Duration) string {
	days := int(d.Hours() / 24)
	if days >= 2 {
		return "in " + strconv.Itoa(days) + " days"
	}
	return "within 2 days"
}

// --------------------------------------------------------------- runner ----

type dxSource struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Name     string    `json:"name"`
	User     string    `json:"user,omitempty"`
	ClientID string    `json:"clientId,omitempty"`
	Added    time.Time `json:"added"`
	LastRead time.Time `json:"lastRead,omitempty"`
	State    string    `json:"state"` // new, reading, done, failed, stopped, signin
	Message  string    `json:"message,omitempty"`
	Folder   string    `json:"folder,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	Bad      int       `json:"bad"`
	Warn     int       `json:"warn"`
	Title    string    `json:"title,omitempty"`
	// A failed read says what to do, the fix the page offers (account, read)
	// and a few words for the list, beside the full text under Details.
	Do      string `json:"do,omitempty"`
	FixAct  string `json:"fixAction,omitempty"`
	Short   string `json:"short,omitempty"`
	Details string `json:"details,omitempty"`
}

type dxSourceView struct {
	dxSource
	KindName    string    `json:"kindName"`
	Step        string    `json:"step,omitempty"`
	Percent     int       `json:"percent"`
	StartedAt   time.Time `json:"startedAt,omitempty"`
	HasPassword bool      `json:"hasPassword"`
	SignedIn    bool      `json:"signedIn,omitempty"`
	SignInURL   string    `json:"signInUrl,omitempty"`
}

type dxView struct {
	Sources []dxSourceView `json:"sources"`
	Serial  int            `json:"serial"`
}

// dxExec runs the PowerShell reads (Windows) or a fake (tests).
type dxExec interface {
	Read(ctx context.Context, kind, name, user, password string, line func(string)) (json.RawMessage, []string, error)
	// Fix plans (apply false, changing nothing) or applies a change; apply
	// carries the previewed change list, and the script changes nothing when
	// the list it finds now differs.
	Fix(ctx context.Context, kind, name, user, password string, req dxFixRequest, apply bool, expect []dxChange, line func(string)) (dxFixReply, error)
	// Look reads one container's children ("Browse") or one object
	// ("Object") of a domain for the tree; it only reads.
	Look(ctx context.Context, mode, name, container, user, password string) (json.RawMessage, error)
}

type dxCred struct{ user, password string }

type dxRunning struct {
	cancel  context.CancelFunc
	step    string
	percent int
	started time.Time
	fixing  bool
}

type dxRunner struct {
	mu      sync.Mutex
	path    string
	root    func() string
	exec    dxExec
	graph   *dxGraph
	now     func() time.Time
	logf    func(string, ...any)
	sources []dxSource
	creds   map[string]dxCred
	running map[string]*dxRunning
	serial  int
	pending map[string]*dxPending
	fixNote map[string]string
	account func() string
	looks   map[string]dxLookCache
	// keep and drop pass a typed account on to rule 25's remembered
	// sign-ins (Windows wires them; nil keeps passwords in memory only).
	keep func(s dxSource, user, password string)
	drop func(s dxSource)
}

// dxRememberKey is a directory source's key in the remembered sign-ins.
func dxRememberKey(s dxSource) string {
	return "directory:" + s.Kind + ":" + strings.ToLower(strings.TrimSpace(s.Name))
}

// dxNeedPasswordError says a source's typed account has no password in
// memory (the application started again since it was typed).
type dxNeedPasswordError struct{ User string }

func (e *dxNeedPasswordError) Error() string {
	return "Type the password for " + e.User + " again: passwords are kept only while the application is open."
}

// RestorePasswords puts remembered passwords back for the sources that read
// with a typed account (once, as the application starts).
func (r *dxRunner) RestorePasswords(get func(s dxSource) (user, password string, ok bool)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.sources {
		if s.User == "" || s.Kind == dxKindOnline {
			continue
		}
		if c, ok := r.creds[s.ID]; ok && c.password != "" {
			continue
		}
		if u, p, ok := get(s); ok && p != "" && strings.EqualFold(u, s.User) {
			r.creds[s.ID] = dxCred{user: s.User, password: p}
		}
	}
}

// dropRefusedLocked forgets a password the domain refused, here and in the
// remembered sign-ins, so it is never tried again.
func (r *dxRunner) dropRefusedLocked(s dxSource, e dxReadError) {
	if s.User == "" || !strings.HasPrefix(e.Short, "Account refused") {
		return
	}
	delete(r.creds, s.ID)
	if r.drop != nil {
		r.drop(s)
	}
}

type dxStoreFile struct {
	Schema  int        `json:"schema"`
	Sources []dxSource `json:"sources"`
}

func newDXRunner(path string, root func() string, exec dxExec) *dxRunner {
	r := &dxRunner{path: path, root: root, exec: exec, now: time.Now, logf: func(string, ...any) {},
		creds: map[string]dxCred{}, running: map[string]*dxRunning{}}
	r.graph = newDXGraph()
	r.load()
	return r
}

func (r *dxRunner) load() {
	if r.path == "" {
		return
	}
	data, err := os.ReadFile(r.path)
	if err != nil || len(data) > 4<<20 {
		return
	}
	var file dxStoreFile
	if json.Unmarshal(data, &file) != nil || file.Schema != 1 {
		return
	}
	for _, s := range file.Sources {
		if s.ID == "" || len(r.sources) >= dxMaxSources {
			continue
		}
		if _, err := dxCleanName(s.Kind, s.Name); err != nil && !(s.Kind == dxKindAD && s.Name == "") {
			continue
		}
		if s.State == "reading" || s.State == "signin" {
			s.State, s.Message = "stopped", "The application closed before this read finished."
		}
		r.sources = append(r.sources, s)
	}
}

func (r *dxRunner) saveLocked() {
	r.serial++
	if r.path == "" {
		return
	}
	file := dxStoreFile{Schema: 1, Sources: r.sources}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(r.path), 0700)
	tmp := r.path + ".tmp"
	if os.WriteFile(tmp, data, 0600) == nil {
		_ = os.Rename(tmp, r.path)
	}
}

func (r *dxRunner) findLocked(id string) *dxSource {
	for i := range r.sources {
		if r.sources[i].ID == id {
			return &r.sources[i]
		}
	}
	return nil
}

// View lists the sources without any password or token.
func (r *dxRunner) View() dxView {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := dxView{Serial: r.serial, Sources: []dxSourceView{}}
	for _, s := range r.sources {
		sv := dxSourceView{dxSource: s, KindName: dxKindName(s.Kind)}
		if run := r.running[s.ID]; run != nil {
			sv.Step, sv.Percent, sv.StartedAt = run.step, run.percent, run.started
		}
		c, ok := r.creds[s.ID]
		sv.HasPassword = ok && c.password != ""
		if s.Kind == dxKindOnline && r.graph != nil {
			sv.SignedIn, sv.SignInURL = r.graph.status(s.ID)
		}
		v.Sources = append(v.Sources, sv)
	}
	return v
}

// Add records a source, or finds the one already listed under that name.
func (r *dxRunner) Add(kind, name, user, password, clientID string) (string, error) {
	clean, err := dxCleanName(kind, name)
	if err != nil {
		return "", err
	}
	if kind == dxKindOnline {
		if clientID = strings.TrimSpace(clientID); clientID != "" && !dxGUIDPattern.MatchString(clientID) {
			return "", errors.New("The application (client) ID must be a GUID such as 00000000-0000-0000-0000-000000000000, or empty.")
		}
		user, password = "", ""
	}
	user = strings.TrimSpace(user)
	if len(user) > 256 || len(password) > 1024 {
		return "", errors.New("The account name or password is too long.")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.sources {
		s := &r.sources[i]
		if s.Kind == kind && strings.EqualFold(s.Name, clean) {
			if kind == dxKindOnline {
				s.ClientID = clientID
			} else {
				r.setAccountLocked(s, user, password)
			}
			r.saveLocked()
			return s.ID, nil
		}
	}
	if len(r.sources) >= dxMaxSources {
		return "", fmt.Errorf("At most %d sources can be listed. Remove one first.", dxMaxSources)
	}
	id := alNewID()
	s := dxSource{ID: id, Kind: kind, Name: clean, ClientID: clientID, Added: r.now().UTC(), State: "new"}
	r.setAccountLocked(&s, user, password)
	r.sources = append(r.sources, s)
	r.saveLocked()
	return id, nil
}

var dxGUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (r *dxRunner) setAccountLocked(s *dxSource, user, password string) {
	r.forgetLooksLocked(s.ID)
	s.User = user
	if user == "" {
		delete(r.creds, s.ID)
		if r.drop != nil {
			r.drop(*s)
		}
		return
	}
	if password != "" {
		r.creds[s.ID] = dxCred{user: user, password: password}
		if r.keep != nil && s.Kind != dxKindOnline {
			r.keep(*s, user, password)
		}
	} else if c, ok := r.creds[s.ID]; ok && !strings.EqualFold(c.user, user) {
		delete(r.creds, s.ID)
	}
}

// SetAccount changes the account one source reads with ("" is this Windows
// account).
func (r *dxRunner) SetAccount(id, user, password string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.findLocked(id)
	if s == nil {
		return errors.New("That source is no longer listed.")
	}
	if s.Kind == dxKindOnline {
		return errors.New("Exchange Online signs in through Microsoft's sign-in page.")
	}
	r.setAccountLocked(s, strings.TrimSpace(user), password)
	r.saveLocked()
	return nil
}

// Remove forgets a source and its account. Its saved reads stay in the
// output folder.
func (r *dxRunner) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running[id] != nil {
		return errors.New("That source is being read. Stop it first.")
	}
	for i := range r.sources {
		if r.sources[i].ID == id {
			if r.drop != nil {
				r.drop(r.sources[i])
			}
			r.sources = append(r.sources[:i], r.sources[i+1:]...)
			delete(r.creds, id)
			r.forgetLooksLocked(id)
			if r.graph != nil {
				r.graph.forget(id)
			}
			r.saveLocked()
			return nil
		}
	}
	return errors.New("That source is no longer listed.")
}

// Stop ends a running read; nothing is saved from it.
func (r *dxRunner) Stop(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run := r.running[id]; run != nil {
		if run.fixing {
			// A change is never stopped part way.
			return false
		}
		run.cancel()
		return true
	}
	if r.graph != nil && r.graph.cancelSignIn(id) {
		if s := r.findLocked(id); s != nil {
			s.State, s.Message = "stopped", "The sign-in was stopped."
			r.saveLocked()
		}
		return true
	}
	return false
}

// Read starts reading one source in the background.
func (r *dxRunner) Read(id string) error {
	r.mu.Lock()
	s := r.findLocked(id)
	if s == nil {
		r.mu.Unlock()
		return errors.New("That source is no longer listed.")
	}
	if r.running[id] != nil {
		r.mu.Unlock()
		return errors.New("That source is already being read.")
	}
	if s.User != "" && s.Kind != dxKindOnline {
		if c, ok := r.creds[id]; !ok || c.password == "" {
			r.mu.Unlock()
			return &dxNeedPasswordError{User: s.User}
		}
	}
	if s.Kind == dxKindOnline {
		if ok, _ := r.graph.status(id); !ok {
			r.mu.Unlock()
			return errDXSignIn
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &dxRunning{cancel: cancel, step: "start", started: r.now().UTC()}
	r.running[id] = run
	src := *s
	s.State, s.Message = "reading", ""
	s.Do, s.FixAct, s.Short, s.Details = "", "", "", ""
	cred := r.creds[id]
	r.saveLocked()
	r.mu.Unlock()
	go r.readOne(ctx, src, cred, run)
	return nil
}

func (r *dxRunner) progress(run *dxRunning, step string, percent int) {
	r.mu.Lock()
	run.step = step
	if percent >= 0 && percent <= 100 {
		run.percent = percent
	}
	r.serial++
	r.mu.Unlock()
}

func (r *dxRunner) readOne(ctx context.Context, src dxSource, cred dxCred, run *dxRunning) {
	defer run.cancel()
	result := dxResult{Schema: 1, Kind: src.Kind, Name: src.Name, ReadAt: r.now().UTC()}
	var err error
	switch src.Kind {
	case dxKindOnline:
		var tenant *dxTenant
		tenant, err = r.graph.Read(ctx, src.ID, func(step string, pct int) { r.progress(run, step, pct) })
		if tenant != nil {
			result.Online, result.ReadAs = tenant, tenant.ReadAs
		}
	default:
		var raw json.RawMessage
		var warnings []string
		line := func(text string) {
			if strings.HasPrefix(text, "@@DX@@") {
				var p struct {
					Step    string `json:"step"`
					Percent int    `json:"percent"`
				}
				if json.Unmarshal([]byte(text[6:]), &p) == nil {
					r.progress(run, p.Step, p.Percent)
				}
			}
		}
		raw, warnings, err = r.exec.Read(ctx, src.Kind, src.Name, cred.user, cred.password, line)
		cred = dxCred{}
		result.Warnings = warnings
		if err == nil {
			if src.Kind == dxKindAD {
				var ad dxAD
				if e := json.Unmarshal(raw, &ad); e != nil {
					err = fmt.Errorf("the domain's answer could not be read: %v", e)
				} else {
					result.AD, result.ReadAs = &ad, ad.ReadAs
				}
			} else {
				var ex dxExchange
				if e := json.Unmarshal(raw, &ex); e != nil {
					err = fmt.Errorf("Exchange's answer could not be read: %v", e)
				} else {
					result.Exchange, result.ReadAs = &ex, ex.ReadAs
				}
			}
		}
	}
	if result.Warnings == nil {
		result.Warnings = []string{}
	}
	folder := ""
	if err == nil && ctx.Err() == nil {
		result.Findings = dxFindings(result, r.now())
		folder, err = r.save(result)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.running, src.ID)
	note := r.fixNote[src.ID]
	delete(r.fixNote, src.ID)
	s := r.findLocked(src.ID)
	if s == nil {
		return
	}
	switch {
	case ctx.Err() != nil && err == nil || errors.Is(err, context.Canceled):
		s.State, s.Message = "stopped", "The read was stopped. Nothing was saved from it."
		s.Do, s.FixAct, s.Short, s.Details = "", "", "", ""
	case err != nil:
		e := dxExplainReadError(s.Kind, dxDisplayName(*s), err.Error())
		r.dropRefusedLocked(*s, e)
		s.State, s.Message, s.Do, s.FixAct, s.Short, s.Details = "failed", e.Say, e.Do, e.Fix, e.Short, dxCut(e.Details)
		r.logf("Directory: %s %s could not be read: %s", dxKindName(s.Kind), dxDisplayName(*s), s.Message)
	default:
		s.State, s.Message = "done", note
		s.Do, s.FixAct, s.Short, s.Details = "", "", "", ""
		s.LastRead, s.Folder = result.ReadAt, folder
		s.Summary, s.Title = dxSummary(result), dxTitle(result)
		s.Bad, s.Warn = 0, 0
		for _, f := range result.Findings {
			switch f.Severity {
			case "bad":
				s.Bad++
			case "warn":
				s.Warn++
			}
		}
		r.logf("Directory: read %s %s (%s).", dxKindName(s.Kind), dxDisplayName(*s), s.Summary)
	}
	r.saveLocked()
}

func dxDisplayName(s dxSource) string {
	if s.Title != "" {
		return s.Title
	}
	if s.Name == "" {
		return "this computer's domain"
	}
	if s.Name == "organizations" {
		return "the tenant of the account that signs in"
	}
	return s.Name
}

// dxTitle is what the list shows as the source's name once read.
func dxTitle(r dxResult) string {
	switch {
	case r.AD != nil && r.AD.Domain != "":
		return r.AD.Domain
	case r.Exchange != nil && r.Exchange.Organization != "":
		return r.Exchange.Organization
	case r.Online != nil && r.Online.Name != "":
		return r.Online.Name
	}
	return r.Name
}

func dxSummary(r dxResult) string {
	switch {
	case r.AD != nil:
		ad := r.AD
		return fmt.Sprintf("%d domain controllers, %d users, %d computers", len(ad.DCs), ad.Users.Enabled, ad.Computers.Enabled)
	case r.Exchange != nil:
		ex := r.Exchange
		return fmt.Sprintf("%d servers, %d databases, %d mailboxes", len(ex.Servers), len(ex.Databases), ex.MailboxCount)
	case r.Online != nil:
		t := r.Online
		return fmt.Sprintf("%d users, %d licensed, %d mailboxes", t.UserCount, t.LicensedUsers, len(t.Mailboxes))
	}
	return ""
}

// save writes directory.json, moving the read it replaces to History.
func (r *dxRunner) save(result dxResult) (string, error) {
	root := ""
	if r.root != nil {
		root = r.root()
	}
	if root == "" {
		return "", errors.New("Choose the folder where reports are saved in Help > Settings first.")
	}
	folder := dxFolderFor(root, result.Kind, dxSafeName(result))
	if err := os.MkdirAll(folder, 0755); err != nil {
		return "", fmt.Errorf("The folder %s could not be made: %v", folder, err)
	}
	path := filepath.Join(folder, "directory.json")
	if old, err := os.Stat(path); err == nil && !old.IsDir() {
		history := filepath.Join(folder, "History")
		if os.MkdirAll(history, 0755) == nil {
			_ = os.Rename(path, filepath.Join(history, "directory-"+old.ModTime().UTC().Format("20060102-150405")+".json"))
			dxPruneHistory(history)
		}
	}
	data, err := json.MarshalIndent(result, "", " ")
	if err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return "", fmt.Errorf("The read could not be saved in %s: %v", folder, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return folder, nil
}

func dxSafeName(r dxResult) string {
	if r.Kind == dxKindAD && r.AD != nil && r.AD.Domain != "" {
		return r.AD.Domain
	}
	if r.Kind == dxKindOnline && r.Online != nil && r.Online.DefaultDomain != "" {
		return r.Online.DefaultDomain
	}
	if r.Name == "" {
		return "this-domain"
	}
	return r.Name
}

func dxPruneHistory(folder string) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "directory-") && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > dxHistoryKeep {
		_ = os.Remove(filepath.Join(folder, names[0]))
		names = names[1:]
	}
}

// Result reads a source's last saved read.
func (r *dxRunner) Result(id string) (dxResult, error) {
	r.mu.Lock()
	s := r.findLocked(id)
	var folder string
	if s != nil {
		folder = s.Folder
	}
	r.mu.Unlock()
	if s == nil {
		return dxResult{}, errors.New("That source is no longer listed.")
	}
	if folder == "" {
		return dxResult{}, errors.New("That source has not been read yet. Read it first.")
	}
	return dxLoadResult(filepath.Join(folder, "directory.json"))
}

func dxLoadResult(path string) (dxResult, error) {
	var res dxResult
	data, err := os.ReadFile(path)
	if err != nil {
		return res, fmt.Errorf("The saved read was not found in %s. It may have been moved or deleted; read the source again.", filepath.Dir(path))
	}
	if err := json.Unmarshal(data, &res); err != nil || res.Schema != 1 {
		return res, errors.New("The saved read could not be opened. Read the source again.")
	}
	return res, nil
}

// Results returns every source's last read, for reports.
func (r *dxRunner) Results() []dxResult {
	r.mu.Lock()
	var folders []string
	for _, s := range r.sources {
		if s.Folder != "" {
			folders = append(folders, s.Folder)
		}
	}
	r.mu.Unlock()
	var out []dxResult
	for _, f := range folders {
		if res, err := dxLoadResult(filepath.Join(f, "directory.json")); err == nil {
			out = append(out, res)
		}
	}
	return out
}

// Folder is where a source's reads are saved.
func (r *dxRunner) Folder(id string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.findLocked(id)
	if s == nil {
		return "", errors.New("That source is no longer listed.")
	}
	if s.Folder == "" {
		return "", errors.New("That source has not been read yet. Read it first.")
	}
	return s.Folder, nil
}

// Busy says whether any read runs.
func (r *dxRunner) Busy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.running) > 0
}

// SignIn opens Microsoft's sign-in page for an Exchange Online source and
// reads the tenant once the sign-in finishes.
func (r *dxRunner) SignIn(id string, open func(string) error) (string, error) {
	r.mu.Lock()
	s := r.findLocked(id)
	if s == nil {
		r.mu.Unlock()
		return "", errors.New("That source is no longer listed.")
	}
	if s.Kind != dxKindOnline {
		r.mu.Unlock()
		return "", errors.New("Only Exchange Online signs in through Microsoft's sign-in page.")
	}
	if r.running[id] != nil {
		r.mu.Unlock()
		return "", errors.New("That source is already being read.")
	}
	tenant, client := s.Name, s.ClientID
	s.State, s.Message = "signin", ""
	r.saveLocked()
	r.mu.Unlock()
	done := func(err error) {
		if err == nil {
			if e := r.Read(id); e != nil {
				r.finishSignIn(id, "failed", e.Error())
			}
			return
		}
		if errors.Is(err, context.Canceled) {
			r.finishSignIn(id, "stopped", "The sign-in was stopped.")
			return
		}
		r.finishSignIn(id, "failed", err.Error())
	}
	u, err := r.graph.SignIn(id, tenant, client, open, done)
	if err != nil {
		r.finishSignIn(id, "failed", err.Error())
	}
	return u, err
}

func (r *dxRunner) finishSignIn(id, state, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s := r.findLocked(id); s != nil && s.State == "signin" {
		s.State, s.Message = state, dxCut(message)
		r.saveLocked()
	}
}

// dxOr is a, or b when a is empty.
func dxOr(a, b string) string {
	if strings.TrimSpace(a) == "" {
		return b
	}
	return a
}
