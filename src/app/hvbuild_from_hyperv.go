package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// hvBuildSuggestFromHyperV drafts a Build Hyper-V hosts plan from recorded
// Hyper-V hosts (host_archive.go), for rebuilding them or replacing them on
// new hardware (owner 2026-12-01: keep building from any past record). A
// Hyper-V read holds no physical adapters or switch types, so every virtual
// switch is drafted as a SET switch under its own name (VMs and live
// migration expect the same switch names) with a note to check it; VM
// networks keep their switch and VLAN, Cluster Shared Volumes and volumes
// become sizing rows, and the host settings Hyper-V reported replace the
// recommended ones. Every value stays editable in the page.
func hvBuildSuggestFromHyperV(records []hostArchiveRecord, only string) (hvBuildPlan, error) {
	hosts := []hostArchiveRecord{}
	for _, record := range records {
		if record.Kind != hostArchiveHost || record.Host == nil {
			continue
		}
		if only != "" && !hypervSameHost(record.Name, only) {
			continue
		}
		hosts = append(hosts, record)
	}
	if len(hosts) == 0 {
		return hvBuildPlan{}, errors.New("choose at least one recorded host")
	}
	first := hosts[0]
	for _, record := range hosts {
		if record.Platform != hostArchiveHyperV {
			return hvBuildPlan{}, errors.New("choose recorded Hyper-V hosts only: " + record.Name + " is an ESXi host")
		}
		if !strings.EqualFold(record.Server, first.Server) {
			return hvBuildPlan{}, errors.New("choose recorded hosts of one Hyper-V host or cluster: " + record.Name + " was read from " + record.Server + ", " + first.Name + " from " + first.Server)
		}
	}
	sort.SliceStable(hosts, func(i, j int) bool { return strings.ToLower(hosts[i].Name) < strings.ToLower(hosts[j].Name) })
	clusterName := strings.TrimSpace(first.Host.Cluster)
	plan := hvBuildPlan{Schema: hvBuildSchema, NoVMware: true, Source: first.Server, SourceCluster: clusterName, Notes: []string{}}

	// Switches, in the order their networks were read.
	switchName := func(name string) string {
		if hvBuildNamePattern.MatchString(name) {
			return name
		}
		return hvBuildCleanName(name)
	}
	// What the read recorded about each switch: type, whether the host
	// shares it, its uplinks and their speeds. Reads made before switches
	// were recorded have none, and every switch is then drafted as before.
	type switchFacts struct {
		kind       string
		management bool
		uplinks    int
		speeds     []int
	}
	facts := map[string]*switchFacts{}
	for _, record := range hosts {
		d := record.Host.Details
		if d == nil {
			continue
		}
		for _, sw := range d.Switches {
			kind := hypervSwitchType(sw.Kind)
			if kind == "" {
				continue
			}
			key := strings.ToLower(sw.Name)
			f := facts[key]
			if f == nil {
				f = &switchFacts{kind: kind}
				facts[key] = f
			}
			if strings.Contains(sw.Kind, "shared with the host") {
				f.management = true
			}
			if len(sw.Uplinks) > f.uplinks {
				f.uplinks = len(sw.Uplinks)
			}
			if len(f.speeds) == 0 {
				for _, nic := range d.PhysicalNICs {
					if strings.EqualFold(nic.Switch, sw.Name) && nic.SpeedMb > 0 {
						f.speeds = append(f.speeds, nic.SpeedMb)
					}
				}
			}
		}
	}
	seenSwitch := map[string]bool{}
	seenNetwork := map[string]bool{}
	skipped := []string{}
	for _, record := range hosts {
		for _, network := range record.Networks {
			sw := strings.TrimSpace(network.Switch)
			if sw == "" {
				sw = network.Name
			}
			f := facts[strings.ToLower(sw)]
			if f != nil && f.kind != "External" {
				if !seenSwitch[strings.ToLower(sw)] {
					seenSwitch[strings.ToLower(sw)] = true
					skipped = append(skipped, sw+" ("+strings.ToLower(f.kind)+")")
				}
				continue
			}
			if !seenSwitch[strings.ToLower(sw)] {
				seenSwitch[strings.ToLower(sw)] = true
				entry := hvBuildSwitch{Name: switchName(sw), From: []string{sw}, ManagementOS: len(plan.Switches) == 0, LoadBalancing: "HyperVPort", MTU: 1500, Uplinks: 2}
				if f != nil {
					entry.ManagementOS = f.management
					if f.uplinks > 0 {
						entry.Uplinks = f.uplinks
					}
					entry.UplinkSpeedsMb = f.speeds
				}
				plan.Switches = append(plan.Switches, entry)
			}
			if seenNetwork[strings.ToLower(network.Name)] {
				continue
			}
			seenNetwork[strings.ToLower(network.Name)] = true
			plan.Networks = append(plan.Networks, hvBuildNetwork{Portgroup: network.Name, SourceVLAN: network.VLAN, Switch: switchName(sw), VLAN: hvBuildVLAN(network.VLAN), VMs: network.VMCount})
		}
	}
	if len(facts) > 0 && len(plan.Switches) > 0 {
		// The host's management adapter goes on the switch the host shared,
		// else on the first switch.
		managed := false
		for _, sw := range plan.Switches {
			managed = managed || sw.ManagementOS
		}
		if !managed {
			plan.Switches[0].ManagementOS = true
		}
	}
	if len(skipped) > 0 {
		plan.Notes = append(plan.Notes, "Internal and private switches are not drafted, because Build Hyper-V hosts makes switches with physical adapters: "+strings.Join(skipped, ", ")+". Make them in Hyper-V Manager on each node if VMs need them.")
	}
	if len(plan.Switches) == 0 {
		plan.Switches = append(plan.Switches, hvBuildSwitch{Name: "SET-Converged", ManagementOS: true, LoadBalancing: "HyperVPort", MTU: 1500, Uplinks: 2})
		plan.Notes = append(plan.Notes, "The recorded hosts list no external virtual switches, so one converged SET switch is suggested.")
	} else {
		names := []string{}
		management := ""
		for _, sw := range plan.Switches {
			names = append(names, sw.Name)
			if sw.ManagementOS && management == "" {
				management = sw.Name
			}
		}
		if len(facts) > 0 {
			plan.Notes = append(plan.Notes, fmt.Sprintf("Each external virtual switch the recorded hosts had (%s) is drafted as a SET switch with the same name and uplink count, so moved VMs find their switch; the management adapter is put on %s. Each node's adapters are ticked by the MAC addresses the read recorded once Read nodes has run.", strings.Join(names, ", "), management))
		} else {
			plan.Notes = append(plan.Notes, fmt.Sprintf("Each virtual switch the recorded hosts had (%s) is drafted as a SET switch with the same name, so moved VMs find their switch; the management adapter is put on %s. This read did not record which switches were external, internal or private or which adapters they used (read the host again with this version to record them): remove any internal or private switch and tick each switch's adapters after Read nodes.", strings.Join(names, ", "), management))
		}
	}
	if len(hosts) > 1 || clusterName != "" {
		plan.HostNICs = append(plan.HostNICs, hvBuildHostNIC{Name: "Cluster", Switch: plan.Switches[0].Name, Role: "cluster"}, hvBuildHostNIC{Name: "LiveMigration", Switch: plan.Switches[0].Name, Role: "livemigration"})
	}

	// Storage: Cluster Shared Volumes and volumes become sizing rows.
	hostNames := []string{}
	for _, record := range hosts {
		hostNames = append(hostNames, record.Name)
		if record.Host.Name != "" && !strings.EqualFold(record.Host.Name, record.Name) {
			hostNames = append(hostNames, record.Host.Name)
		}
	}
	seenStore := map[string]bool{}
	csv := false
	for _, record := range hosts {
		for _, store := range record.Datastores {
			key := strings.ToLower(store.Name)
			if seenStore[key] || !hvBuildDatastoreUsed(store, hostNames) || store.CapacityBytes <= 0 {
				continue
			}
			seenStore[key] = true
			used := store.CapacityBytes - store.FreeBytes
			if used < 0 {
				used = 0
			}
			sizing := hvBuildSizing{Datastore: store.Name, Type: store.Type, CapacityBytes: store.CapacityBytes, UsedBytes: used, SuggestedBytes: hvBuildSuggestedSize(used), Label: "CSV-" + hvBuildCleanName(store.Name), VMs: store.VMCount}
			if strings.Contains(strings.ToLower(store.Type), "csv") {
				csv = true
			} else if store.VMCount == 0 {
				continue
			} else {
				sizing.Note = "A local volume of the recorded host; on a cluster its VMs need room on shared storage."
			}
			plan.Sizing = append(plan.Sizing, sizing)
		}
	}
	sort.Slice(plan.Sizing, func(i, j int) bool { return plan.Sizing[i].Datastore < plan.Sizing[j].Datastore })
	plan.Storage = hvBuildStorage{Kind: "none"}
	if csv {
		plan.Notes = append(plan.Notes, "The recorded cluster kept VMs on Cluster Shared Volumes. Choose iSCSI or Fibre Channel under Storage and give the new nodes access to the same or new LUNs; a Hyper-V read does not say how they were connected.")
	}

	// Nodes keep the recorded names and management addresses: change them
	// for new hardware that runs beside the old hosts.
	for _, record := range hosts {
		node := hvBuildNode{Name: hvBuildShortName(record.Name), Switches: map[string][]string{}, HostIPs: map[string]string{}, Storage: []hvBuildNodeNIC{}}
		for _, sw := range plan.Switches {
			node.Switches[sw.Name] = []string{}
		}
		if d := record.Host.Details; d != nil {
			node.ManagementIP = strings.TrimSpace(d.ManagementIP)
			// The adapters each switch had, by MAC address, so Read nodes
			// ticks the same ones on the rebuilt server.
			for _, sw := range plan.Switches {
				list := []hvBuildSourceNIC{}
				for _, nic := range d.PhysicalNICs {
					if nic.Switch != "" && hvBuildContains(sw.From, nic.Switch) && hvBuildMACPattern.MatchString(nic.MAC) {
						list = append(list, hvBuildSourceNIC{Device: nic.Device, MAC: hvBuildNormalMAC(nic.MAC), SpeedMb: nic.SpeedMb})
					}
				}
				if len(list) > 0 {
					if node.SourceNICs == nil {
						node.SourceNICs = map[string][]hvBuildSourceNIC{}
					}
					node.SourceNICs[sw.Name] = list
				}
			}
		}
		plan.Nodes = append(plan.Nodes, node)
	}
	plan.Notes = append(plan.Notes, "Nodes keep the recorded hosts' names and management addresses, which suits rebuilding them. For new hardware that runs while the old hosts are still up, give each node a new name and address.")

	// Cluster.
	plan.Cluster = hvBuildCluster{Enabled: len(hosts) > 1, Witness: "fileshare", StorageTests: true}
	if csv {
		plan.Cluster.Witness = "disk"
	}
	if clusterName != "" && hvBuildClusterPattern.MatchString(clusterName) {
		plan.Cluster.Name = clusterName
		plan.Notes = append(plan.Notes, "The cluster is named "+clusterName+" as the recorded one was. Use another name while the old cluster still exists.")
	}

	// Host settings: recommended, then what Hyper-V reported.
	plan.Settings = hvBuildRecommendedSettings()
	if d := first.Host.Details; d != nil {
		if d.HyperV != nil {
			if d.HyperV.VMPath != "" {
				plan.Settings.VMPath = d.HyperV.VMPath
			}
			if d.HyperV.VHDPath != "" {
				plan.Settings.VHDPath = d.HyperV.VHDPath
			}
			if v := hvBuildOnOff(d.HyperV.EnhancedSession); v != "" {
				plan.Settings.EnhancedSession = v
			}
			if v := hvBuildOnOff(d.HyperV.NUMASpanning); v != "" {
				plan.Settings.NumaSpanning = v
			}
		}
		if len(d.DNSServers) > 0 {
			plan.Notes = append(plan.Notes, "The recorded host used DNS servers "+strings.Join(d.DNSServers, ", ")+".")
		}
		if d.DefaultGateway != "" {
			plan.Notes = append(plan.Notes, "The recorded host's default gateway was "+d.DefaultGateway+".")
		}
	}
	plan.Suggested = append(plan.Suggested, hvBuildSettingKeys...)
	plan.Notes = append(plan.Notes, "Drafted from the host archive: what "+first.Server+" reported for these hosts when it last listed them ("+first.LastSeen.Local().Format("2006-01-02 15:04")+"). Every value can be changed.")
	if clusterName != "" && len(hosts) > 1 {
		plan.Name = hvBuildCleanName(clusterName)
	} else {
		plan.Name = hvBuildCleanName(hosts[0].Name)
	}
	return plan, nil
}
