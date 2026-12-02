package main

// Tidying a status report before it is drawn (statusreports.go): every
// format gets the same clean model. Environments read twice (a cluster and
// one of its nodes, a vCenter and one of its ESXi hosts) are reported once,
// every environment's sections are grouped under its own name instead of
// repeating the server's address in every title, tables with no rows and
// columns no row fills are left out, and role columns become badges.

import (
	"fmt"
	"strings"
)

// srEnvHostKeys is the hosts an inventory lists, by short lower-case name.
func srEnvHostKeys(inv *vmInventory) map[string]bool {
	out := map[string]bool{}
	for _, h := range inv.Hosts {
		n := strings.ToLower(strings.TrimSpace(h.Name))
		if i := strings.IndexByte(n, '.'); i > 0 && !srLooksLikeIP(n) {
			n = n[:i]
		}
		if n != "" {
			out[n] = true
		}
	}
	return out
}

func srLooksLikeIP(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' && r != ':' {
			return false
		}
	}
	return true
}

// srEnvCovers says whether a holds every host b holds, on the same kind of
// platform, and should be kept in b's place.
func srEnvCovers(a, b *vmInventory) bool {
	if srEnvHyperV(a) != srEnvHyperV(b) {
		return false
	}
	ka, kb := srEnvHostKeys(a), srEnvHostKeys(b)
	if len(kb) == 0 || len(ka) < len(kb) {
		return false
	}
	for h := range kb {
		if !ka[h] {
			return false
		}
	}
	if len(ka) > len(kb) {
		return true
	}
	// The same hosts read twice: keep the one with a cluster, then more
	// VMs, then the newer read, then the first opened.
	if (len(a.Clusters) > 0) != (len(b.Clusters) > 0) {
		return len(a.Clusters) > 0
	}
	if len(a.VMs) != len(b.VMs) {
		return len(a.VMs) > len(b.VMs)
	}
	return a.CollectedAt.After(b.CollectedAt)
}

// srEnvDedupe leaves out every environment another one in the list
// already covers, and returns what it left out.
func srEnvDedupe(envs []*vmInventory) (kept, left []*vmInventory) {
	drop := map[int]bool{}
	for i, b := range envs {
		for j, a := range envs {
			if i == j || drop[j] {
				continue
			}
			if srEnvCovers(a, b) {
				drop[i] = true
				break
			}
		}
	}
	for i, inv := range envs {
		if drop[i] {
			left = append(left, inv)
		} else {
			kept = append(kept, inv)
		}
	}
	return kept, left
}

// srEnvLabel is the name an environment is grouped under: its cluster or
// vCenter rather than the address it was read through.
func srEnvLabel(inv *vmInventory) string {
	if srEnvHyperV(inv) {
		names := map[string]bool{}
		for _, c := range inv.Clusters {
			if c.Name != "" {
				names[c.Name] = true
			}
		}
		if len(names) == 1 {
			for n := range names {
				return "Cluster " + n
			}
		}
		if len(inv.Hosts) == 1 && inv.Hosts[0].Name != "" {
			return "Host " + inv.Hosts[0].Name
		}
		return "Hyper-V " + inv.Server
	}
	if strings.Contains(strings.ToLower(inv.ServerType), "vcenter") {
		return "vCenter " + inv.Server
	}
	if len(inv.Hosts) == 1 && inv.Hosts[0].Name != "" {
		return "ESXi " + inv.Hosts[0].Name
	}
	return inv.Server
}

// srEnvGroupNote is the line under an environment's name.
func srEnvGroupNote(inv *vmInventory) string {
	bits := []string{}
	if inv.ServerType != "" {
		bits = append(bits, inv.ServerType)
	}
	bits = append(bits, "read through "+inv.Server)
	if !inv.CollectedAt.IsZero() {
		bits = append(bits, "at "+srWhen(inv.CollectedAt))
	}
	return strings.Join(bits, ", ")
}

// srEnvTiles are the key numbers of the environments when the report set
// none of its own.
func srEnvTiles(envs []*vmInventory) []srTile {
	hosts, up, vms, on, clusters, stores, nets := 0, 0, 0, 0, 0, 0, 0
	for _, inv := range envs {
		hosts += len(inv.Hosts)
		for _, h := range inv.Hosts {
			if _, tone := srHostState(h); tone == srGood {
				up++
			}
		}
		vms += len(inv.VMs)
		for _, vm := range inv.VMs {
			if srVMOn(vm) {
				on++
			}
		}
		clusters += len(inv.Clusters)
		stores += len(inv.Datastores)
		nets += len(inv.Networks)
	}
	tone := srGood
	if up < hosts {
		tone = srWarn
	}
	out := []srTile{{Value: fmt.Sprint(hosts), Label: "Hosts", Detail: fmt.Sprintf("%d up", up), Tone: tone}}
	if clusters > 0 {
		out = append(out, srTile{Value: fmt.Sprint(clusters), Label: "Clusters"})
	}
	out = append(out, srTile{Value: fmt.Sprint(vms), Label: "VMs", Detail: fmt.Sprintf("%d running", on)},
		srTile{Value: fmt.Sprint(stores), Label: "Storage", Detail: "Datastores, volumes and CSVs"},
		srTile{Value: fmt.Sprint(nets), Label: "Networks"})
	return out
}

