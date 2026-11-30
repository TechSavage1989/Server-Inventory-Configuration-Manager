package main

// Acronis Cyber Protect, read through its public REST API (2026-11-29,
// owner's verification spec, capability 6: backup coverage of migrated VMs,
// read-only first, with one approved fix). Everything here only reads,
// except acClient.ApplyPlan, which adds one resource to one protection plan
// (POST /policy_management/v4/applications) and is called only after the
// operator approved that exact plan and resource.
//
// API (developer.acronis.com, Resource and Policy Management API v4):
//   - token: POST <datacenter>/api/2/idp/token, HTTP Basic client ID and
//     secret, form grant_type=client_credentials; answer access_token,
//     expires_on (Unix seconds); tokens last two hours.
//   - GET  /api/resource_management/v4/resources                (items, paging.cursors.after)
//   - GET  /api/resource_management/v4/resources/{id}/attributes (items[].name, kvs[].key/value)
//   - GET  /api/resource_management/v4/resource_statuses         (items[].context, policies[].last_success_run)
//   - GET  /api/policy_management/v4/policies?include_applied_context=true (items[].policy[], context.items)
//   - POST /api/policy_management/v4/applications {policy_id, context:{items:[id]}} -> {issues:[]}
//
// The client secret never leaves this file except to the token request: it
// is not logged, put in an error, saved in a plan or sent to the page. The
// Windows side keeps it in Windows Credential Manager (credman_windows.go).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	acTypeMachine       = "resource.machine"
	acTypeVirtualPrefix = "resource.virtual_machine."
	acKindVMware        = "vm-vmware"
	acKindHyperV        = "vm-hyperv"
	acKindVMOther       = "vm-other"
	acKindAgent         = "agent"
	acKindOther         = "other"
	// acPageLimit is the page size asked for; acMaxPages caps any one list.
	acPageLimit = 200
	acMaxPages  = 200
	// acMaxAttributeReads caps the per-resource attribute reads of one
	// snapshot, so a very large tenant cannot make one read take hours.
	acMaxAttributeReads = 3000
	acAttributeWorkers  = 6
)

// acConnection is what a sign-in needs. Secret stays in memory only.
type acConnection struct {
	Server     string `json:"server"`
	ClientID   string `json:"clientId"`
	Secret     string `json:"-"`
	Thumbprint string `json:"thumbprint,omitempty"`
	// client replaces the HTTP client in tests.
	client *http.Client
}

type acResource struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Kind       string    `json:"kind"`
	ExternalID string    `json:"externalId,omitempty"`
	CreatedAt  time.Time `json:"createdAt,omitempty"`
	Hostname   string    `json:"hostname,omitempty"`
	IPs        []string  `json:"ips,omitempty"`
	MACs       []string  `json:"macs,omitempty"`
	// VMHostType is the agent's hypervisor (vmwesx, mshyperv) when an
	// agent-based machine is itself a VM.
	VMHostType string `json:"vmHostType,omitempty"`
}

type acPlan struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Enabled   bool     `json:"enabled"`
	Resources []string `json:"resources,omitempty"`
}

type acPolicyRun struct {
	PolicyID    string    `json:"policyId,omitempty"`
	Type        string    `json:"type,omitempty"`
	LastRun     time.Time `json:"lastRun,omitempty"`
	LastSuccess time.Time `json:"lastSuccess,omitempty"`
}

type acStatus struct {
	ResourceID string        `json:"resourceId"`
	Aggregate  string        `json:"aggregate,omitempty"`
	Policies   []acPolicyRun `json:"policies,omitempty"`
}

// acSnapshot is one read of the tenant.
type acSnapshot struct {
	Server    string              `json:"server"`
	ReadAt    time.Time           `json:"readAt"`
	Resources []acResource        `json:"resources"`
	Plans     []acPlan            `json:"plans"`
	Statuses  map[string]acStatus `json:"statuses"`
	Warnings  []string            `json:"warnings,omitempty"`
}

// acKindOf sorts a resource type into what coverage needs.
func acKindOf(resourceType string) string {
	t := strings.ToLower(strings.TrimSpace(resourceType))
	switch {
	case t == acTypeMachine:
		return acKindAgent
	case strings.HasPrefix(t, acTypeVirtualPrefix):
		rest := strings.TrimPrefix(t, acTypeVirtualPrefix)
		switch {
		case strings.Contains(rest, "hyperv"):
			return acKindHyperV
		case strings.Contains(rest, "vmw") || strings.Contains(rest, "esx") || strings.Contains(rest, "vmware"):
			return acKindVMware
		}
		return acKindVMOther
	}
	return acKindOther
}

