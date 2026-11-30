package main

// Host settings (2026-11-29, owner: "can the Hyper-V builder add that and
// anything else that's relevant as configurable options?", after
// HV-HOST01's enhanced session mode policy was found off). The host
// settings step sets live migration, storage migration, default folders,
// the enhanced session mode policy, NUMA spanning, the power plan and a MAC
// address range per host, only where a value differs from the plan, and
// can also run on hosts already running Hyper-V (SettingsHosts). New drafts
// take hvBuildRecommendedSettings and mark each key in hvBuildSettingKeys
// as suggested, so the page shows the reason beside each value until the
// operator changes it.

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// hvBuildSettingKeys are the plan's suggestion keys for the host settings.
var hvBuildSettingKeys = []string{"set:migrationAuth", "set:performance", "set:maxMigrations", "set:maxStorageMigrations", "set:enhancedSession", "set:numaSpanning", "set:powerPlan"}

// hvBuildMaxSettingsHosts limits how many existing hosts one plan changes.
const hvBuildMaxSettingsHosts = 16

var hvBuildMACBasePattern = regexp.MustCompile(`^[0-9A-F]{2}(-[0-9A-F]{2}){3}$`)

// hvBuildTimeZonePattern accepts Windows time zone IDs ("Eastern Standard
// Time", "UTC", "W. Europe Standard Time", "UTC-02").
var hvBuildTimeZonePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 .()+-]{0,63}$`)

// hvBuildRecommendedSettings are the values a new plan starts with.
func hvBuildRecommendedSettings() hvBuildSettings {
	return hvBuildSettings{MigrationAuth: "Kerberos", MaxMigrations: 2, MaxStorageMigrations: 2, Performance: "Compression", EnhancedSession: "on", NumaSpanning: "on", PowerPlan: "high"}
}

func hvBuildOnOff(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on":
		return "on"
	case "off":
		return "off"
	}
	return ""
}

// hvBuildCleanMACBase accepts 00-15-5D-0A, 00:15:5D:0A or 00155D0A and
// returns 00-15-5D-0A. The address must be unicast.
func hvBuildCleanMACBase(value string) (string, error) {
	hex := strings.ToUpper(strings.NewReplacer("-", "", ":", "", ".", "", " ", "").Replace(value))
	if hex == "" {
		return "", nil
	}
	if len(hex) != 8 {
		return "", errors.New("the MAC address range starts with four bytes, such as 00-15-5D-0A")
	}
	clean := hex[0:2] + "-" + hex[2:4] + "-" + hex[4:6] + "-" + hex[6:8]
	if !hvBuildMACBasePattern.MatchString(clean) {
		return "", errors.New("the MAC address range starts with four bytes of hexadecimal digits, such as 00-15-5D-0A")
	}
	var first int
	fmt.Sscanf(hex[0:2], "%X", &first)
	if first&1 == 1 {
		return "", errors.New("the MAC address range must be unicast: its first byte has to be even")
	}
	return clean, nil
}

// hvBuildCheckSettings normalises the host settings and the existing hosts
// that also get them.
func hvBuildCheckSettings(plan *hvBuildPlan) error {
	settings := &plan.Settings
	settings.EnhancedSession = hvBuildOnOff(settings.EnhancedSession)
	settings.NumaSpanning = hvBuildOnOff(settings.NumaSpanning)
	if settings.PowerPlan != "high" {
		settings.PowerPlan = ""
	}
	settings.TimeZone = strings.TrimSpace(settings.TimeZone)
	if settings.TimeZone != "" && !hvBuildTimeZonePattern.MatchString(settings.TimeZone) {
		return fmt.Errorf("%q is not a Windows time zone name such as Eastern Standard Time", settings.TimeZone)
	}
	settings.UpdatePackage = strings.TrimSpace(settings.UpdatePackage)
	if err := hvBuildCheckUpdatePackage(settings.UpdatePackage); err != nil {
		return err
	}
	base, err := hvBuildCleanMACBase(settings.MACBase)
	if err != nil {
		return err
	}
	settings.MACBase = base
	if base != "" && len(plan.Nodes)+len(plan.SettingsHosts) > 255 {
		return errors.New("a MAC address range per host allows at most 255 hosts")
	}
	nodes := map[string]bool{}
	for _, node := range plan.Nodes {
		if node.Name != "" {
			nodes[hvBuildShort(node.Name)] = true
		}
	}
	hosts := []string{}
	seen := map[string]bool{}
	for _, host := range plan.SettingsHosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if !hvRemoteNodePattern.MatchString(host) {
			return fmt.Errorf("%q is not a valid computer or DNS name", host)
		}
		short := hvBuildShort(host)
		if nodes[short] || seen[short] {
			continue
		}
		seen[short] = true
		hosts = append(hosts, host)
	}
	if len(hosts) > hvBuildMaxSettingsHosts {
		return fmt.Errorf("the host settings can go to at most %d hosts outside the plan's nodes", hvBuildMaxSettingsHosts)
	}
	plan.SettingsHosts = hosts
	return nil
}

// hvBuildSettingsComputers are the computers the host settings step runs on:
// the ready nodes that have names, then SettingsHosts.
func hvBuildSettingsComputers(plan hvBuildPlan) []string {
	names := []string{}
	for _, node := range hvBuildActive(plan).Nodes {
		if node.Name != "" {
			names = append(names, node.Name)
		}
	}
	return append(names, plan.SettingsHosts...)
}

// hvBuildMACRange is a computer's own MAC address range: the plan's four
// bytes, then the computer's place among every node (waiting ones too, so
// a range never moves when a node is converted) and SettingsHosts, from 1.
func hvBuildMACRange(plan hvBuildPlan, computer string) (string, string, bool) {
	if plan.Settings.MACBase == "" {
		return "", "", false
	}
	place := 0
	for index, node := range plan.Nodes {
		if node.Name != "" && hvBuildShort(node.Name) == hvBuildShort(computer) {
			place = index + 1
		}
	}
	for index, host := range plan.SettingsHosts {
		if place == 0 && hvBuildShort(host) == hvBuildShort(computer) {
			place = len(plan.Nodes) + index + 1
		}
	}
	if place == 0 || place > 255 {
		return "", "", false
	}
	prefix := strings.ReplaceAll(plan.Settings.MACBase, "-", "") + fmt.Sprintf("%02X", place)
	return prefix + "00", prefix + "FF", true
}

// hvBuildSettingsSummary is the host settings step's line in the step list.
func hvBuildSettingsSummary(plan hvBuildPlan) string {
	s := plan.Settings
	parts := []string{fmt.Sprintf("Live migration with %s, %d at a time, %s; %d storage migrations", s.MigrationAuth, s.MaxMigrations, s.Performance, s.MaxStorageMigrations)}
	switch s.EnhancedSession {
	case "on":
		parts = append(parts, "enhanced session mode on")
	case "off":
		parts = append(parts, "enhanced session mode off")
	}
	switch s.NumaSpanning {
	case "on":
		parts = append(parts, "NUMA spanning on")
	case "off":
		parts = append(parts, "NUMA spanning off")
	}
	if s.PowerPlan == "high" {
		parts = append(parts, "High performance power plan")
	}
	if s.MACBase != "" {
		parts = append(parts, "a MAC address range per host from "+s.MACBase)
	}
	if s.TimeZone != "" {
		parts = append(parts, "time zone "+s.TimeZone)
	}
	if s.VHDPath != "" || s.VMPath != "" {
		parts = append(parts, "default folders")
	}
	text := strings.Join(parts, ", ") + "."
	if len(plan.SettingsHosts) > 0 {
		text += " Also on " + strings.Join(plan.SettingsHosts, ", ") + "."
	}
	return text
}

// hvBuildMoreSettingsScript is the part of the host settings step after live
// migration and the default folders. $vmHost is Hyper-V\Get-VMHost.
func hvBuildMoreSettingsScript(plan hvBuildPlan, computer string) string {
	var s strings.Builder
	settings := plan.Settings
	if settings.EnhancedSession != "" {
		fmt.Fprintf(&s, `
