package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/vmware/govmomi/vim25/types"
)

// Hardware identity (2026-11-29, owner: migrated VMs showed up as duplicates
// in the RMM console and needed ScreenConnect and monitoring agents
// reinstalled). Management agents usually key a machine on its SMBIOS
// system UUID, its BIOS serial number and its MAC addresses. A new Hyper-V
// VM gets new values for all three, so a migration can give it the old VM's
// values instead. That is safe only because a cutover leaves the old VM shut
// down (and, by default, disconnected and renamed MIGRATED): the two never
// run at once. Test VMs never get them.

// The creation script reports each identity step on a line of its own, so a
// VM that was created is never reported as failed because Hyper-V refused a
// value.
const (
	vmIdentityKept   = "IDENTITY-KEPT"
	vmIdentityFailed = "IDENTITY-FAILED"
)

var (
	vmBIOSUUIDPattern   = regexp.MustCompile(`^\{?([0-9A-Fa-f]{8})-?([0-9A-Fa-f]{4})-?([0-9A-Fa-f]{4})-?([0-9A-Fa-f]{4})-?([0-9A-Fa-f]{12})\}?$`)
	vmBIOSSerialPattern = regexp.MustCompile(`^[\x20-\x7E]{1,64}$`)
)

// vmBIOSGUIDText returns the UUID in the form Hyper-V's BIOSGUID setting
// takes ({XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX}), or "" when it is not a
// usable UUID (missing, all zeros or all ones).
func vmBIOSGUIDText(uuid string) string {
	parts := vmBIOSUUIDPattern.FindStringSubmatch(strings.TrimSpace(uuid))
	if parts == nil {
		return ""
	}
	joined := strings.ToUpper(strings.Join(parts[1:], ""))
	if strings.Trim(joined, "0") == "" || strings.Trim(joined, "F") == "" {
		return ""
	}
	return "{" + strings.Join([]string{joined[0:8], joined[8:12], joined[12:16], joined[16:20], joined[20:32]}, "-") + "}"
}

// vmCleanBIOSSerial returns the serial number when Hyper-V can take it
// (printable ASCII, at most 64 characters), else "".
func vmCleanBIOSSerial(serial string) string {
	serial = strings.TrimSpace(serial)
	if !vmBIOSSerialPattern.MatchString(serial) {
		return ""
	}
	return serial
}