// acKindText is how the page names a resource kind.
func acKindText(kind string) string {
	switch kind {
	case acKindVMware:
		return "VMware VM"
	case acKindHyperV:
		return "Hyper-V VM"
	case acKindVMOther:
		return "virtual machine"
	case acKindAgent:
		return "agent inside the machine"
	}
	return "resource"
}

// acCleanServer accepts a data center URL such as https://eu2-cloud.acronis.com
// (with or without /api) and returns the API base https://host/api.
func acCleanServer(server string) (*url.URL, error) {
	server = strings.TrimSpace(server)
	lower := strings.ToLower(server)
	if strings.Contains(lower, "://") && !strings.HasPrefix(lower, "https://") {
		return nil, errors.New("Acronis is reached only over HTTPS")
	}
	if strings.HasPrefix(lower, "https://") {
		parsed, err := url.Parse(server)
		if err != nil || parsed.Host == "" {
			return nil, errors.New("type the data center address, for example https://eu2-cloud.acronis.com")
		}
		path := strings.TrimSuffix(parsed.Path, "/")
		if path != "" && !strings.EqualFold(path, "/api") {
			return nil, errors.New("type only the data center address, for example https://eu2-cloud.acronis.com")
		}
		server = parsed.Host
	}
	server = strings.TrimSuffix(server, "/")
	if !vmServerPattern.MatchString(server) {
		return nil, errors.New("type the data center address, for example https://eu2-cloud.acronis.com")
	}
	return &url.URL{Scheme: "https", Host: server, Path: "/api"}, nil
}

func acCheckConnection(c acConnection) error {
	if _, err := acCleanServer(c.Server); err != nil {
		return err
	}
	id := strings.TrimSpace(c.ClientID)
	if id == "" || len(id) > 200 || strings.ContainsAny(id, " \t\r\n:") {
		return errors.New("type the API client ID from the Acronis console (Settings > API clients)")
	}
	if c.Secret == "" || len(c.Secret) > 1024 {
		return errors.New("type the API client's secret")
	}
	return nil
}

type acClient struct {
	base     *url.URL
	conn     acConnection
	http     *http.Client
	cert     *vmCertificateError
	mu       sync.Mutex
	token    string
	tokenEnd time.Time
}

func newACClient(c acConnection) (*acClient, error) {
	if err := acCheckConnection(c); err != nil {
		return nil, err
	}
	base, _ := acCleanServer(c.Server)
	client := &acClient{base: base, conn: c}
	client.conn.ClientID = strings.TrimSpace(c.ClientID)
	if c.client != nil {
		client.http = c.client
		return client, nil
	}
	host := base.Hostname()
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       vmTLSConfig(host, vmNormalizeThumbprint(c.Thumbprint), &client.cert),
		ResponseHeaderTimeout: time.Minute,
		DialContext:           (&net.Dialer{Timeout: 20 * time.Second}).DialContext,
	}
	client.http = &http.Client{Transport: transport, Timeout: 2 * time.Minute}
	return client, nil
}

type acHTTPError struct {
	Status  int
	Message string
}

func (e *acHTTPError) Error() string { return e.Message }

func (c *acClient) friendly(err error) error {
	if err == nil {
		return nil
	}
	if c.cert != nil {
		return c.cert
	}
	return err
}

func (c *acClient) signIn(ctx context.Context) error {
	form := url.Values{"grant_type": {"client_credentials"}}
	u := *c.base
	u.Path = "/api/2/idp/token"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	request.SetBasicAuth(c.conn.ClientID, c.conn.Secret)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return c.friendly(fmt.Errorf("Acronis at %s did not answer: %v", c.base.Host, err))
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusForbidden {
		return &acHTTPError{Status: response.StatusCode, Message: "Acronis refused the API client ID or secret (HTTP " + fmt.Sprint(response.StatusCode) + "). Check them in the Acronis console under Settings > API clients."}
	}
	if response.StatusCode != http.StatusOK {
		return &acHTTPError{Status: response.StatusCode, Message: fmt.Sprintf("Acronis answered the sign-in with HTTP %d", response.StatusCode)}
	}
	var answer struct {
		AccessToken string `json:"access_token"`
		ExpiresOn   int64  `json:"expires_on"`
	}
	if json.Unmarshal(raw, &answer) != nil || answer.AccessToken == "" {
		return errors.New("Acronis answered the sign-in without a token")
	}
	end := time.Now().Add(110 * time.Minute)
	if answer.ExpiresOn > 0 {
		if at := time.Unix(answer.ExpiresOn, 0).Add(-5 * time.Minute); at.Before(end) {
			end = at
		}
	}
	c.mu.Lock()
	c.token, c.tokenEnd = answer.AccessToken, end
	c.mu.Unlock()
	return nil
}

