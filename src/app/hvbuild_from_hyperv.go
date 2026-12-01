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
	seenSwitch := map[string]bool{}
	seenNetwork := map[string]bool{}
	for _, record := range hosts {
		for _, network := range record.Networks {
			sw := strings.TrimSpace(network.Switch)
			if sw == "" {
				sw = network.Name
			}
			if !seenSwitch[strings.ToLower(sw)] {
				seenSwitch[strings.ToLower(sw)] = true
				plan.Switches = append(plan.Switches, hvBuildSwitch{Name: switchName(sw), From: []string{sw}, ManagementOS: len(plan.Switches) == 0, LoadBalancing: "HyperVPort", MTU: 1500, Uplinks: 2})
			}
			if seenNetwork[strings.ToLower(network.Name)] {
				continue
			}
			seenNetwork[strings.ToLower(network.Name)] = true
			plan.Networks = append(plan.Networks, hvBuildNetwork{Portgroup: network.Name, SourceVLAN: network.VLAN, Switch: switchName(sw), VLAN: hvBuildVLAN(network.VLAN), VMs: network.VMCount})
		}
	}
	if len(plan.Switches) == 0 {
		plan.Switches = append(plan.Switches, hvBuildSwitch{Name: "SET-Converged", ManagementOS: true, LoadBalancing: "HyperVPort", MTU: 1500, Uplinks: 2})
		plan.Notes = append(plan.Notes, "The recorded hosts list no virtual switches, so one converged SET switch is suggested.")
	} else {
		names := []string{}
		for _, sw := range plan.Switches {
			names = append(names, sw.Name)
		}
		plan.Notes = append(plan.Notes, fmt.Sprintf("Each virtual switch the recorded hosts had (%s) is drafted as a SET switch with the same name, so moved VMs find their switch; the management adapter is put on %s. A Hyper-V read does not say which switches were external, internal or private or which adapters they used: remove any internal or private switch and tick each switch's adapters after Read nodes.", strings.Join(names, ", "), plan.Switches[0].Name))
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
		if record.Host.Details != nil {
			node.ManagementIP = strings.TrimSpace(record.Host.Details.ManagementIP)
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
