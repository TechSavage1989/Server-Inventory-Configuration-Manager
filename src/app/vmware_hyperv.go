package main

// Hyper-V VM creation for a copied VMware VM: the plan maps the VMware VM's
// firmware, CPUs, memory, disks, adapters and VLANs onto a Hyper-V VM that
// uses the copied VHDX files, and is turned into one PowerShell script run on
// the Hyper-V host. The script refuses to replace an existing VM, never
// deletes anything and leaves the new VM off unless asked to start it.

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type vmHyperVAdapter struct {
	Label  string `json:"label"`
	Switch string `json:"switch"`
	MAC    string `json:"mac,omitempty"`
	VLAN   int    `json:"vlan,omitempty"`
}

type vmHyperVPlan struct {
	Name        string `json:"name"`
	Generation  int    `json:"generation"`
	CPUs        int    `json:"cpus"`
	MemoryBytes int64  `json:"memoryBytes"`
	// DynamicMinBytes and DynamicMaxBytes are set when dynamic memory is
	// on (MemoryBytes is then the startup memory).
	DynamicMinBytes    int64    `json:"dynamicMinBytes,omitempty"`
	DynamicMaxBytes    int64    `json:"dynamicMaxBytes,omitempty"`
	SecureBoot         bool     `json:"secureBoot"`
	SecureBootTemplate string   `json:"secureBootTemplate,omitempty"`
	TPM                bool     `json:"tpm"`
	Path               string   `json:"path"`
	Disks              []string `json:"disks"`
	// PassThrough are host disks (the LUNs of physical-mode RDMs left out
	// of the copy) attached to the VM after its VHDX files (vmrdm.go).
	PassThrough []vmHyperVPassThrough `json:"passThrough,omitempty"`
	Adapters    []vmHyperVAdapter     `json:"adapters"`
	Start       bool                  `json:"start"`
	Notes       string                `json:"notes,omitempty"`
	// ClusterRole adds the new VM to its failover cluster as a highly
	// available role; ClusterResult is the script's report of that step.
	ClusterRole   bool   `json:"clusterRole,omitempty"`
	ClusterResult string `json:"clusterResult,omitempty"`
	// BIOSGUID and BIOSSerial give the new VM the old VM's SMBIOS identity
	// (vmidentity.go); IdentityResults are the script's reports of them.
	BIOSGUID        string   `json:"biosGuid,omitempty"`
	BIOSSerial      string   `json:"biosSerial,omitempty"`
	IdentityResults []string `json:"identityResults,omitempty"`
	// TimeSyncOff turns Hyper-V's Time Synchronization integration service
	// off for a domain controller (vmtimesync.go); TimeSyncWhy says how it
	// was recognised and TimeSyncResults are the script's reports.
	TimeSyncOff     bool     `json:"timeSyncOff,omitempty"`
	TimeSyncWhy     string   `json:"timeSyncWhy,omitempty"`
	TimeSyncResults []string `json:"timeSyncResults,omitempty"`
	Warnings        []string `json:"warnings"`
	// Remote writes the script's reports as pipeline output, so they come
	// back through PowerShell remoting (Invoke-Command) to the admin
	// computer; [Console]::Out on a remote host reaches nobody.
	Remote bool `json:"remote,omitempty"`
	// Checkpoint takes a checkpoint of the new VM just before its first
	// start (tcheckpoint.go); CheckpointResult is the script's report.
	Checkpoint       bool   `json:"checkpoint,omitempty"`
	CheckpointResult string `json:"checkpointResult,omitempty"`
}

