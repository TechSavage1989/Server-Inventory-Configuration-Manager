package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// After a restart a plan run against another Hyper-V host connects to it
// again by itself when it can (owner on 3.3.15: "where am i supposed to
// sign in agaqin", "this is convoluted and not intuitive").
func TestPlanHostIsConnectedAgainByItselfWhenItCanBe(t *testing.T) {
	cases := []struct {
		remembered bool
		user       string
		recorded   bool
		want       string
	}{
		{false, "", false, hvAutoCurrent}, // a plan made before the record: try the current sign-in
		{false, "", true, hvAutoCurrent},  // the last connection used the current sign-in
		{false, `EX\admin`, true, ""},     // a typed account that is not remembered: ask for it
		{true, `EX\admin`, true, hvAutoRemembered},
	}
	for _, c := range cases {
		if got := hvRemoteAutoChoice(c.remembered, c.user, c.recorded); got != c.want {
			t.Errorf("hvRemoteAutoChoice(%v, %q, %v) = %q, want %q", c.remembered, c.user, c.recorded, got, c.want)
		}
	}
	now := time.Now()
	if !hvAutoDue(hvAutoTry{}, now, false) || hvAutoDue(hvAutoTry{Running: true}, now, true) {
		t.Fatal("a host never tried must be due, and one being connected must not")
	}
	failed := hvAutoTry{At: now.Add(-time.Minute), Failed: "Access is denied."}
	if hvAutoDue(failed, now, false) || !hvAutoDue(failed, now, true) || !hvAutoDue(failed, now.Add(hvAutoEvery), false) {
		t.Fatal("a failed try waits hvAutoEvery unless Sync now asks again")
	}
	if key := hvRememberKey("HV.example.com"); key != "hyperv:hv.example.com" || hvRememberHost(key) != "hv.example.com" || hvRememberHost("vc.example.com") != "" {
		t.Fatalf("remember key = %q", key)
	}
}

// Every wait text names the host in the form the page reads to show the
// connect fields in place, and never sends the operator to another tool.
func TestPlanHostWaitTextNamesTheHostForThePage(t *testing.T) {
	texts := []string{
		hvRemoteWaitText("192.168.120.45", hvAutoTry{}, ""),
		hvRemoteWaitText("192.168.120.45", hvAutoTry{Running: true}, ""),
		hvRemoteWaitText("192.168.120.45", hvAutoTry{Running: true, User: `EX\admin`}, `EX\admin`),
		hvRemoteWaitText("192.168.120.45", hvAutoTry{Failed: "Access is denied."}, ""),
		hvRemoteWaitText("192.168.120.45", hvAutoTry{}, `EX\admin`),
	}
	for _, text := range texts {
		ok := false
		for _, after := range []string{" below", " with", " again"} {
			if strings.Contains(text, "the Hyper-V host 192.168.120.45"+after) {
				ok = true
			}
		}
		if !ok || strings.Contains(text, "Move VMs") || strings.Contains(text, "New migration") {
			t.Errorf("wait text = %q", text)
		}
	}
	if !strings.Contains(texts[3], "Access is denied") || !strings.Contains(texts[1], "current sign-in") {
		t.Fatalf("texts = %q", texts)
	}
}

func TestPlanHostLastAccountIsKeptWithoutAPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hvremote-last.json")
	last := newHVRemoteLast(path)
	if _, ok := last.User("hv.example.com"); ok {
		t.Fatal("a new store has no hosts")
	}
	if err := last.Note("HV.example.com", ""); err != nil {
		t.Fatal(err)
	}
	if err := last.Note("hv2.example.com", `EX\admin`); err != nil {
		t.Fatal(err)
	}
	again := newHVRemoteLast(path)
	if user, ok := again.User("hv.example.com"); !ok || user != "" {
		t.Fatalf("current sign-in host = %q %v", user, ok)
	}
	if user, ok := again.User("HV2.EXAMPLE.COM"); !ok || user != `EX\admin` {
		t.Fatalf("account host = %q %v", user, ok)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(strings.ToLower(string(raw)), "password") {
		t.Fatal(string(raw))
	}
}