$want = %[1]s
if (-not $vmHost.PSObject.Properties['EnableEnhancedSessionMode']) { Note 'This Hyper-V version has no enhanced session mode policy.' }
elseif ([bool]$vmHost.EnableEnhancedSessionMode -ne $want) { Plan-Change ('Turn the enhanced session mode policy ' + $(if ($want) { 'on' } else { 'off' })) { param($w) Hyper-V\Set-VMHost -EnableEnhancedSessionMode $w } $want }
`, psBool(settings.EnhancedSession == "on"))
	}
	if settings.NumaSpanning != "" {
		fmt.Fprintf(&s, `
$want = %[1]s
if ([bool]$vmHost.NumaSpanningEnabled -ne $want) {
    Plan-Change ('Turn NUMA spanning ' + $(if ($want) { 'on' } else { 'off' })) { param($w) Hyper-V\Set-VMHost -NumaSpanningEnabled $w -WarningAction SilentlyContinue } $want
    Note 'NUMA spanning takes effect once the Hyper-V Virtual Machine Management service restarts (or the host restarts). Running VMs are not affected; this step restarts nothing.'
}
`, psBool(settings.NumaSpanning == "on"))
	}
	if minimum, maximum, ok := hvBuildMACRange(plan, computer); ok {
		fmt.Fprintf(&s, `
