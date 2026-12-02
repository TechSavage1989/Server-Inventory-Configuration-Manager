package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestConsoleFindsAClusteredVMOnTheNodeThatOwnsIt(t *testing.T) {
	if !consoleVMNotOnHost(errors.New("Hyper-V on HV-HOST01 has no VM with this ID. It may have moved to another host.")) {
		t.Fatal("the helper's not-here answer was not recognised")
	}
	if consoleVMNotOnHost(errors.New("Could not connect to HV-HOST01")) || consoleVMNotOnHost(nil) {
		t.Fatal("another error was taken as not here")
	}
	nodes := []hvRemoteNode{{Name: "HV-HOST01", State: "Up"}, {Name: "HV-HOST02", State: "Up"}, {Name: "HV-HOST03", State: "Down"}, {Name: "HV-HOST04", State: "Up"}}
	got := consoleOwnerCandidates([]string{"hv-host01.example.com"}, "HV-HOST02", nodes)
	if want := []string{"HV-HOST02", "HV-HOST04"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("candidates %v, want %v", got, want)
	}
	if got := consoleOwnerCandidates([]string{"HV-HOST01", "HV-HOST02"}, "hv-host02", nodes); !reflect.DeepEqual(got, []string{"HV-HOST04"}) {
		t.Fatalf("a tried owner was tried again: %v", got)
	}
	if node, here := consoleOwnerFromLocate([]string{"noise", "NODE HV-HOST02"}); node != "HV-HOST02" || here {
		t.Fatalf("locate answer %q %v", node, here)
	}
	if _, here := consoleOwnerFromLocate([]string{"HERE"}); !here {
		t.Fatal("HERE was not read")
	}
	if node, here := consoleOwnerFromLocate([]string{"NOTFOUND"}); node != "" || here {
		t.Fatal("NOTFOUND gave a node")
	}
}