type vmHyperVOptions struct {
	// Folder is where Hyper-V keeps the VM's configuration; empty uses the
	// host's default.
	Folder string
	// Disks are the copied VHDX files in the VMware disk order.
	Disks []string
	// Switches maps VMware network names to Hyper-V virtual switch names.
	Switches map[string]string
	// KeepMAC gives each adapter the VMware MAC address.
	KeepMAC bool
	Start   bool
	// ClusterRole makes the new VM highly available in this host's cluster.
	ClusterRole bool
	// KeepIdentity gives the new VM the old VM's BIOS UUID and serial
	// number, so RMM, monitoring and remote access agents see the same
	// machine. Only for a production VM made at cutover, never a test VM.
	KeepIdentity bool
	// KeepTimeSync leaves Hyper-V's Time Synchronization service on even
	// for a domain controller.
	KeepTimeSync bool
	// LeavePhysicalRDM: the copies leave physical-mode RDMs out, so Disks
	// match the other disks; PassThrough maps such an RDM's label to the
	// host disk number of its LUN (vmrdm.go).
	LeavePhysicalRDM bool
	PassThrough      map[string]int
	// Checkpoint takes a checkpoint before the VM's first start
	// (tcheckpoint.go), only when Start is set.
	Checkpoint bool
	// Dynamic turns on dynamic memory with this range (movebatch_size.go);
	// nil gives the VM a fixed amount.
	Dynamic *vmDynamicMemory
}

// The script reports the cluster step on a line of its own, so a VM that was
// created is never reported as failed because the cluster refused it.
const (
	vmClusterRoleAdded  = "CLUSTER-ROLE-ADDED"
	vmClusterRoleFailed = "CLUSTER-ROLE-FAILED"
)

var vmMACPattern = regexp.MustCompile(`^[0-9A-Fa-f]{2}([:-]?[0-9A-Fa-f]{2}){5}$`)