// Sync now wakes the plan's host before saying why the plan waits, so the
// answer can say it is connecting rather than send the operator elsewhere.
func TestSyncNowWakesThePlansHyperVHost(t *testing.T) {
	target := &mbFakeTarget{fail: map[string]error{}}
	runner, now := mbTestRunner(t, target)
	waiting := true
	runner.ready = func(plan *mbPlan) string {
		if waiting {
			return hvRemoteWaitText(plan.Settings.RemoteHost, hvAutoTry{}, "")
		}
		return ""
	}
	woke := []string{}
	runner.wake = func(plan *mbPlan) {
		woke = append(woke, plan.Settings.RemoteHost)
		waiting = false
	}
	plan, err := runner.Create("Remote", "vc.example.com", mbSettings{StartAt: now.Add(time.Hour), SyncMinutes: 30, Concurrency: 1, RemoteHost: "hvclu01.example.com", CopyRoot: `C:\ClusterStorage\Volume1\Copies`, VMFolder: `C:\ClusterStorage\Volume1\VMs`}, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	if hosts := runner.WaitingRemoteHosts(); len(hosts) != 1 || hosts[0] != "hvclu01.example.com" {
		t.Fatalf("waiting hosts = %v", hosts)
	}
	answer, err := runner.SyncRequest(plan.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(woke) != 1 || answer.Waiting != "" || answer.Queued != 1 {
		t.Fatalf("woke %v, answer %+v", woke, answer)
	}
	if hosts := runner.WaitingRemoteHosts(); len(hosts) != 0 {
		t.Fatalf("a connected plan still waits: %v", hosts)
	}
}

// A task wait is a long poll vCenter answers only when the task changes,
// so it must not fail at the 2-minute limit of other calls (MATCHC-DC01 on
// 3.3.15: "context deadline exceeded (Client.Timeout exceeded while
// awaiting headers)" while vCenter's host was short of memory).
func TestVSphereTaskWaitsOutlastTheCallLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "<WaitForUpdatesEx") {
			time.Sleep(300 * time.Millisecond)
		} else if strings.Contains(string(body), "<Slow") {
			time.Sleep(time.Second)
		}
		w.Write(body)
	}))
	defer server.Close()
	client := &http.Client{Transport: &vmSOAPDeadline{next: http.DefaultTransport, call: 100 * time.Millisecond, wait: 5 * time.Second}}
	post := func(body string) (string, error) {
		response, err := client.Post(server.URL, "text/xml", strings.NewReader(body))
		if err != nil {
			return "", err
		}
		defer response.Body.Close()
		data, err := io.ReadAll(response.Body)
		return string(data), err
	}
	if got, err := post(`<soapenv:Body><WaitForUpdatesEx xmlns="urn:vim25"></WaitForUpdatesEx></soapenv:Body>`); err != nil || !strings.Contains(got, "WaitForUpdatesEx") {
		t.Fatalf("long poll: %q %v", got, err)
	}
	if got, err := post(`<RetrieveProperties/>`); err != nil || got != `<RetrieveProperties/>` {
		t.Fatalf("quick call: %q %v", got, err)
	}
	_, err := post(`<Slow/>`)
	if err == nil || !strings.Contains(err.Error(), "did not answer within 100ms") {
		t.Fatalf("slow call error = %v", err)
	}
	// The caller's own context still ends a long poll at once.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	request, _ := http.NewRequestWithContext(ctx, http.MethodPost, server.URL, strings.NewReader(`<WaitForUpdatesEx/>`))
	if _, err := client.Do(request); err == nil {
		t.Fatal("a cancelled long poll answered")
	}
	if !vmSOAPLongPoll([]byte(`<WaitForUpdates xmlns="urn:vim25">`)) || vmSOAPLongPoll([]byte(`<RetrievePropertiesEx>`)) {
		t.Fatal("long poll detection")
	}
}
