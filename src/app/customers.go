package main

// Customers and sites (2026-11-30, owner: build the comparison report's UX
// improvements; idea 1, "Tag plans, jobs and discovery tabs with a customer,
// then filter All jobs and servers, the activity strip and reports by it,
// with the worst state shown on each customer").
//
// A customer is a label the operator gives to three kinds of owner: a
// Migration plan (by its ID), a replication agent (by its ID, so every job
// of that server follows it) and a Discovery connection (by its server
// name). A plan without its own label takes its inventory server's, so a
// plan made from a tagged vCenter needs nothing more. Labels change nothing
// anywhere: they only group, filter and title. They live in
// Settings\customers.json, a separate file so rollback versions never
// rewrite settings.json.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	customerNameMax    = 64
	customerTagsMax    = 2000
	customerKindPlan   = "plan"
	customerKindAgent  = "agent"
	customerKindServer = "server"
)

type customerTags struct {
	Plans   map[string]string `json:"plans"`
	Agents  map[string]string `json:"agents"`
	Servers map[string]string `json:"servers"` // lower-case server name
}

func newCustomerTags() customerTags {
	return customerTags{Plans: map[string]string{}, Agents: map[string]string{}, Servers: map[string]string{}}
}

// customerTarget names one owner of a label.
type customerTarget struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// customerTagKey is the owner a row's label comes from ("plan:ID",
// "agent:ID" or "server:NAME"), which the page sends back to change it.
func customerTagKey(kind, id string) string { return kind + ":" + id }

func parseCustomerTagKey(key string) (customerTarget, bool) {
	kind, id, found := strings.Cut(key, ":")
	if !found || strings.TrimSpace(id) == "" {
		return customerTarget{}, false
	}
	switch kind {
	case customerKindPlan, customerKindAgent, customerKindServer:
		return customerTarget{Kind: kind, ID: id}, true
	}
	return customerTarget{}, false
}

func cleanCustomerName(name string) string { return cleanProfileText(name, customerNameMax) }

// ForPlan is the plan's own label, else its inventory server's.
func (t customerTags) ForPlan(id, server string) string {
	if name := t.Plans[id]; name != "" {
		return name
	}
	return t.ForServer(server)
}

func (t customerTags) ForAgent(id string) string { return t.Agents[id] }

func (t customerTags) ForServer(server string) string {
	return t.Servers[strings.ToLower(strings.TrimSpace(server))]
}