// vmHyperVPlanFor builds the Hyper-V VM for a VMware VM.
func vmHyperVPlanFor(vm vmMachine, networks []vmNetwork, options vmHyperVOptions) (*vmHyperVPlan, error) {
	if strings.TrimSpace(vm.Name) == "" {
		return nil, errors.New("the VM has no name")
	}
	if len(options.Disks) == 0 {
		return nil, errors.New("there are no copied disks to attach")
	}
	copied := vmCopiedDisks(vm, options.LeavePhysicalRDM)
	if len(vm.Disks) > 0 && len(options.Disks) != len(copied) {
		return nil, fmt.Errorf("the VM has %d disks to copy but %d copies were given", len(copied), len(options.Disks))
	}
	plan := &vmHyperVPlan{Name: vm.Name, Generation: 1, CPUs: vm.CPUs, Path: options.Folder, Start: options.Start, ClusterRole: options.ClusterRole, Checkpoint: options.Checkpoint && options.Start}
	if strings.EqualFold(vm.Firmware, "efi") {
		plan.Generation = 2
		plan.SecureBoot = vm.SecureBoot
		if plan.SecureBoot {
			plan.SecureBootTemplate = "MicrosoftWindows"
			if !strings.Contains(strings.ToLower(vm.GuestID+" "+vm.GuestOS), "windows") {
				plan.SecureBootTemplate = "MicrosoftUEFICertificateAuthority"
			}
		}
		plan.TPM = vm.VTPM
		if plan.TPM && options.ClusterRole {
			plan.Warnings = append(plan.Warnings, "The new VM gets a virtual TPM with this host's local key protector. Before it fails over, copy this host's Shielded VM local certificates (Local Machine, Shielded VM Local Certificates) to every node of the cluster, or it starts only on this node.")
		}
	} else if vm.VTPM {
		plan.Warnings = append(plan.Warnings, "The VM has a virtual TPM but BIOS firmware; Hyper-V offers a TPM only on generation 2, so none is added.")
	}
	if plan.CPUs < 1 {
		plan.CPUs = 1
	}
	memoryMB := vm.MemoryMB
	if memoryMB < 32 {
		memoryMB = 32
	}
	memoryMB += memoryMB % 2 // Hyper-V needs a multiple of 2 MB
	plan.MemoryBytes = memoryMB << 20
	if d := options.Dynamic; d != nil && d.MinMB > 0 && d.MaxMB >= memoryMB && d.MinMB <= memoryMB {
		plan.DynamicMinBytes, plan.DynamicMaxBytes = d.MinMB<<20, d.MaxMB<<20
	}

	// The boot disk goes first: the VMware boot candidate, else disk order.
	disks := append([]string(nil), options.Disks...)
	for index, disk := range copied {
		if disk.BootCandidate && index > 0 && index < len(disks) {
			boot := disks[index]
			copy(disks[1:index+1], disks[:index])
			disks[0] = boot
			break
		}
	}
	for _, disk := range disks {
		if !strings.HasSuffix(strings.ToLower(disk), ".vhdx") {
			return nil, fmt.Errorf("%s is not a VHDX file", disk)
		}
	}
	plan.Disks = disks
	if plan.Generation == 1 && len(disks) > 4 {
		plan.Warnings = append(plan.Warnings, "Generation 1: the boot disk is on IDE and the other disks on SCSI.")
	}

	vlans := map[string]int{}
	for _, network := range networks {
		if id, err := strconv.Atoi(strings.TrimSpace(network.VLAN)); err == nil && id > 0 && id < 4095 {
			if _, seen := vlans[network.Name]; !seen {
				vlans[network.Name] = id
			}
		}
	}
	for _, nic := range vm.NICs {
		adapter := vmHyperVAdapter{Label: nic.Label, Switch: options.Switches[nic.Network], VLAN: vlans[nic.Network]}
		if nic.NotConnecting {
			if adapter.Switch != "" {
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s (%s) is set not to connect in VMware, so it is added disconnected; connect it to %s on Hyper-V if it is needed.", nic.Label, nic.Network, adapter.Switch))
			}
			adapter.Switch = ""
		} else if adapter.Switch == "" {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s (%s) has no Hyper-V switch chosen; it is added disconnected.", nic.Label, nic.Network))
		}
		if options.KeepMAC && vmMACPattern.MatchString(nic.MAC) {
			adapter.MAC = strings.ToUpper(strings.NewReplacer(":", "", "-", "").Replace(nic.MAC))
		}
		plan.Adapters = append(plan.Adapters, adapter)
	}
	if dc, why := rbDomainController(vm); dc && !options.KeepTimeSync {
		plan.TimeSyncOff, plan.TimeSyncWhy = true, why
	}
	if options.KeepIdentity {
		plan.BIOSGUID = vmIdentityGUIDFor(vm)
		plan.BIOSSerial = vmCleanBIOSSerial(vm.BIOSSerial)
		switch {
		case vm.BIOSUUID == "" && vm.BIOSSerial == "":
			plan.Warnings = append(plan.Warnings, "The inventory has no BIOS UUID or serial number for this VM (it was read by an older version); the new VM gets new ones. Read the source again before the cutover to keep them.")
		case plan.BIOSGUID == "":
			plan.Warnings = append(plan.Warnings, "The old VM's BIOS UUID is not one Hyper-V can take; the new VM gets a new one.")
		case plan.BIOSSerial == "":
			plan.Warnings = append(plan.Warnings, "The old VM's BIOS serial number is not one Hyper-V can take (printable characters, at most 64); the new VM gets a new one.")
		}
	}
	if err := vmRDMPlan(plan, vm, options); err != nil {
		return nil, err
	}
	return plan, nil
}