func (c *acClient) bearer(ctx context.Context) (string, error) {
	c.mu.Lock()
	token, end := c.token, c.tokenEnd
	c.mu.Unlock()
	if token != "" && time.Now().Before(end) {
		return token, nil
	}
	if err := c.signIn(ctx); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token, nil
}

// do sends one API request (path below /api) and decodes the JSON answer.
// A 401 signs in again once.
func (c *acClient) do(ctx context.Context, method, path string, query url.Values, body interface{}, out interface{}) error {
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.bearer(ctx)
		if err != nil {
			return err
		}
		u := *c.base
		u.Path = "/api" + path
		u.RawQuery = query.Encode()
		var reader io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				return err
			}
			reader = strings.NewReader(string(raw))
		}
		request, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Accept", "application/json")
		if body != nil {
			request.Header.Set("Content-Type", "application/json")
		}
		response, err := c.http.Do(request)
		if err != nil {
			return c.friendly(fmt.Errorf("Acronis at %s did not answer: %v", c.base.Host, err))
		}
		raw, _ := io.ReadAll(io.LimitReader(response.Body, 64<<20))
		response.Body.Close()
		if response.StatusCode == http.StatusUnauthorized && attempt == 0 {
			c.mu.Lock()
			c.token = ""
			c.mu.Unlock()
			continue
		}
		if response.StatusCode == http.StatusForbidden {
			return &acHTTPError{Status: 403, Message: "the Acronis API client may not read " + path + " (HTTP 403); give it the Protection read role"}
		}
		if response.StatusCode < 200 || response.StatusCode > 299 {
			message := acErrorText(raw)
			if message == "" {
				message = fmt.Sprintf("HTTP %d", response.StatusCode)
			}
			return &acHTTPError{Status: response.StatusCode, Message: "Acronis answered " + path + ": " + message}
		}
		if out == nil || len(raw) == 0 {
			return nil
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("Acronis answered %s with something that is not JSON", path)
		}
		return nil
	}
	return errors.New("Acronis kept refusing the token")
}

func acErrorText(raw []byte) string {
	var e struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Domain  string `json:"domain"`
	}
	if json.Unmarshal(raw, &e) != nil {
		return ""
	}
	parts := []string{}
	for _, p := range []string{e.Message, e.Code} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	text := strings.Join(parts, " (") + strings.Repeat(")", len(parts)-1)
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

type acPaging struct {
	Paging struct {
		Cursors struct {
			After string `json:"after"`
		} `json:"cursors"`
	} `json:"paging"`
}

// list reads every page of a list endpoint, handing each page's raw items
// to each.
func (c *acClient) list(ctx context.Context, path string, query url.Values, each func(json.RawMessage) error) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("limit", fmt.Sprint(acPageLimit))
	seen := map[string]bool{}
	for page := 0; page < acMaxPages; page++ {
		var answer struct {
			acPaging
			Items []json.RawMessage `json:"items"`
		}
		if err := c.do(ctx, http.MethodGet, path, query, nil, &answer); err != nil {
			return err
		}
		for _, item := range answer.Items {
			if err := each(item); err != nil {
				return err
			}
		}
		after := answer.Paging.Cursors.After
		if after == "" || len(answer.Items) == 0 || seen[after] {
			return nil
		}
		seen[after] = true
		query.Set("after", after)
	}
	return fmt.Errorf("%s has more than %d pages; the list was cut there", path, acMaxPages)
}

func acTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// acStrings flattens an attribute value (a string, a list or a list of
// objects with address-like fields) into strings.
func acStrings(value interface{}) []string {
	out := []string{}
	switch v := value.(type) {
	case string:
		for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	case []interface{}:
		for _, item := range v {
			out = append(out, acStrings(item)...)
		}
	case map[string]interface{}:
		for _, key := range []string{"address", "ip", "mac", "value"} {
			if inner, ok := v[key]; ok {
				out = append(out, acStrings(inner)...)
			}
		}
	}
	return out
}

