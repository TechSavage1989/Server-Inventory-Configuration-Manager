//go:build windows

package main

import (
	"strings"
	"testing"
)

// The room script runs on this computer, only reads, and says whether it
// could read the Shielded VM local certificates store.
func TestRoomScriptReadsThisComputer(t *testing.T) {
	out, err := vmRunPowerShell(mbRoomScript("[Console]::Out.WriteLine(%s)"))
	room, perr := mbRoomParse(strings.Split(out, "\n"))
	if perr != nil {
		t.Fatalf("%v %v\n%s", perr, err, out)
	}
	if room.Name == "" || room.TotalMB <= 0 || room.CPUs <= 0 || !room.GuardiansRead {
		t.Fatalf("%+v\n%s", room, out)
	}
}