// vmAutoSwitches fills in the Hyper-V switch for every VMware network the
// plan's network map leaves empty, so a move needs no mapping when the
// answer is clear: a switch with the network's own name, else the host's
// only switch. The VLAN still comes from the VMware port group. It returns
// the map to use and one line per network it filled in.
func vmAutoSwitches(switches map[string]string, vm vmMachine, hostSwitches []string) (map[string]string, []string) {
	filled := map[string]string{}
	for network, name := range switches {
		filled[network] = name
	}
	notes := []string{}
	for _, nic := range vm.NICs {
		if strings.TrimSpace(filled[nic.Network]) != "" || len(hostSwitches) == 0 {
			continue
		}
		choice, why := "", ""
		for _, name := range hostSwitches {
			if strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(nic.Network)) {
				choice, why = name, "it has the same name"
			}
		}
		if choice == "" && len(hostSwitches) == 1 {
			choice, why = hostSwitches[0], "it is the host's only switch"
		}
		if choice == "" {
			continue
		}
		filled[nic.Network] = choice
		notes = append(notes, fmt.Sprintf("%s connects to Hyper-V switch %s because %s; name another in the plan's network map to change it.", vmNonEmpty(nic.Network, nic.Label), choice, why))
	}
	return filled, notes
}

// vmPSQuote returns a PowerShell single-quoted string literal. Every quote
// character PowerShell accepts as a single quote is doubled, so no value can
// end the literal.
func vmPSQuote(value string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range value {
		switch r {
		case '\'', '‘', '’', '‚', '‛':
			b.WriteRune(r)
			b.WriteRune(r)
		case 0:
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

// vmGuestServiceInterfaceID is the Hyper-V Guest Service Interface
// integration service, the one integration service Hyper-V leaves off.
const vmGuestServiceInterfaceID = "6C09BB55-D683-4DA0-8931-C9BF705F6480"

// Script returns the PowerShell that creates the VM.
func (p *vmHyperVPlan) Script() string {
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("$ErrorActionPreference = 'Stop'")
	line("Import-Module Hyper-V")
	line("$name = %s", vmPSQuote(p.Name))
	line("if (Hyper-V\\Get-VM -Name $name -ErrorAction SilentlyContinue) { throw ('A Hyper-V VM named ' + $name + ' already exists; nothing was changed.') }")
	disks := make([]string, len(p.Disks))
	for i, disk := range p.Disks {
		disks[i] = vmPSQuote(disk)
	}
	line("$disks = @(%s)", strings.Join(disks, ", "))
	line("foreach ($disk in $disks) { if (-not (Test-Path -LiteralPath $disk -PathType Leaf)) { throw ('The copied disk ' + $disk + ' is missing.') } }")
	s.WriteString(p.passThroughCheckScript())
	if p.Path != "" {
		line("$vm = Hyper-V\\New-VM -Name $name -Generation %d -MemoryStartupBytes %d -Path %s -NoVHD", p.Generation, p.MemoryBytes, vmPSQuote(p.Path))
	} else {
		line("$vm = Hyper-V\\New-VM -Name $name -Generation %d -MemoryStartupBytes %d -NoVHD", p.Generation, p.MemoryBytes)
	}
	line("try {")
	line("  Hyper-V\\Set-VMProcessor -VM $vm -Count %d", p.CPUs)
	if p.DynamicMinBytes > 0 {
		line("  Hyper-V\\Set-VMMemory -VM $vm -DynamicMemoryEnabled $true -MinimumBytes %d -StartupBytes %d -MaximumBytes %d", p.DynamicMinBytes, p.MemoryBytes, p.DynamicMaxBytes)
	} else {
		line("  Hyper-V\\Set-VMMemory -VM $vm -DynamicMemoryEnabled $false")
	}
	line("  Hyper-V\\Get-VMNetworkAdapter -VM $vm | Hyper-V\\Remove-VMNetworkAdapter")
	if p.Generation == 1 {
		line("  Hyper-V\\Add-VMHardDiskDrive -VM $vm -ControllerType IDE -ControllerNumber 0 -ControllerLocation 0 -Path $disks[0]")
		if len(p.Disks) > 1 {
			line("  for ($i = 1; $i -lt $disks.Count; $i++) { Hyper-V\\Add-VMHardDiskDrive -VM $vm -ControllerType SCSI -Path $disks[$i] }")
		}
	} else {
		line("  foreach ($disk in $disks) { Hyper-V\\Add-VMHardDiskDrive -VM $vm -ControllerType SCSI -Path $disk }")
		line("  Hyper-V\\Set-VMFirmware -VM $vm -FirstBootDevice (Hyper-V\\Get-VMHardDiskDrive -VM $vm | Select-Object -First 1)")
		if p.SecureBoot {
			line("  Hyper-V\\Set-VMFirmware -VM $vm -EnableSecureBoot On -SecureBootTemplate %s", vmPSQuote(p.SecureBootTemplate))
		} else {
			line("  Hyper-V\\Set-VMFirmware -VM $vm -EnableSecureBoot Off")
		}
		if p.TPM {
			line("  Hyper-V\\Set-VMKeyProtector -VM $vm -NewLocalKeyProtector")
			line("  Hyper-V\\Enable-VMTPM -VM $vm")
		}
	}
	s.WriteString(p.passThroughAddScript())
	for index, adapter := range p.Adapters {
		name := fmt.Sprintf("Network Adapter %d", index+1)
		if adapter.Switch != "" {
			line("  $nic = Hyper-V\\Add-VMNetworkAdapter -VM $vm -Name %s -SwitchName %s -Passthru", vmPSQuote(name), vmPSQuote(adapter.Switch))
		} else {
			line("  $nic = Hyper-V\\Add-VMNetworkAdapter -VM $vm -Name %s -Passthru", vmPSQuote(name))
		}
		if adapter.MAC != "" {
			line("  Hyper-V\\Set-VMNetworkAdapter -VMNetworkAdapter $nic -StaticMacAddress %s", vmPSQuote(adapter.MAC))
		}
		if adapter.VLAN > 0 {
			line("  Hyper-V\\Set-VMNetworkAdapterVlan -VMNetworkAdapter $nic -Access -VlanId %d", adapter.VLAN)
		}
	}
	notes := p.Notes
	if notes == "" {
		notes = "Moved from VMware by Server Inventory and Migration Manager."
	}
	line("  Hyper-V\\Set-VM -VM $vm -Notes %s", vmPSQuote(notes))
	// Guest Service Interface is off by default on Hyper-V; it lets
	// Copy-VMFile and the console's file transfer reach the guest. Found by
	// its ID (names are localized); a host that refuses leaves it off
	// without failing the move.
	line("  try { Hyper-V\\Get-VMIntegrationService -VM $vm | Where-Object { [string]$_.Id -like '*%s*' -and -not $_.Enabled } | Hyper-V\\Enable-VMIntegrationService } catch { }", vmGuestServiceInterfaceID)
	line("} catch {")
	line("  $problem = $_")
	line("  # The new VM is left in place, without its disks deleted, so the cause can be checked.")
	line("  throw ('Creating the VM stopped: ' + $problem.Exception.Message + ' The partly created VM ' + $name + ' was left for review; its copied disks were not changed.')")
	line("}")
	report, final := "[Console]::Out.WriteLine(%s)", "[Console]::Out.Write($vm.Id.ToString())"
	if p.Remote {
		report, final = "Write-Output (%s)", "Write-Output $vm.Id.ToString()"
	}
	s.WriteString(p.identityScript(report))
	s.WriteString(p.timeSyncScript(report))
	if p.ClusterRole {
		line("try { Import-Module FailoverClusters; Add-ClusterVirtualMachineRole -VMName $name -ErrorAction Stop | Out-Null; "+report+" } catch { "+report+" }", "'"+vmClusterRoleAdded+"'", "'"+vmClusterRoleFailed+" ' + $_.Exception.Message")
	}
	if p.Start {
		if p.Checkpoint {
			s.WriteString(tcCheckpointScript(report))
		}
		line("Hyper-V\\Start-VM -VM $vm")
	}
	line(final)
	return s.String()
}
