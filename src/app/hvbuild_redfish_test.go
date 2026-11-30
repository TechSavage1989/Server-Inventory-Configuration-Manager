package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// hvFakeRedfish is a controller built from the DMTF Redfish schema, shaped
// like iDRAC (virtual media under the manager, InsertMedia action) or iLO
// (HPE vendor, PATCH-only virtual media).
type hvFakeRedfish struct {
	mu       sync.Mutex
	vendor   string
	power    string
	patch    bool
	inserted map[string]string
	boot     string
	resets   []string
	calls    []string
	etagSeen string
	user     string
}

func (f *hvFakeRedfish) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		user, password, ok := r.BasicAuth()
		if !ok || user != "root" || password != "calvin-2026" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.user = user
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		body := map[string]any{}
		if r.Body != nil {
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &body)
		}
		slot := func(id string) map[string]any {
			s := map[string]any{"Id": id, "Name": "Virtual " + id, "MediaTypes": []string{"CD", "DVD"}, "Inserted": f.inserted[id] != "", "Image": f.inserted[id]}
			if !f.patch {
				s["Actions"] = map[string]any{"#VirtualMedia.InsertMedia": map[string]any{"target": "/redfish/v1/Managers/1/VirtualMedia/" + id + "/Actions/VirtualMedia.InsertMedia"}}
			}
			return s
		}
		send := func(v any) { w.Header().Set("ETag", `W/"7"`); _ = json.NewEncoder(w).Encode(v) }
		switch r.Method + " " + r.URL.Path {
		case "GET /redfish/v1/":
			send(map[string]any{"Vendor": f.vendor, "Systems": map[string]any{"@odata.id": "/redfish/v1/Systems"}, "Managers": map[string]any{"@odata.id": "/redfish/v1/Managers"}})
		case "GET /redfish/v1/Systems":
			send(map[string]any{"Members": []any{map[string]any{"@odata.id": "/redfish/v1/Systems/1"}}})
		case "GET /redfish/v1/Systems/1":
			send(map[string]any{"Manufacturer": "Example", "Model": "R760", "SerialNumber": "SN123", "PowerState": f.power,
				"Boot":    map[string]any{"BootSourceOverrideTarget": f.boot, "BootSourceOverrideEnabled": map[bool]string{true: "Once", false: "Disabled"}[f.boot == "Cd"], "BootSourceOverrideTarget@Redfish.AllowableValues": []string{"None", "Pxe", "Cd", "Hdd"}},
				"Actions": map[string]any{"#ComputerSystem.Reset": map[string]any{"target": "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset", "ResetType@Redfish.AllowableValues": []string{"On", "ForceOff", "GracefulShutdown", "GracefulRestart", "ForceRestart"}}}})
		case "GET /redfish/v1/Managers":
			send(map[string]any{"Members": []any{map[string]any{"@odata.id": "/redfish/v1/Managers/1"}}})
		case "GET /redfish/v1/Managers/1":
			send(map[string]any{"VirtualMedia": map[string]any{"@odata.id": "/redfish/v1/Managers/1/VirtualMedia"}})
		case "GET /redfish/v1/Managers/1/VirtualMedia":
			send(map[string]any{"Members": []any{map[string]any{"@odata.id": "/redfish/v1/Managers/1/VirtualMedia/CD1"}, map[string]any{"@odata.id": "/redfish/v1/Managers/1/VirtualMedia/CD2"}}})
		case "GET /redfish/v1/Managers/1/VirtualMedia/CD1":
			send(slot("CD1"))
		case "GET /redfish/v1/Managers/1/VirtualMedia/CD2":
			send(slot("CD2"))
		case "POST /redfish/v1/Managers/1/VirtualMedia/CD1/Actions/VirtualMedia.InsertMedia", "POST /redfish/v1/Managers/1/VirtualMedia/CD2/Actions/VirtualMedia.InsertMedia", "PATCH /redfish/v1/Managers/1/VirtualMedia/CD1", "PATCH /redfish/v1/Managers/1/VirtualMedia/CD2":
			id := "CD1"
			if strings.Contains(r.URL.Path, "CD2") {
				id = "CD2"
			}
			if body["WriteProtected"] != true {
				t.Error("media must be inserted read only")
			}
			f.inserted[id], _ = body["Image"].(string)
			w.WriteHeader(http.StatusNoContent)
		case "PATCH /redfish/v1/Systems/1":
			f.etagSeen = r.Header.Get("If-Match")
			boot, _ := body["Boot"].(map[string]any)
			if boot["BootSourceOverrideEnabled"] != "Once" {
				t.Error("boot override must be once")
			}
			f.boot, _ = boot["BootSourceOverrideTarget"].(string)
			w.WriteHeader(http.StatusNoContent)
		case "POST /redfish/v1/Systems/1/Actions/ComputerSystem.Reset":
			kind, _ := body["ResetType"].(string)
			f.resets = append(f.resets, kind)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"no such resource"}}`))
		}
	})
}

func hvStartFakeRedfish(t *testing.T, fake *hvFakeRedfish) (string, string) {
	server := httptest.NewTLSServer(fake.handler(t))
	t.Cleanup(server.Close)
	sum := sha256.Sum256(server.Certificate().Raw)
	return strings.TrimPrefix(server.URL, "https://"), hex.EncodeToString(sum[:])
}

func TestRedfishAttachesBothISOsAndBootsOnceFromCD(t *testing.T) {
	fake := &hvFakeRedfish{vendor: "Dell", power: "Off", inserted: map[string]string{}}
	address, thumb := hvStartFakeRedfish(t, fake)
	client, err := newHVRedfish(address, "root", "calvin-2026", thumb)
	if err != nil {
		t.Fatal(err)
	}
	view, err := client.Read(context.Background())
	if err != nil || len(view.Slots) != 2 || view.Power != "Off" || view.Serial != "SN123" {
		t.Fatal(err, view)
	}
	request := hvRedfishRequest{WindowsMedia: `\\files.example.com\iso\WindowsServer2025.iso`, AnswerMedia: `\\files.example.com\iso\SIMM-FirstBoot-HV-NODE02.iso`, Power: "on", ShareUser: "EXAMPLE\\isoreader", SharePass: "share-secret"}
	plan := hvRedfishPlanFor(view, request)
	if len(plan.Blocks) != 0 || len(plan.Changes) != 4 || plan.Hash == "" {
		t.Fatalf("plan %+v", plan)
	}
	for _, change := range plan.Changes {
		if strings.Contains(change, "share-secret") {
			t.Fatal("a password is in the change list")
		}
	}
	done, err := client.Apply(context.Background(), view, plan, request)
	if err != nil || len(done) != 4 {
		t.Fatal(err, done)
	}
	if fake.inserted["CD1"] != "//files.example.com/iso/WindowsServer2025.iso" || fake.inserted["CD2"] != "//files.example.com/iso/SIMM-FirstBoot-HV-NODE02.iso" {
		t.Fatal("inserted", fake.inserted)
	}
	if fake.boot != "Cd" || fake.etagSeen != `W/"7"` || strings.Join(fake.resets, ",") != "On" {
		t.Fatal("boot", fake.boot, fake.etagSeen, fake.resets)
	}
	// Read again: everything is in place, nothing more to do.
	view, _ = client.Read(context.Background())
	again := hvRedfishPlanFor(view, hvRedfishRequest{WindowsMedia: request.WindowsMedia, AnswerMedia: request.AnswerMedia})
	if len(again.Changes) != 0 || len(again.Met) != 3 {
		t.Fatalf("second plan %+v", again)
	}
}

func TestRedfishNeverEjectsForcesOrTrustsAnUnknownCertificate(t *testing.T) {
	fake := &hvFakeRedfish{vendor: "Dell", power: "On", inserted: map[string]string{"CD1": "//other/iso/old.iso", "CD2": "//other/iso/tools.iso"}}
	address, thumb := hvStartFakeRedfish(t, fake)
	if _, err := newHVRedfish(address, "root", "calvin-2026", ""); err != nil {
		t.Fatal(err)
	}
	untrusted, _ := newHVRedfish(address, "root", "calvin-2026", strings.Repeat("ab", 32))
	if _, err := untrusted.Read(context.Background()); err == nil {
		t.Fatal("a certificate with another thumbprint was trusted")
	} else {
		var certErr *vmCertificateError
		if !errors.As(err, &certErr) {
			t.Fatal("expected the certificate to be shown for a decision:", err)
		}
	}
	client, _ := newHVRedfish(address, "root", "calvin-2026", thumb)
	view, err := client.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	plan := hvRedfishPlanFor(view, hvRedfishRequest{WindowsMedia: `\\files.example.com\iso\WS.iso`, Power: "on"})
	if len(plan.Blocks) < 2 || !strings.Contains(strings.Join(plan.Blocks, " "), "never ejects") {
		t.Fatalf("busy slots and power on while on must block: %+v", plan.Blocks)
	}
	if _, err := client.Apply(context.Background(), view, hvRedfishPlan{}, hvRedfishRequest{}); err != nil {
		t.Fatal(err)
	}
	for _, call := range fake.calls {
		if strings.HasPrefix(call, "POST") || strings.HasPrefix(call, "PATCH") || strings.HasPrefix(call, "DELETE") {
			t.Fatal("a blocked plan changed something:", call)
		}
	}
	restart := hvRedfishPlanFor(hvRedfishView{Power: "On", ResetTypes: []string{"ForceRestart"}}, hvRedfishRequest{WindowsMedia: "https://files.example.com/WS.iso", Power: "restart"})
	if !strings.Contains(strings.Join(restart.Blocks, " "), "never forces") {
		t.Fatal("only a graceful restart may be used:", restart.Blocks)
	}
	bad, _ := newHVRedfish(address, "root", "wrong", thumb)
	if _, err := bad.Read(context.Background()); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatal("wrong password:", err)
	}
}

func TestRedfishOnILOUsesHTTPAndPatch(t *testing.T) {
	fake := &hvFakeRedfish{vendor: "HPE", power: "Off", patch: true, inserted: map[string]string{}}
	address, thumb := hvStartFakeRedfish(t, fake)
	client, _ := newHVRedfish(address, "root", "calvin-2026", thumb)
	view, err := client.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if plan := hvRedfishPlanFor(view, hvRedfishRequest{WindowsMedia: `\\files.example.com\iso\WS.iso`}); len(plan.Blocks) == 0 {
		t.Fatal("iLO cannot attach from a share; it must block")
	}
	request := hvRedfishRequest{WindowsMedia: "https://files.example.com/iso/WS.iso", AnswerMedia: "https://files.example.com/iso/answer.iso"}
	plan := hvRedfishPlanFor(view, request)
	if _, err := client.Apply(context.Background(), view, plan, request); err != nil {
		t.Fatal(err)
	}
	if fake.inserted["CD1"] != request.WindowsMedia || len(fake.resets) != 0 {
		t.Fatal(fake.inserted, fake.resets)
	}
}
