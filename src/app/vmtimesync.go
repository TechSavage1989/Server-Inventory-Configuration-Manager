package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Time synchronization for domain controllers (2026-11-29, field review).
// Hyper-V's Time Synchronization integration service sets a guest's clock
// from its host. The hosts take their time from the domain, so a domain
// controller that also follows its host can pull the domain's time in a
// circle or jump after a host restart. A VM that is a domain controller
// (rbDomainController: a check that read it, else its name) therefore has
// that one service turned off when a cutover creates it on Hyper-V, unless
// the operator unticks the option; Windows Time in the guest keeps
// following the domain hierarchy. Never for any other VM, and never for a
// test VM.

// vmTimeSyncServiceID is the Time Synchronization integration service,
// found by its ID because its name is localized.
const vmTimeSyncServiceID = "2497F4DE-E9FA-4204-80E4-4B75C46419C0"

const (
	vmTimeSyncWas    = "TIMESYNC-WAS"
	vmTimeSyncOff    = "TIMESYNC-OFF"
	vmTimeSyncFailed = "TIMESYNC-FAILED"
)

// vmTimeSyncGuide says how to check the clock source afterwards.
const vmTimeSyncGuide = "In the new VM, run w32tm /query /source: a domain controller should name another domain controller, or an outside time server on the one holding the PDC emulator role, never \"VM IC Time Synchronization Provider\"."

// timeSyncScript returns the PowerShell that turns the service off for the
// VM in $vm (just created, still off). It reports the state it found before
// it changes anything, and a host that refuses never fails the move.
func (p *vmHyperVPlan) timeSyncScript(report string) string {
	if !p.TimeSyncOff {
		return ""
	}
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("try {")
	line("  $timeSync = Hyper-V\\Get-VMIntegrationService -VM $vm | Where-Object { [string]$_.Id -like '*%s*' } | Select-Object -First 1", vmTimeSyncServiceID)
	line("  if (-not $timeSync) { throw 'the Time Synchronization integration service was not found' }")
	line("  "+report, "'"+vmTimeSyncWas+" ' + [string][bool]$timeSync.Enabled")
	line("  if ($timeSync.Enabled) { $timeSync | Hyper-V\\Disable-VMIntegrationService }")
	line("  "+report, "'"+vmTimeSyncOff+"'")
	line("} catch {")
	line("  "+report, "'"+vmTimeSyncFailed+" ' + $_.Exception.Message")
	line("}")
	return s.String()
}

// vmTimeSyncRecord is saved in the move's record folder.
type vmTimeSyncRecord struct {
	VM          string    `json:"vm"`
	HyperVID    string    `json:"hyperVId,omitempty"`
	Service     string    `json:"service"`
	ServiceID   string    `json:"serviceId"`
	WasEnabled  string    `json:"wasEnabled"`
	Result      string    `json:"result"`
	Why         string    `json:"why"`
	RecordedAt  time.Time `json:"recordedAt"`
	ToPutItBack string    `json:"toPutItBack"`
}

// TimeSyncNotes turns the script's report into notes for the move's result,
// plan row and log, and saves the state the service was in before the change
// as <name>-<time>-timesync.json in the move's record folder.
func (p *vmHyperVPlan) TimeSyncNotes(hyperVID, recordFolder string) []string {
	if !p.TimeSyncOff || len(p.TimeSyncResults) == 0 {
		return nil
	}
	was, result := "", ""
	for _, line := range p.TimeSyncResults {
		switch {
		case strings.HasPrefix(line, vmTimeSyncWas):
			was = strings.TrimSpace(strings.TrimPrefix(line, vmTimeSyncWas))
		case strings.HasPrefix(line, vmTimeSyncOff):
			result = "off"
		case strings.HasPrefix(line, vmTimeSyncFailed):
			result = "failed: " + strings.TrimSpace(strings.TrimPrefix(line, vmTimeSyncFailed))
		}
	}
	notes := []string{}
	if recordFolder != "" && was != "" {
		record := vmTimeSyncRecord{VM: p.Name, HyperVID: hyperVID, Service: "Time Synchronization", ServiceID: vmTimeSyncServiceID, WasEnabled: was, Result: result, Why: p.TimeSyncWhy, RecordedAt: time.Now().UTC(),
			ToPutItBack: "On the Hyper-V host: Hyper-V\\Get-VMIntegrationService -VMName " + vmPSQuote(p.Name) + " | Where-Object { [string]$_.Id -like '*" + vmTimeSyncServiceID + "*' } | Hyper-V\\Enable-VMIntegrationService"}
		if data, err := json.MarshalIndent(record, "", "  "); err == nil {
			path := filepath.Join(recordFolder, vmLogFileName(p.Name)+"-"+time.Now().UTC().Format("20060102-150405")+"-timesync.json")
			if os.MkdirAll(recordFolder, 0o700) != nil || os.WriteFile(path, data, 0o600) != nil {
				notes = append(notes, "The record of the time synchronization setting could not be saved in "+recordFolder+".")
			}
		}
	}
	if result == "off" {
		notes = append(notes, "This is a domain controller ("+strings.TrimSuffix(p.TimeSyncWhy, ".")+"), so Hyper-V's Time Synchronization service was turned off for the new VM and Windows keeps its time from the domain. "+vmTimeSyncGuide)
	} else {
		notes = append(notes, "This is a domain controller, but Hyper-V's Time Synchronization service could not be turned off for the new VM ("+strings.TrimPrefix(result, "failed: ")+"). Untick Time synchronization under Integration Services in the VM's settings. "+vmTimeSyncGuide)
	}
	return notes
}

// CreationNotes are the notes of everything the creation script reported.
func (p *vmHyperVPlan) CreationNotes(hyperVID, recordFolder string) []string {
	noteIdentityExpected(hyperVID, p.KeptIdentity())
	notes := append(p.IdentityNotes(), p.TimeSyncNotes(hyperVID, recordFolder)...)
	if p.TPM {
		notes = append(notes, vmTPMSignInNote)
	}
	return notes
}

// vmTPMSignInNote: a new virtual TPM means Windows Hello PINs (and anything
// else sealed to the old TPM) no longer work (2026-12-01, DESK2107VM1).
const vmTPMSignInNote = "The new VM has a new virtual TPM, so Windows Hello PINs from the old VM do not work: sign in with the account's password (Sign-in options, the key icon). A domain account signs in once the network is put back, or from Windows' cache if it signed in on the old VM before. A computer joined to Entra ID (Azure AD) kept its device keys in the old virtual TPM, so its Entra ID accounts cannot sign in until it joins again: the fix-up's Work or school account step says how."
