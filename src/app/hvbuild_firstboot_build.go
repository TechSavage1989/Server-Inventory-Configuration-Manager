package main

// Building a node's answer ISO and checking the Windows Server ISO's hash
// (Build Hyper-V hosts, hands-off first boot). Untagged so both are tested
// anywhere; hvbuild_firstboot_windows.go supplies djoin.exe.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// hvBuildDjoinRunner runs djoin.exe with these arguments; it writes the
// offline domain join data to the file named in them.
type hvBuildDjoinRunner func(ctx context.Context, args []string) error

// hvBuildFirstBootISOBytes packs a node's answer files (with the real
// password, product key and join data) as an ISO.
func hvBuildFirstBootISOBytes(fb hvBuildFirstBoot, secrets hvBuildFirstBootSecrets, at time.Time) ([]byte, error) {
	files := []isoFile{}
	for _, file := range hvBuildFirstBootFiles(fb, secrets, false) {
		files = append(files, isoFile{Path: file.Path, Data: []byte(strings.ReplaceAll(file.Text, "\n", "\r\n"))})
	}
	var out bytes.Buffer
	if err := writeISO(&out, "SIMM_FIRSTBOOT", files, at); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// hvBuildWriteNewFile writes data to a file that must not exist yet, and
// removes a partly written file on failure.
func hvBuildWriteNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists; it is never replaced. Delete or rename it first", path)
		}
		return err
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

// hvBuildFirstBootBuild makes the offline domain join data (when asked)
// and writes the answer ISO. The join data file lives only in tempDir for
// the moment djoin.exe needs it and is always deleted. It returns the ISO's
// path.
func hvBuildFirstBootBuild(ctx context.Context, fb hvBuildFirstBoot, secrets hvBuildFirstBootSecrets, djoin hvBuildDjoinRunner, tempDir string) (string, error) {
	// The join data comes from djoin.exe below; the typed values are
	// checked first so no computer account is made for a refused build.
	typed := fb
	typed.JoinDomain = false
	if err := hvBuildFirstBootCheckSecrets(typed, &secrets); err != nil {
		return "", err
	}
	if err := os.MkdirAll(fb.Folder, 0o755); err != nil {
		return "", fmt.Errorf("could not open the folder %s: %v", fb.Folder, err)
	}
	target := filepath.Join(fb.Folder, hvBuildFirstBootISOName(fb))
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("%s already exists; it is never replaced. Delete or rename it first", target)
	}
	if fb.JoinDomain {
		if djoin == nil {
			return "", errors.New("djoin.exe is not available on this computer")
		}
		if err := os.MkdirAll(tempDir, 0o700); err != nil {
			return "", err
		}
		work, err := os.MkdirTemp(tempDir, "djoin-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(work)
		saveFile := filepath.Join(work, "join.txt")
		if err := djoin(ctx, hvBuildDjoinArgs(fb, saveFile)); err != nil {
			return "", fmt.Errorf("djoin.exe could not make the computer account %s in %s: %v", fb.ComputerName, fb.Domain, err)
		}
		data, err := os.ReadFile(saveFile)
		_ = os.Remove(saveFile)
		if err != nil {
			return "", fmt.Errorf("djoin.exe wrote no domain join data: %v", err)
		}
		blob, err := hvBuildDecodeJoinBlob(data)
		if err != nil {
			return "", err
		}
		secrets.JoinBlob = blob
		if err := hvBuildFirstBootCheckSecrets(fb, &secrets); err != nil {
			return "", err
		}
	}
	image, err := hvBuildFirstBootISOBytes(fb, secrets, time.Now())
	if err != nil {
		return "", err
	}
	if err := hvBuildWriteNewFile(target, image); err != nil {
		return "", err
	}
	return target, nil
}

// hvBuildISOHash is one check of the Windows Server ISO.
type hvBuildISOHash struct {
	Node     string    `json:"node"`
	Path     string    `json:"path"`
	Expected string    `json:"expected"`
	Actual   string    `json:"actual"`
	Done     int64     `json:"done"`
	Total    int64     `json:"total"`
	Running  bool      `json:"running"`
	Match    bool      `json:"match"`
	Error    string    `json:"error,omitempty"`
	At       time.Time `json:"at"`
}

// hvBuildISOSource is where this computer reads the Windows ISO from:
// WindowsISO, else WindowsMedia when it is a share path.
func hvBuildISOSource(fb hvBuildFirstBoot) string {
	if strings.TrimSpace(fb.WindowsISO) != "" {
		return strings.TrimSpace(fb.WindowsISO)
	}
	if strings.HasPrefix(fb.WindowsMedia, `\\`) {
		return fb.WindowsMedia
	}
	return ""
}

// hvBuildHashISO reads the whole file (a full path, a UNC path or an https
// address) and returns its SHA-256. progress is called as it reads.
func hvBuildHashISO(ctx context.Context, path string, progress func(done, total int64)) (string, error) {
	var reader io.Reader
	var total int64
	if strings.HasPrefix(strings.ToLower(path), "https://") {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		if err != nil {
			return "", err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return "", err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return "", fmt.Errorf("%s answered HTTP %d", path, response.StatusCode)
		}
		reader, total = response.Body, response.ContentLength
	} else {
		if !hvBuildLocalPath(path) && !strings.HasPrefix(path, `\\`) && !filepath.IsAbs(path) {
			return "", fmt.Errorf("%q is not a full path, a share path or an https address", path)
		}
		file, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer file.Close()
		if info, err := file.Stat(); err == nil {
			total = info.Size()
		}
		reader = file
	}
	h := sha256.New()
	buffer := make([]byte, 4<<20)
	var done int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := reader.Read(buffer)
		if n > 0 {
			h.Write(buffer[:n])
			done += int64(n)
			if progress != nil {
				progress(done, total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hvBuildISOHashProblem says why the Windows ISO may not be attached, or ""
// when a check of the same file with the same expected hash matched in the
// last hour.
func hvBuildISOHashProblem(fb hvBuildFirstBoot, check *hvBuildISOHash, now time.Time) string {
	expected := strings.ToLower(strings.TrimSpace(fb.WindowsSHA256))
	source := hvBuildISOSource(fb)
	switch {
	case expected == "":
		return "Type the SHA-256 Microsoft lists for the Windows Server ISO, so the file is checked before the server starts from it."
	case source == "":
		return "Say where this computer reads the Windows Server ISO to check its hash."
	case check == nil || check.Path != source || check.Expected != expected:
		return "Check the Windows Server ISO's hash first."
	case check.Running:
		return "The Windows Server ISO's hash is still being checked."
	case check.Error != "":
		return "The Windows Server ISO could not be read: " + check.Error
	case !check.Match:
		return "The Windows Server ISO's SHA-256 is " + check.Actual + ", not the " + expected + " you expect. Do not use this file."
	case now.Sub(check.At) > time.Hour:
		return "The hash check is more than an hour old; check it again."
	}
	return ""
}
