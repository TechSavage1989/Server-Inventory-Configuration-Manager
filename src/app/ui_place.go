package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Remembered places (2026-11-30, owner: "the app must remember the last place
// in the vmware or hyper-v or other instead of always resetting to the
// root"). The page keeps, for each Discovery connection, the tree view, open
// branches, open page and its tab, search and filters and scroll positions,
// and for each screen its scroll positions and the tab and tool shown last.
// It sends that here so it survives a restart, because the guest browser
// profile the interface runs in is disposable. The file holds only what the
// page shows (server names and inventory object names), never an account or
// password; it is a separate file so rollback versions never rewrite
// settings.json with fields they do not know.
const uiPlaceLimit = 512 * 1024

func uiPlacePath(settingsDir string) string { return filepath.Join(settingsDir, "ui-place.json") }

// cleanUIPlace accepts one JSON object no larger than uiPlaceLimit and
// returns it compacted.
func cleanUIPlace(data []byte) (json.RawMessage, error) {
	if len(data) > uiPlaceLimit {
		return nil, errors.New("The remembered places are too large.")
	}
	var probe map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&probe); err != nil || probe == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("The remembered places could not be read.")
	}
	var out bytes.Buffer
	if err := json.Compact(&out, data); err != nil {
		return nil, errors.New("The remembered places could not be read.")
	}
	return json.RawMessage(out.Bytes()), nil
}

// loadUIPlace reads ui-place.json; a missing, damaged or oversized file gives
// an empty object.
func loadUIPlace(settingsDir string) json.RawMessage {
	file, err := os.Open(uiPlacePath(settingsDir))
	if err != nil {
		return json.RawMessage("{}")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, uiPlaceLimit+1))
	if err != nil {
		return json.RawMessage("{}")
	}
	clean, err := cleanUIPlace(data)
	if err != nil {
		return json.RawMessage("{}")
	}
	return clean
}

// saveUIPlace replaces ui-place.json atomically.
func saveUIPlace(settingsDir string, data []byte) error {
	clean, err := cleanUIPlace(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(settingsDir, "ui-place-*.tmp")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err = temp.Write(clean); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, uiPlacePath(settingsDir))
}
