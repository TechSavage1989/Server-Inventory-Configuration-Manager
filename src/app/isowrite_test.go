package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestWriteISOHasBothNameTrees(t *testing.T) {
	var out bytes.Buffer
	big := bytes.Repeat([]byte("x"), 5000)
	files := []isoFile{
		{Path: "Autounattend.xml", Data: []byte("<unattend/>")},
		{Path: "SIMM-FirstBoot/SetupComplete.cmd", Data: []byte("@echo off\r\n")},
		{Path: "SIMM-FirstBoot/FirstBoot.ps1", Data: big},
		{Path: "SIMM-FirstBoot/Empty.txt", Data: nil},
	}
	if err := writeISO(&out, "SIMM-HV-HOST02", files, time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	image := out.Bytes()
	if len(image)%isoSector != 0 || string(image[16*isoSector+1:16*isoSector+6]) != "CD001" || image[17*isoSector] != 2 || image[18*isoSector] != 255 {
		t.Fatal("volume descriptors are wrong")
	}
	if !bytes.Contains(image, jolietName("Autounattend.xml")) || !bytes.Contains(image, []byte("AUTOUNATTEND.XML;1")) || !bytes.Contains(image, big) {
		t.Fatal("names or data are missing")
	}
	if dir := os.Getenv("SIMM_ISO_OUT"); dir != "" {
		os.WriteFile(dir+"/test.iso", image, 0o644)
	}
	for _, bad := range []string{"../x", "/abs", "a/b/c/d/e/f", "x:y"} {
		if err := writeISO(&bytes.Buffer{}, "x", []isoFile{{Path: bad}}, time.Time{}); err == nil {
			t.Fatalf("%s was accepted", bad)
		}
	}
	if err := writeISO(&bytes.Buffer{}, "x", []isoFile{{Path: "a.txt"}, {Path: "A.TXT"}}, time.Time{}); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatal("a duplicate was accepted")
	}
}