func (c *acClient) resources(ctx context.Context) ([]acResource, error) {
	list := []acResource{}
	err := c.list(ctx, "/resource_management/v4/resources", nil, func(raw json.RawMessage) error {
		var item struct {
			ID              string `json:"id"`
			Name            string `json:"name"`
			UserDefinedName string `json:"user_defined_name"`
			Type            string `json:"type"`
			ExternalID      string `json:"external_id"`
			CreatedAt       string `json:"created_at"`
		}
		if json.Unmarshal(raw, &item) != nil || item.ID == "" {
			return nil
		}
		name := item.Name
		if name == "" {
			name = item.UserDefinedName
		}
		list = append(list, acResource{ID: item.ID, Name: name, Type: item.Type, Kind: acKindOf(item.Type), ExternalID: item.ExternalID, CreatedAt: acTime(item.CreatedAt)})
		return nil
	})
	return list, err
}

// attributes fills a resource's host name, addresses and agent hypervisor.
func (c *acClient) attributes(ctx context.Context, r *acResource) error {
	var answer struct {
		Items []struct {
			Name string `json:"name"`
			KVs  []struct {
				Key   string      `json:"key"`
				Value interface{} `json:"value"`
			} `json:"kvs"`
		} `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/resource_management/v4/resources/"+url.PathEscape(r.ID)+"/attributes", nil, nil, &answer); err != nil {
		return err
	}
	acApplyAttributes(r, func(yield func(namespace, key string, value interface{})) {
		for _, item := range answer.Items {
			for _, kv := range item.KVs {
				yield(item.Name, kv.Key, kv.Value)
			}
		}
	})
	return nil
}

func acApplyAttributes(r *acResource, each func(func(namespace, key string, value interface{}))) {
	ips, macs := map[string]bool{}, map[string]bool{}
	each(func(namespace, key string, value interface{}) {
		key = strings.ToLower(key)
		switch key {
		case "ip", "ip_addresses", "ip_address", "residental_addresses", "residential_addresses", "addresses":
			for _, ip := range acStrings(value) {
				if parsed := net.ParseIP(strings.Split(ip, "/")[0]); parsed != nil && !parsed.IsLoopback() && !parsed.IsLinkLocalUnicast() {
					ips[parsed.String()] = true
				}
			}
		case "mac_addresses", "mac", "mac_address":
			for _, mac := range acStrings(value) {
				if m := idNormalizeMAC(mac); m != "" {
					macs[m] = true
				}
			}
		case "hostname", "host_name", "fqdn":
			if s := acStrings(value); len(s) > 0 && r.Hostname == "" {
				r.Hostname = s[0]
			}
		case "vm_host_type":
			if s := acStrings(value); len(s) > 0 {
				r.VMHostType = s[0]
			}
		case "name":
			if s, ok := value.(string); ok && strings.EqualFold(namespace, "default") && r.Hostname == "" && r.Kind == acKindAgent {
				r.Hostname = strings.TrimSpace(s)
			}
		}
	})
	r.IPs, r.MACs = idSortedKeys(ips), idSortedKeys(macs)
}

func (c *acClient) plans(ctx context.Context) ([]acPlan, error) {
	byID := map[string]*acPlan{}
	order := []string{}
	err := c.list(ctx, "/policy_management/v4/policies", url.Values{"include_applied_context": {"true"}}, func(raw json.RawMessage) error {
		var item struct {
			Policy []struct {
				ID        string   `json:"id"`
				Name      string   `json:"name"`
				Type      string   `json:"type"`
				Enabled   *bool    `json:"enabled"`
				ParentIDs []string `json:"parent_ids"`
			} `json:"policy"`
			Context struct {
				Items []string `json:"items"`
			} `json:"context"`
		}
		if json.Unmarshal(raw, &item) != nil {
			return nil
		}
		// The first policy without parents is the plan; children are its
		// parts (backup, antimalware) and share its applied resources.
		for _, p := range item.Policy {
			if p.ID == "" || len(p.ParentIDs) > 0 {
				continue
			}
			plan := byID[p.ID]
			if plan == nil {
				plan = &acPlan{ID: p.ID}
				byID[p.ID] = plan
				order = append(order, p.ID)
			}
			plan.Name, plan.Type = p.Name, p.Type
			plan.Enabled = p.Enabled == nil || *p.Enabled
			have := map[string]bool{}
			for _, id := range plan.Resources {
				have[id] = true
			}
			for _, id := range item.Context.Items {
				if id != "" && !have[id] {
					plan.Resources = append(plan.Resources, id)
					have[id] = true
				}
			}
			break
		}
		return nil
	})
	list := make([]acPlan, 0, len(order))
	for _, id := range order {
		list = append(list, *byID[id])
	}
	return list, err
}

func (c *acClient) statuses(ctx context.Context) (map[string]acStatus, error) {
	out := map[string]acStatus{}
	err := c.list(ctx, "/resource_management/v4/resource_statuses", nil, func(raw json.RawMessage) error {
		var item struct {
			Aggregate struct {
				Status string `json:"status"`
			} `json:"aggregate"`
			Context struct {
				ID string `json:"id"`
			} `json:"context"`
			ResourceID string `json:"resource_id"`
			Policies   []struct {
				ID       string `json:"id"`
				PolicyID string `json:"policy_id"`
				Type     string `json:"type"`
				LastRun  string `json:"last_run"`
				Success  string `json:"last_success_run"`
			} `json:"policies"`
		}
		if json.Unmarshal(raw, &item) != nil {
			return nil
		}
		id := item.Context.ID
		if id == "" {
			id = item.ResourceID
		}
		if id == "" {
			return nil
		}
		status := out[id]
		status.ResourceID, status.Aggregate = id, item.Aggregate.Status
		for _, p := range item.Policies {
			pid := p.PolicyID
			if pid == "" {
				pid = p.ID
			}
			status.Policies = append(status.Policies, acPolicyRun{PolicyID: pid, Type: p.Type, LastRun: acTime(p.LastRun), LastSuccess: acTime(p.Success)})
		}
		out[id] = status
		return nil
	})
	return out, err
}

// Snapshot reads resources, plans and protection statuses, and the
// attributes of every machine and VM resource. A failed attribute read or
// status list is a warning; failed resource or plan lists fail the read.
func (c *acClient) Snapshot(ctx context.Context) (*acSnapshot, error) {
	snap := &acSnapshot{Server: c.base.Host, ReadAt: time.Now().UTC(), Statuses: map[string]acStatus{}}
	resources, err := c.resources(ctx)
	if err != nil {
		return nil, err
	}
	plans, err := c.plans(ctx)
	if err != nil {
		return nil, err
	}
	snap.Plans = plans
	if statuses, err := c.statuses(ctx); err != nil {
		snap.Warnings = append(snap.Warnings, "Last backup times could not be read: "+err.Error())
	} else {
		snap.Statuses = statuses
	}
	wanted := []int{}
	for index := range resources {
		if k := resources[index].Kind; k == acKindAgent || k == acKindVMware || k == acKindHyperV || k == acKindVMOther {
			wanted = append(wanted, index)
		}
	}
	if len(wanted) > acMaxAttributeReads {
		snap.Warnings = append(snap.Warnings, fmt.Sprintf("Addresses were read for the first %d of %d machines; the rest are matched by name only.", acMaxAttributeReads, len(wanted)))
		wanted = wanted[:acMaxAttributeReads]
	}
	var mu sync.Mutex
	failed := 0
	work := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < acAttributeWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range work {
				if err := c.attributes(ctx, &resources[index]); err != nil {
					mu.Lock()
					failed++
					mu.Unlock()
				}
			}
		}()
	}
	for _, index := range wanted {
		if ctx.Err() != nil {
			break
		}
		work <- index
	}
	close(work)
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if failed > 0 {
		snap.Warnings = append(snap.Warnings, fmt.Sprintf("Addresses of %d machines could not be read; they are matched by name only.", failed))
	}
	sort.SliceStable(resources, func(i, j int) bool { return strings.ToLower(resources[i].Name) < strings.ToLower(resources[j].Name) })
	snap.Resources = resources
	return snap, nil
}

// ApplyPlan adds one resource to one protection plan. It is the only
// change this client makes, and runs only after the operator approved it.
// Issues Acronis reports (for example a plan that does not suit the
// resource) are returned as an error.
func (c *acClient) ApplyPlan(ctx context.Context, planID, resourceID string) error {
	if planID == "" || resourceID == "" {
		return errors.New("choose the plan and the VM")
	}
	body := map[string]interface{}{"policy_id": planID, "context": map[string]interface{}{"items": []string{resourceID}}}
	var answer struct {
		Issues []json.RawMessage `json:"issues"`
	}
	if err := c.do(ctx, http.MethodPost, "/policy_management/v4/applications", nil, body, &answer); err != nil {
		return err
	}
	if len(answer.Issues) > 0 {
		texts := []string{}
		for _, issue := range answer.Issues {
			if text := acErrorText(issue); text != "" {
				texts = append(texts, text)
			} else {
				texts = append(texts, strings.TrimSpace(string(issue)))
			}
		}
		return errors.New("Acronis reported: " + strings.Join(texts, "; "))
	}
	return nil
}