$mac = @{ min = %[1]s; max = %[2]s }
if ([string]$vmHost.MacAddressMinimum -ne $mac.min -or [string]$vmHost.MacAddressMaximum -ne $mac.max) { Plan-Change ('Hand out MAC addresses ' + $mac.min + ' to ' + $mac.max + ' (was ' + [string]$vmHost.MacAddressMinimum + ' to ' + [string]$vmHost.MacAddressMaximum + '; VMs keep the addresses they have)') { param($m) Hyper-V\Set-VMHost -MacAddressMinimum $m.min -MacAddressMaximum $m.max } $mac }
`, vmPSQuote(minimum), vmPSQuote(maximum))
	}
	if settings.TimeZone != "" {
		fmt.Fprintf(&s, `
$zone = %[1]s
$current = [string]([TimeZoneInfo]::Local.Id)
if ($current -ne $zone) {
    if (-not ([TimeZoneInfo]::GetSystemTimeZones() | Where-Object { $_.Id -eq $zone })) { Block ('This computer does not know the time zone ' + $zone + '.') }
    else { Plan-Change ('Set the time zone to ' + $zone + ' (was ' + $current + ')') { param($z) & tzutil.exe /s $z; if ($LASTEXITCODE -ne 0) { throw ('tzutil ended with ' + $LASTEXITCODE) } } $zone }
}
`, vmPSQuote(settings.TimeZone))
	}
	if settings.PowerPlan == "high" {
		s.WriteString(`
$high = '8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c'
$active = [string](& powercfg.exe /getactivescheme 2>$null)
if ($LASTEXITCODE -ne 0 -or -not $active) { Note 'Could not read the power plan with powercfg.' }
elseif ($active -notmatch $high) {
    if (-not ([string](& powercfg.exe /list 2>$null) -match $high)) { Note 'This computer has no High performance power plan (Windows offers it on Server editions); the power plan is left as it is.' }
    else { Plan-Change 'Use the High performance power plan' { & powercfg.exe /setactive 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c; if ($LASTEXITCODE -ne 0) { throw ('powercfg ended with ' + $LASTEXITCODE) } } }
}
`)
	}
	return s.String()
}
