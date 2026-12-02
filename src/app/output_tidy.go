package main

// Earlier output outside the output folder (2026-12-02, owner: "it should be
// contained in a chosen directory"). Versions before 3.5.2 used the Desktop
// itself as the output folder, so reads, plans, checks and packages landed on
// it as loose folders. outputTidyList finds what this application wrote in an
// old folder by the names it gives its outputs, and outputTidyMove moves the
// chosen items into the output folder. Nothing it does not recognise is
// listed or touched, and nothing is ever deleted: a folder that already
// exists in the output folder is merged item by item, and anything with the
// same name on both sides stays where it was and is reported.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// outputTidyPatterns name this application's outputs. Each pattern is the
// whole name of an item directly inside the output folder.
var outputTidyPatterns = []struct {
	re   *regexp.Regexp
	what string
}{
	{regexp.MustCompile(`(?i)^VMware_.+$`), "VMware discovery read"},
	{regexp.MustCompile(`(?i)^HyperV_.+$`), "Hyper-V discovery read"},
	{regexp.MustCompile(`(?i)^HyperV-Build_.+$`), "Build Hyper-V hosts run"},
	{regexp.MustCompile(`(?i)^(Guest-Capture|BitLocker-Keys|Comparison|Receiver-Media|Replication)_\d{8}_\d{6}$`), "Migration output"},
	{regexp.MustCompile(`(?i)^[A-Za-z0-9.\-]{1,63}_ServerInventory_\d{8}_\d{6}(_[0-9A-F]{8})?(\.zip|\.zip\.sha256\.txt)?$`), "Server collection package"},
	{regexp.MustCompile(`(?i)^(Verification|Status-Reports|Support|VMware-Copies)$`), "Reports"},
}

// outputTidyItem is one item found in an old folder.
type outputTidyItem struct {
	Name   string `json:"name"`
	What   string `json:"what"`
	Folder bool   `json:"folder"`
	Bytes  int64  `json:"bytes"`
	// Exists says the output folder already has an item of that name, so
	// the move merges into it.
	Exists bool `json:"exists"`
}

// outputTidyWhat names what the item is, or "" when it is not this
// application's.
func outputTidyWhat(name string) string {
	for _, p := range outputTidyPatterns {
		if p.re.MatchString(name) {
			return p.what
		}
	}
	return ""
}

// outputTidySame says whether two folder paths are the same folder.
func outputTidySame(a, b string) bool {
	clean := func(s string) string {
		return strings.TrimRight(strings.ToLower(filepath.Clean(strings.TrimSpace(s))), `\/`)
	}
	return a != "" && b != "" && clean(a) == clean(b)
}

// outputTidyInside says whether path is root or inside it.
func outputTidyInside(path, root string) bool {
	p := strings.ToLower(filepath.Clean(path))
	r := strings.TrimRight(strings.ToLower(filepath.Clean(root)), `\/`)
	return p == r || strings.HasPrefix(p, r+string(filepath.Separator))
}

// outputTidyList lists this application's outputs directly inside from that
// are not the output folder itself (or a folder holding it).
func outputTidyList(from, root string) ([]outputTidyItem, error) {
	if outputTidySame(from, root) {
		return nil, nil
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return nil, err
	}
	items := []outputTidyItem{}
	for _, entry := range entries {
		name := entry.Name()
		what := outputTidyWhat(name)
		if what == "" || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		path := filepath.Join(from, name)
		if outputTidyInside(root, path) {
			continue
		}
		item := outputTidyItem{Name: name, What: what, Folder: entry.IsDir()}
		item.Bytes = outputTidySize(path, 20000)
		if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
			item.Exists = true
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name) })
	return items, nil
}

// outputTidySize adds up the files under path, looking at no more than limit
// entries.
func outputTidySize(path string, limit int) int64 {
	var total int64
	seen := 0
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		seen++
		if seen > limit {
			return io.EOF
		}
		if err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}

// outputTidyResult says what a move did.
type outputTidyResult struct {
	Moved []string `json:"moved"`
	// Left lists items, or parts of merged folders, that stayed because the
	// output folder already has something of that name.
	Left   []string `json:"left"`
	Failed []string `json:"failed"`
}

// outputTidyMove moves the named items from from into root. Only names
// outputTidyWhat recognises are moved; each is renamed when both folders
// are on one volume, else copied and then removed from the old folder once
// the copy is complete. moved reports each item moved, with its old and new
// path, so open folders can follow it.
func outputTidyMove(from, root string, names []string, moved func(oldPath, newPath string)) (outputTidyResult, error) {
	result := outputTidyResult{Moved: []string{}, Left: []string{}, Failed: []string{}}
	if outputTidySame(from, root) {
		return result, errors.New("that folder is already the output folder")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return result, err
	}
	for _, name := range names {
		if name == "" || name != filepath.Base(name) || outputTidyWhat(name) == "" {
			result.Failed = append(result.Failed, name+": not something this application wrote")
			continue
		}
		source := filepath.Join(from, name)
		info, err := os.Lstat(source)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			result.Failed = append(result.Failed, name+": no longer there")
			continue
		}
		if outputTidyInside(root, source) {
			result.Failed = append(result.Failed, name+": holds the output folder")
			continue
		}
		target := filepath.Join(root, name)
		left, err := outputTidyMoveOne(source, target)
		for _, l := range left {
			result.Left = append(result.Left, l)
		}
		if err != nil {
			result.Failed = append(result.Failed, name+": "+err.Error())
			continue
		}
		if len(left) == 0 {
			result.Moved = append(result.Moved, name)
			if moved != nil {
				moved(source, target)
			}
		}
	}
	return result, nil
}

// outputTidyMoveOne moves source to target, merging into a folder target
// that already exists. It returns the paths that stayed because target held
// the same name.
func outputTidyMoveOne(source, target string) ([]string, error) {
	sourceInfo, err := os.Lstat(source)
	if err != nil {
		return nil, err
	}
	targetInfo, err := os.Lstat(target)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		if os.Rename(source, target) == nil {
			return nil, nil
		}
		// Another volume: copy, then remove the old copy.
		if err := outputTidyCopy(source, target); err != nil {
			_ = os.RemoveAll(target)
			return nil, err
		}
		return nil, os.RemoveAll(source)
	}
	if !sourceInfo.IsDir() || !targetInfo.IsDir() {
		return []string{source}, nil
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return nil, err
	}
	left := []string{}
	for _, entry := range entries {
		l, err := outputTidyMoveOne(filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name()))
		if err != nil {
			return left, err
		}
		left = append(left, l...)
	}
	if len(left) == 0 {
		_ = os.Remove(source)
	}
	return left, nil
}

// outputTidyCopy copies a file or folder, refusing to replace anything.
func outputTidyCopy(source, target string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is a link", source)
	}
	if info.IsDir() {
		if err := os.Mkdir(target, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := outputTidyCopy(filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chtimes(target, info.ModTime(), info.ModTime())
}

// outputTidyRemap gives path its new place when it was at or under oldPath.
func outputTidyRemap(path, oldPath, newPath string) string {
	if path == "" || !outputTidyInside(path, oldPath) {
		return path
	}
	rest := strings.TrimPrefix(filepath.Clean(path)[len(filepath.Clean(oldPath)):], string(filepath.Separator))
	if rest == "" {
		return newPath
	}
	return filepath.Join(newPath, rest)
}