// Names lists every label in use, sorted without case.
func (t customerTags) Names() []string {
	seen := map[string]string{}
	for _, m := range []map[string]string{t.Plans, t.Agents, t.Servers} {
		for _, name := range m {
			if name != "" {
				if _, ok := seen[strings.ToLower(name)]; !ok {
					seen[strings.ToLower(name)] = name
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for _, name := range seen {
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// customerStore keeps the labels on disk.
type customerStore struct {
	mu   sync.Mutex
	path string
	tags customerTags
	read bool
}

func newCustomerStore(settingsDir string) *customerStore {
	return &customerStore{path: filepath.Join(settingsDir, "customers.json")}
}

func (s *customerStore) loadLocked() {
	if s.read {
		return
	}
	s.read = true
	s.tags = newCustomerTags()
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	var saved customerTags
	if json.Unmarshal(raw, &saved) != nil {
		return
	}
	for dst, src := range map[*map[string]string]map[string]string{&s.tags.Plans: saved.Plans, &s.tags.Agents: saved.Agents, &s.tags.Servers: saved.Servers} {
		for k, v := range src {
			if v = cleanCustomerName(v); v != "" && k != "" {
				(*dst)[k] = v
			}
		}
	}
}

// Snapshot is a copy that callers may keep.
func (s *customerStore) Snapshot() customerTags {
	if s == nil {
		return newCustomerTags()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	out := newCustomerTags()
	for k, v := range s.tags.Plans {
		out.Plans[k] = v
	}
	for k, v := range s.tags.Agents {
		out.Agents[k] = v
	}
	for k, v := range s.tags.Servers {
		out.Servers[k] = v
	}
	return out
}

// Set gives every target the label (an empty name removes it). A name
// spelled like one already in use takes that spelling, so "contoso" and
// "Contoso" stay one customer.
func (s *customerStore) Set(targets []customerTarget, name string) (string, error) {
	name = cleanCustomerName(name)
	if len(targets) == 0 {
		return "", errors.New("Choose what to label.")
	}
	if len(targets) > 500 {
		return "", errors.New("Label at most 500 at once.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	for _, existing := range s.tags.Names() {
		if strings.EqualFold(existing, name) {
			name = existing
			break
		}
	}
	for _, t := range targets {
		id := strings.TrimSpace(t.ID)
		var m map[string]string
		switch t.Kind {
		case customerKindPlan:
			m = s.tags.Plans
		case customerKindAgent:
			m = s.tags.Agents
		case customerKindServer:
			m, id = s.tags.Servers, strings.ToLower(id)
		default:
			return "", errors.New("Only plans, agents and Discovery servers take a customer.")
		}
		if id == "" || len(id) > 512 {
			return "", errors.New("One of the chosen items has no name.")
		}
		if name == "" {
			delete(m, id)
		} else {
			m[id] = name
		}
	}
	if len(s.tags.Plans)+len(s.tags.Agents)+len(s.tags.Servers) > customerTagsMax {
		s.read = false // forget the change
		return "", errors.New("At most 2000 items can carry a customer.")
	}
	raw, err := json.MarshalIndent(s.tags, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return "", err
	}
	if err := replWriteFileAtomic(s.path, raw); err != nil {
		s.read = false
		return "", err
	}
	return name, nil
}

// How bad a state is, worst first: the state a customer shows is its rows'
// worst. Problems come first, then work running, then waiting, then done.
var asStateSeverity = []string{asFailed, asUnreachable, asRolledBack, asBehind, asPaused, asCuttingOver, asTesting, asSeeding, asSyncing, asRunning, asAtCutover, asAgent, asNotConfigured, asInSync, asFinished, asCutOver}

func asStateRank(state string) int {
	for i, s := range asStateSeverity {
		if s == state {
			return i
		}
	}
	return len(asStateSeverity)
}

// asCustomerSummary is one customer's line: how many rows it has, its
// worst state and how many rows are in it.
type asCustomerSummary struct {
	Name      string         `json:"name"` // "" for rows with no customer
	Total     int            `json:"total"`
	Worst     string         `json:"worst"`
	WorstText string         `json:"worstText"`
	WorstN    int            `json:"worstCount"`
	States    map[string]int `json:"states"`
}

// asCustomerSummaries groups rows by customer, customers by name and the
// rows with none last. Nothing is returned when no row has a customer.
func asCustomerSummaries(rows []asRow) []asCustomerSummary {
	by := map[string]*asCustomerSummary{}
	order := []string{}
	any := false
	for _, row := range rows {
		key := strings.ToLower(row.Customer)
		if row.Customer != "" {
			any = true
		}
		c := by[key]
		if c == nil {
			c = &asCustomerSummary{Name: row.Customer, States: map[string]int{}}
			by[key] = c
			order = append(order, key)
		}
		c.Total++
		c.States[row.State]++
		if c.Worst == "" || asStateRank(row.State) < asStateRank(c.Worst) {
			c.Worst = row.State
		}
	}
	if !any {
		return nil
	}
	sort.Slice(order, func(i, j int) bool {
		if (order[i] == "") != (order[j] == "") {
			return order[j] == ""
		}
		return order[i] < order[j]
	})
	out := make([]asCustomerSummary, 0, len(order))
	for _, key := range order {
		c := by[key]
		c.WorstText, c.WorstN = asStateText[c.Worst], c.States[c.Worst]
		out = append(out, *c)
	}
	return out
}