// vmwareSerialFor returns the serial number VMware gives a VM's BIOS: the
// VM's own serialNumber setting when one is set, else "VMware-" and the BIOS
// UUID's sixteen bytes in hex ("VMware-42 1c ... 5e-6f ... 78"), or without
// spaces when SMBIOS.useShortSerialNumber is set.
func vmwareSerialFor(uuid string, extra map[string]string) string {
	for key, value := range extra {
		if strings.EqualFold(key, "serialNumber") && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	parts := vmBIOSUUIDPattern.FindStringSubmatch(strings.TrimSpace(uuid))
	if parts == nil {
		return ""
	}
	hex := strings.ToLower(strings.Join(parts[1:], ""))
	for key, value := range extra {
		if strings.EqualFold(key, "SMBIOS.useShortSerialNumber") && strings.EqualFold(strings.TrimSpace(value), "TRUE") {
			return "VMware-" + hex
		}
	}
	pairs := make([]string, 16)
	for i := range pairs {
		pairs[i] = hex[i*2 : i*2+2]
	}
	return "VMware-" + strings.Join(pairs[:8], " ") + "-" + strings.Join(pairs[8:], " ")
}

// vmExtraConfigValues reads the string values of a VM's advanced settings.
func vmExtraConfigValues(options []types.BaseOptionValue) map[string]string {
	values := map[string]string{}
	for _, option := range options {
		if option == nil {
			continue
		}
		value := option.GetOptionValue()
		if value == nil {
			continue
		}
		if text, ok := value.Value.(string); ok {
			values[value.Key] = text
		}
	}
	return values
}

// identityScript returns the PowerShell that gives the VM in $vm (just
// created, still off) the old VM's BIOS UUID and serial number through the
// VM's own settings (Msvm_VirtualSystemSettingData BIOSGUID and
// BIOSSerialNumber; Set-VM offers neither). Each value is its own call and
// its own report line, so a value Hyper-V refuses never stops the other or
// the move. report formats one report line.
func (p *vmHyperVPlan) identityScript(report string) string {
	if p.BIOSGUID == "" && p.BIOSSerial == "" {
		return ""
	}
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("function Set-SimmIdentity([string]$what, [string]$property, [string]$value) {")
	line("  try {")
	line("    $settings = Get-WmiObject -Namespace 'root\\virtualization\\v2' -Class 'Msvm_VirtualSystemSettingData' -Filter (\"VirtualSystemType='Microsoft:Hyper-V:System:Realized' AND VirtualSystemIdentifier='\" + $vm.Id.ToString() + \"'\") | Select-Object -First 1")
	line("    if (-not $settings) { throw 'the new VM''s settings could not be read' }")
	line("    $settings.$property = $value")
	line("    $service = Get-WmiObject -Namespace 'root\\virtualization\\v2' -Class 'Msvm_VirtualSystemManagementService' | Select-Object -First 1")
	line("    $result = $service.ModifySystemSettings($settings.GetText(1))")
	line("    if ($result.ReturnValue -eq 4096) {")
	line("      $job = [wmi]$result.Job")
	line("      while ($job.JobState -eq 3 -or $job.JobState -eq 4) { Start-Sleep -Milliseconds 300; $job = [wmi]$result.Job }")
	line("      if ($job.JobState -ne 7) { throw ([string]$job.ErrorDescription) }")
	line("    } elseif ($result.ReturnValue -ne 0) { throw ('Hyper-V answered ' + $result.ReturnValue) }")
	line("    "+report, "'"+vmIdentityKept+" ' + $what + ' ' + $value")
	line("  } catch {")
	line("    "+report, "'"+vmIdentityFailed+" ' + $what + ': ' + $_.Exception.Message")
	line("  }")
	line("}")
	if p.BIOSGUID != "" {
		line("Set-SimmIdentity 'BIOS UUID' 'BIOSGUID' %s", vmPSQuote(p.BIOSGUID))
	}
	if p.BIOSSerial != "" {
		line("Set-SimmIdentity 'BIOS serial number' 'BIOSSerialNumber' %s", vmPSQuote(p.BIOSSerial))
	}
	return s.String()
}

// noteReport keeps a report line of the creation script: the cluster step or
// an identity step.
func (p *vmHyperVPlan) noteReport(line string) {
	line = strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(line, vmClusterRoleAdded) || strings.HasPrefix(line, vmClusterRoleFailed):
		p.ClusterResult = line
	case strings.HasPrefix(line, vmIdentityKept) || strings.HasPrefix(line, vmIdentityFailed):
		p.IdentityResults = append(p.IdentityResults, line)
	case strings.HasPrefix(line, tcKept) || strings.HasPrefix(line, tcFailed):
		p.CheckpointResult = line
	case strings.HasPrefix(line, vmTimeSyncWas) || strings.HasPrefix(line, vmTimeSyncOff) || strings.HasPrefix(line, vmTimeSyncFailed):
		p.TimeSyncResults = append(p.TimeSyncResults, line)
	}
}

// IdentityNotes turns the identity report lines into notes for the move's
// result, plan row and log.
func (p *vmHyperVPlan) IdentityNotes() []string {
	notes := []string{}
	for _, line := range p.IdentityResults {
		if strings.HasPrefix(line, vmIdentityKept) {
			notes = append(notes, "The new VM kept the old VM's "+strings.TrimSpace(strings.TrimPrefix(line, vmIdentityKept))+".")
		} else {
			notes = append(notes, "The old VM's "+strings.TrimSpace(strings.TrimPrefix(line, vmIdentityFailed))+" was not given to the new VM; it keeps the value Hyper-V chose. Management agents may list it as a new machine.")
		}
	}
	return notes
}

