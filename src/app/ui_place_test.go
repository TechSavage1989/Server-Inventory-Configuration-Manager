package main

import (
	"os"
	"strings"
	"testing"
)

func TestUIPlaceSavesAndLoadsOneObject(t *testing.T) {
	dir := t.TempDir()
	if got := string(loadUIPlace(dir)); got != "{}" {
		t.Fatalf("missing file: %s", got)
	}
	place := `{"schema":1, "top":"discovery","inv":{"vc01.example.com|vCenter Server":{"view":"vms","open":{"dc:DC\u0000x":true}}}}`
	if err := saveUIPlace(dir, []byte(place)); err != nil {
		t.Fatal(err)
	}
	got := string(loadUIPlace(dir))
	if !strings.Contains(got, `"view":"vms"`) || strings.Contains(got, "\n") || !strings.Contains(got, `\u0000`) {
		t.Fatalf("saved place: %s", got)
	}
	for _, bad := range []string{``, `[]`, `null`, `"x"`, `{"a":1} {"b":2}`, `{"a":`} {
		if err := saveUIPlace(dir, []byte(bad)); err == nil {
			t.Fatalf("%q was accepted", bad)
		}
	}
	if err := saveUIPlace(dir, []byte(`{"x":"`+strings.Repeat("a", uiPlaceLimit)+`"}`)); err == nil {
		t.Fatal("an oversized place was accepted")
	}
	if got2 := string(loadUIPlace(dir)); got2 != got {
		t.Fatalf("a refused save changed the file: %s", got2)
	}
	if err := os.WriteFile(uiPlacePath(dir), []byte("{damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := string(loadUIPlace(dir)); got != "{}" {
		t.Fatalf("damaged file: %s", got)
	}
}