// srRoleColumn names columns whose values are roles, drawn as badges.
func srRoleColumn(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	return n == "role" || n == "roles"
}

// srCellEmpty says whether a cell shows nothing.
func srCellEmpty(c srCell) bool {
	return strings.TrimSpace(c.Text) == "" && strings.TrimSpace(c.Sub) == "" && len(c.Badges) == 0
}

// srTidyTable leaves out columns no row fills (never the first) and turns
// role values into badges.
func srTidyTable(t *srTable) {
	if t == nil || len(t.Rows) == 0 || len(t.Columns) < 2 {
		return
	}
	keep := make([]bool, len(t.Columns))
	keep[0] = true
	for _, r := range t.Rows {
		for i, c := range r.Cells {
			if i < len(keep) && !srCellEmpty(c) {
				keep[i] = true
			}
		}
	}
	cols, weights := []string{}, []int{}
	for i, k := range keep {
		if !k {
			continue
		}
		cols = append(cols, t.Columns[i])
		if i < len(t.Weights) {
			weights = append(weights, t.Weights[i])
		}
	}
	for ri := range t.Rows {
		cells := []srCell{}
		for i, c := range t.Rows[ri].Cells {
			if i >= len(keep) || !keep[i] {
				continue
			}
			if srRoleColumn(t.Columns[i]) && c.Text != "" && len(c.Badges) == 0 && c.Tone == "" {
				for _, part := range strings.Split(c.Text, ",") {
					if p := strings.TrimSpace(part); p != "" && !strings.EqualFold(p, "none") {
						c.Badges = append(c.Badges, p)
					}
				}
			}
			cells = append(cells, c)
		}
		t.Rows[ri].Cells = cells
	}
	t.Columns = cols
	if len(weights) == len(cols) {
		t.Weights = weights
	} else {
		t.Weights = nil
	}
}

// srTidy leaves out what would show nothing and fills in each section's
// group. What it leaves out is listed once on the summary.
func srTidy(doc *srDoc) {
	out := []srSection{}
	group, firstEmpty := "", ""
	var first *srSection
	for _, sec := range doc.Sections {
		if sec.Level <= 1 {
			group = sec.Group
		} else if sec.Group == "" {
			sec.Group = group
		}
		blocks := []srBlock{}
		for _, b := range sec.Blocks {
			if b.Kind == "table" {
				if b.Table == nil || len(b.Table.Rows) == 0 {
					if b.Table != nil && firstEmpty == "" {
						firstEmpty = b.Table.Empty
					}
					continue
				}
				srTidyTable(b.Table)
			}
			if b.Kind == "chart" && (b.Chart == nil || len(b.Chart.Bars) == 0) {
				continue
			}
			if (b.Kind == "kv" && len(b.Pairs) == 0) || ((b.Kind == "para" || b.Kind == "note") && strings.TrimSpace(b.Text) == "") {
				continue
			}
			blocks = append(blocks, b)
		}
		sec.Blocks = blocks
		if len(blocks) == 0 {
			if first == nil {
				keep := sec
				first = &keep
			}
			name := sec.Title
			if sec.Group != "" {
				name = sec.Group + ": " + sec.Title
			}
			doc.Omitted = append(doc.Omitted, name)
			continue
		}
		out = append(out, sec)
	}
	if len(out) == 0 && first != nil {
		// Nothing at all to show: say so once rather than an empty report.
		text := firstEmpty
		if text == "" {
			text = "There is nothing to show for what was chosen."
		}
		first.Blocks = []srBlock{{Kind: "note", Text: text}}
		out = append(out, *first)
		doc.Omitted = nil
	}
	doc.Sections = out
}

// srGroups is the report's groups in order, each with its note.
func srGroups(doc srDoc) []srGroup {
	out := []srGroup{}
	seen := map[string]int{}
	for _, s := range doc.Sections {
		if s.Group == "" {
			continue
		}
		if i, ok := seen[s.Group]; ok {
			out[i].Sections++
			continue
		}
		seen[s.Group] = len(out)
		out = append(out, srGroup{Name: s.Group, Note: doc.GroupNotes[s.Group], Tiles: doc.GroupTiles[s.Group], ID: srAnchor("grp-", s.Group), Sections: 1})
	}
	return out
}

type srGroup struct {
	Name     string
	Note     string
	Tiles    []srTile
	ID       string
	Sections int
}

// srEnvLabels names each environment's group, adding the address when two
// would share a name.
func srEnvLabels(envs []*vmInventory) map[*vmInventory]string {
	out := map[*vmInventory]string{}
	count := map[string]int{}
	for _, inv := range envs {
		count[srEnvLabel(inv)]++
	}
	for _, inv := range envs {
		l := srEnvLabel(inv)
		if count[l] > 1 {
			l += " (" + inv.Server + ")"
		}
		out[inv] = l
	}
	return out
}