// vmIdentitySourceFor finds the old VM whose identity an already moved
// Hyper-V VM should get: by inventory ID when one is given, else the VMware
// VM with the same name (a move keeps the name). Only VMware sources: their
// power state can be read live before anything changes.
func vmIdentitySourceFor(inventory *vmInventory, name, sourceID string) (vmMachine, error) {
	if inventory == nil {
		return vmMachine{}, errors.New("open the VMware inventory the VM was moved from in Discovery first")
	}
	var found []vmMachine
	for _, vm := range inventory.VMs {
		if sourceID != "" && vm.ID == sourceID || sourceID == "" && strings.EqualFold(vm.Name, strings.TrimSpace(name)) {
			found = append(found, vm)
		}
	}
	if len(found) == 0 {
		return vmMachine{}, fmt.Errorf("the open inventory (%s) has no VMware VM named %s; open the inventory it was moved from", inventory.Server, name)
	}
	if len(found) > 1 {
		return vmMachine{}, fmt.Errorf("the open inventory has %d VMs named %s; choose the old VM", len(found), name)
	}
	vm := found[0]
	if vm.Source == vmSourceHyperV {
		return vmMachine{}, errors.New("this works for VMs moved from VMware; a VM moved from Hyper-V gets the old identity at its cutover")
	}
	if vmBIOSGUIDText(vm.BIOSUUID) == "" {
		return vmMachine{}, errors.New("the inventory has no BIOS UUID for " + vm.Name + " (it was read by an older version); read vCenter again in Discovery")
	}
	return vm, nil
}

// vmIdentityOldIsOff refuses unless the old VM, read live from vSphere
// just now, is powered off: two machines with one identity must never run.
func vmIdentityOldIsOff(read vmOldVMRead, ok bool) error {
	switch {
	case !ok:
		return errors.New("vSphere did not report the old VM; nothing was changed")
	case read.Missing:
		return nil
	case read.PowerState != "poweredOff":
		return fmt.Errorf("the old VMware VM %s is %s; it must stay powered off before the new VM gets its identity (nothing was changed)", read.Name, vmNonEmpty(read.PowerState, "not off"))
	}
	return nil
}

// vmIdentityApplyScript returns the PowerShell that gives an existing,
// powered-off Hyper-V VM the old VM's BIOS UUID, serial number and, for the
// adapters this application named "Network Adapter N" in VMware order, the
// old MAC addresses. It changes nothing unless the VM (with the ID, when
// given) exists and is off; each value reports on its own line.
func vmIdentityApplyScript(name, id string, old vmMachine, remote bool) string {
	plan := &vmHyperVPlan{BIOSGUID: vmBIOSGUIDText(old.BIOSUUID), BIOSSerial: vmCleanBIOSSerial(old.BIOSSerial)}
	report := "[Console]::Out.WriteLine(%s)"
	if remote {
		report = "Write-Output (%s)"
	}
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("$ErrorActionPreference = 'Stop'")
	line("Import-Module Hyper-V")
	line("$vm = @(Hyper-V\\Get-VM -Name %s -ErrorAction SilentlyContinue)", vmPSQuote(name))
	line("if ($vm.Count -ne 1) { throw ('This host has ' + $vm.Count + ' VMs named ' + %s + '; nothing was changed.') }", vmPSQuote(name))
	line("$vm = $vm[0]")
	if id != "" {
		line("if ($vm.Id.ToString() -ne %s) { throw 'The VM with this name has another ID than the one moved; nothing was changed.' }", vmPSQuote(strings.ToLower(id)))
	}
	line("if ([string]$vm.State -ne 'Off') { throw ('The VM is ' + $vm.State + '. Shut it down first: Hyper-V changes the BIOS UUID, serial number and MAC addresses only while a VM is off. Nothing was changed.') }")
	for index, nic := range old.NICs {
		if !vmMACPattern.MatchString(nic.MAC) {
			continue
		}
		mac := strings.ToUpper(strings.NewReplacer(":", "", "-", "").Replace(nic.MAC))
		adapter := fmt.Sprintf("Network Adapter %d", index+1)
		what := "MAC address of " + adapter
		line("$nic = Hyper-V\\Get-VMNetworkAdapter -VM $vm -Name %s -ErrorAction SilentlyContinue | Select-Object -First 1", vmPSQuote(adapter))
		line("if (-not $nic) { "+report+" }", "'"+vmIdentityFailed+" "+what+": the VM has no adapter by that name (only adapters this application created are matched)'")
		line("elseif (-not $nic.DynamicMacAddressEnabled -and [string]$nic.MacAddress -eq %s) { "+report+" }", vmPSQuote(mac), "'"+vmIdentityKept+" "+what+" "+mac+" (already set)'")
		line("else { try { Hyper-V\\Set-VMNetworkAdapter -VMNetworkAdapter $nic -StaticMacAddress %s; "+report+" } catch { "+report+" } }", vmPSQuote(mac), "'"+vmIdentityKept+" "+what+" "+mac+"'", "'"+vmIdentityFailed+" "+what+": ' + $_.Exception.Message")
	}
	s.WriteString(plan.identityScript(report))
	return s.String()
}
