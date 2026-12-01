package main

import (
	"strings"
	"testing"
)

func TestLinuxFixupNICsComeFromTheRecordedSettings(t *testing.T) {
	vm := vmMachine{Name: "WEB-LNX", GuestOS: "Ubuntu Linux (64-bit)", NICs: []vmNIC{
		{MAC: "00:50:56:AA:BB:CC", MACInGuest: "00:50:56:aa:bb:cc", StaticAddresses: []string{"192.0.2.20/24", "fe80::1/64"}, Gateways: []string{"fe80::1", "192.0.2.1"}, DNSServers: []string{"192.0.2.53", "2001:db8::53"}, DNSSuffix: "example.com"},
		{MAC: "00-50-56-11-22-33", DHCP: true, Gateways: []string{"10.0.0.1"}},
		{MAC: "not a mac"},
	}}
	nics := lxNICsFor(vm, []string{"00:15:5D:01:02:03", "00:50:56:11:22:33"})
	if len(nics) != 2 {
		t.Fatalf("nics: %+v", nics)
	}
	first := nics[0]
	if first.OldMAC != "00:50:56:aa:bb:cc" || first.NewMAC != "00:15:5d:01:02:03" || strings.Join(first.Addresses, ",") != "192.0.2.20/24" || first.Gateway != "192.0.2.1" || strings.Join(first.DNS, ",") != "192.0.2.53" || first.Suffix != "example.com" {
		t.Fatalf("first: %+v", first)
	}
	if second := nics[1]; second.OldMAC != "00:50:56:11:22:33" || second.NewMAC != "" || second.Gateway != "" || len(second.Addresses) != 0 {
		t.Fatalf("second (DHCP, same MAC): %+v", second)
	}
	if lxFirstAddress(nics) != "192.0.2.20" || !lxIsLinux(vm) || lxIsLinux(vmMachine{GuestOS: "Microsoft Windows Server 2022 (64-bit)"}) {
		t.Fatal("address or family")
	}
}

func TestLinuxFixupScriptQuotesAndChecksEveryValue(t *testing.T) {
	good := lxFixupOptions{Mode: lxModeFixup, VM: "WEB'01", RemoveTools: true, Restart: true, NICs: []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Addresses: []string{"192.0.2.20/24"}, Gateway: "192.0.2.1", DNS: []string{"192.0.2.53"}, Suffix: "corp.example.com"}}, Stamp: "20261130-120000"}
	script, err := lxFixupScript(good)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\tSIMM_MODE='fixup'\n", "\tSIMM_NICS='00:50:56:aa:bb:cc||192.0.2.20/24|192.0.2.1|192.0.2.53|corp.example.com'\n", "\tSIMM_REMOVE_TOOLS='1'\n", "\tSIMM_INSTALL_DAEMONS='0'\n", "if [ \"${SIMM_INNER:-0}\" != 1 ]; then\n"} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q", want)
		}
	}
	if !strings.HasSuffix(script, lxFixupBody) || strings.Contains(script[:len(script)-len(lxFixupBody)], "WEB") {
		t.Fatal("the header carries more than the settings")
	}
	if lxShQuote("a'b") != `'a'\''b'` {
		t.Fatal("quote")
	}
	bad := []lxFixupOptions{
		{Mode: "rm -rf"},
		{Mode: lxModeOffline, Disk: "/dev/sdb; reboot"},
		{Mode: lxModeOffline, Disk: "/dev/../etc"},
		{Mode: lxModeFixup, Disk: "/dev/sdb"},
		{Mode: lxModeFixup, NICs: []lxNIC{{OldMAC: "00:50:56:aa:bb:cc'"}}},
		{Mode: lxModeFixup, NICs: []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Addresses: []string{"192.0.2.20/24|x"}}}},
		{Mode: lxModeFixup, NICs: []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Gateway: "$(id)"}}},
		{Mode: lxModeFixup, NICs: []lxNIC{{OldMAC: "00:50:56:aa:bb:cc", Suffix: "a b"}}},
		{Mode: lxModeFixup, Stamp: "now"},
	}
	for _, options := range bad {
		if _, err := lxFixupScript(options); err == nil {
			t.Fatalf("accepted %+v", options)
		}
	}
	if _, err := lxFixupScript(lxFixupOptions{Mode: lxModeOffline, Disk: "/dev/sdb"}); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxFixupLinesAddUpToAState(t *testing.T) {
	lines := []string{"SIMM-STEP\tDetect\tdone\tRocky Linux 9 (rhel family) on hyperv.", "SIMM-LOG\tNot mounted: /data", "SIMM-STEP\tVMware Tools\tbogus\tx", "SIMM-RESTART", "plain output"}
	steps := []guestAutoFixStep{}
	logs, restart := 0, false
	for _, line := range lines {
		parsed := lxParseLine(line)
		switch {
		case parsed.Step != nil:
			steps = append(steps, *parsed.Step)
		case parsed.Restart:
			restart = true
		default:
			logs++
		}
	}
	if len(steps) != 2 || steps[1].Status != "warning" || logs != 2 || !restart {
		t.Fatalf("steps %+v logs %d restart %v", steps, logs, restart)
	}
	if lxFixupState(steps) != guestFixWarning || lxFixupState(nil) != guestFixFailed {
		t.Fatal("state")
	}
	steps = append(steps, guestAutoFixStep{Step: "Hyper-V drivers", Status: "failed", Message: "dracut failed."})
	if state := lxFixupState(steps); state != guestFixFailed {
		t.Fatal(state)
	}
	if message := lxFixupSummary("WEB01", lxModeFixup, guestFixFailed, steps, false); !strings.Contains(message, "failed at Hyper-V drivers: dracut failed.") {
		t.Fatal(message)
	}
	if message := lxFixupSummary("WEB01", lxModeFixup, guestFixDone, nil, true); !strings.Contains(message, "restarts in one minute") {
		t.Fatal(message)
	}
	if lxNormalizeMAC("005056AABBCC") != "00:50:56:aa:bb:cc" || lxNormalizeMAC("00:50:56:aa:bb") != "" {
		t.Fatal("mac")
	}
}

func TestLinuxFixupSplitsOutputIntoLinesWithoutThePassword(t *testing.T) {
	got := []string{}
	writer := &lxLineWriter{line: func(s string) { got = append(got, s) }, scrub: func(s string) string { return replSSHScrub(s, "Secr3t!") }}
	writer.Write([]byte("SIMM-STEP\tDetect\tdone\tok\npartial "))
	writer.Write([]byte("Secr3t! line\nlast"))
	writer.Flush()
	if strings.Join(got, "|") != "SIMM-STEP\tDetect\tdone\tok|partial ******** line|last" {
		t.Fatalf("%q", got)
	}
	if lxSudoProblem("web01", "Sorry, user simm is not in the sudoers file.") == "" || lxSudoProblem("web01", "fine") != "" {
		t.Fatal("sudo")
	}
}
