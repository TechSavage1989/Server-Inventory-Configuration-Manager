package main

// RMM device list for the VM identity map (capability 7). RMM products all
// export their device list as CSV, with different column names, so the
// import finds the columns by name (device or host name, addresses, MACs,
// serial number, system UUID, last seen, ID) and keeps only those. It reads
// the file and changes nothing in the RMM.

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
	"unicode/utf8"
)

const rmmMaxDevices = 20000

var rmmColumns = map[string][]string{
	"name":     {"device name", "devicename", "device", "computer name", "computername", "computer", "name", "display name", "system name", "machine name", "endpoint", "asset name"},
	"hostname": {"hostname", "host name", "dns name", "fqdn", "netbios name"},
	"ip":       {"ip address", "ip addresses", "ip", "lan ip", "internal ip", "local ip", "private ip", "ipv4", "ipv4 address"},
	"mac":      {"mac address", "mac addresses", "mac", "macs", "physical address"},
	"serial":   {"serial number", "serial", "bios serial", "serialnumber", "service tag"},
	"uuid":     {"uuid", "system uuid", "bios uuid", "smbios uuid", "hardware id", "hardware uuid"},
	"seen":     {"last seen", "last check-in", "last checkin", "last check in", "last contact", "last online", "last seen online", "last response", "last logged in", "last boot", "last update"},
	"id":       {"device id", "deviceid", "id", "agent id", "uid", "asset id"},
}

func rmmNormalizeHeader(h string) string {
	h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
	h = strings.NewReplacer("_", " ", "-", " ", "(", " ", ")", " ", ".", " ").Replace(h)
	return strings.Join(strings.Fields(h), " ")
}

// rmmFindColumns maps each field to its column index (-1 when missing).
func rmmFindColumns(header []string) map[string]int {
	out := map[string]int{}
	normal := make([]string, len(header))
	for i, h := range header {
		normal[i] = rmmNormalizeHeader(h)
	}
	for field, names := range rmmColumns {
		out[field] = -1
		for _, want := range names {
			for i, h := range normal {
				if h == want || h == strings.ReplaceAll(want, "-", " ") {
					out[field] = i
					break
				}
			}
			if out[field] >= 0 {
				break
			}
		}
	}
	return out
}

func rmmTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	layouts := []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02", "1/2/2006 3:04:05 PM", "1/2/2006 3:04 PM", "1/2/2006 15:04:05", "1/2/2006 15:04", "1/2/2006", "02/01/2006 15:04:05", "Jan 2, 2006 3:04 PM", "Jan 2, 2006"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}

// rmmParse reads an RMM device export.
func rmmParse(raw []byte) ([]idDevice, []string, error) {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		return nil, nil, errors.New("the file is not UTF-8 text; export the device list from the RMM as CSV")
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	first, err := reader.Read()
	if err != nil {
		return nil, nil, errors.New("the file has no header row; export the device list from the RMM as CSV")
	}
	if len(first) == 1 && strings.Count(first[0], ";") > 0 {
		reader = csv.NewReader(bytes.NewReader(raw))
		reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = ';', -1, true
		first, _ = reader.Read()
	}
	columns := rmmFindColumns(first)
	if columns["name"] < 0 && columns["hostname"] < 0 {
		return nil, nil, errors.New("no device name or host name column was found; the export needs one of: Device name, Computer name, Name or Hostname")
	}
	found := []string{}
	for _, field := range []string{"name", "hostname", "ip", "mac", "serial", "uuid", "seen", "id"} {
		if index := columns[field]; index >= 0 {
			found = append(found, strings.TrimSpace(first[index]))
		}
	}
	get := func(record []string, field string) string {
		if index := columns[field]; index >= 0 && index < len(record) {
			return strings.TrimSpace(record[index])
		}
		return ""
	}
	devices := []idDevice{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		d := idDevice{Name: get(record, "name"), Hostname: get(record, "hostname"), Serial: get(record, "serial"), UUID: get(record, "uuid"), ID: get(record, "id"), LastSeen: rmmTime(get(record, "seen"))}
		if d.Name == "" && d.Hostname == "" {
			continue
		}
		ips, macs := map[string]bool{}, map[string]bool{}
		for _, ip := range acStrings(get(record, "ip")) {
			if parsed := net.ParseIP(strings.Split(ip, "/")[0]); parsed != nil && !parsed.IsLoopback() && !parsed.IsLinkLocalUnicast() {
				ips[parsed.String()] = true
			}
		}
		for _, mac := range acStrings(get(record, "mac")) {
			if m := idNormalizeMAC(mac); m != "" {
				macs[m] = true
			}
		}
		d.IPs, d.MACs = idSortedKeys(ips), idSortedKeys(macs)
		devices = append(devices, d)
		if len(devices) >= rmmMaxDevices {
			return devices, found, fmt.Errorf("only the first %d devices were read", rmmMaxDevices)
		}
	}
	if len(devices) == 0 {
		return nil, found, errors.New("the file lists no devices")
	}
	return devices, found, nil
}
