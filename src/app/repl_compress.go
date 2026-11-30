package main

import (
	"compress/flate"
	"fmt"
	"strings"
)

// Compression levels for chunks sent to a receiver (2026-11-30, the
// comparison with Double-Take's none, minimum, medium and maximum). The
// level only changes how hard the sender works: the receiver inflates any
// deflate stream and still checks each chunk against its SHA-256, so an
// older receiver works with every level. "" is fast, what every job used
// before levels existed.
const (
	vmCompressFast   = "fast"
	vmCompressNormal = "normal"
	vmCompressBest   = "best"
)

// vmCompressLevels lists the levels in the order the page offers them.
var vmCompressLevels = []struct{ ID, Name, Use string }{
	{vmCompressFast, "Fast", "Least processor time; most of the saving on typical server disks"},
	{vmCompressNormal, "Normal", "Smaller on slow links, about twice the processor time of Fast"},
	{vmCompressBest, "Best", "Smallest, for slow WAN links when the source has processor time to spare"},
}

// vmCleanCompressLevel checks a level name; "" stays "" (fast).
func vmCleanCompressLevel(level string) (string, error) {
	level = strings.ToLower(strings.TrimSpace(level))
	switch level {
	case "", vmCompressFast, vmCompressNormal, vmCompressBest:
		return level, nil
	}
	return "", fmt.Errorf("the compression level %q is not known; choose fast, normal or best", level)
}

// vmCompressFlateLevel is the deflate level for a level name.
func vmCompressFlateLevel(level string) int {
	switch level {
	case vmCompressNormal:
		return flate.DefaultCompression
	case vmCompressBest:
		return flate.BestCompression
	}
	return flate.BestSpeed
}

// vmCompressLevelName is the level as the page and logs say it.
func vmCompressLevelName(level string) string {
	for _, item := range vmCompressLevels {
		if item.ID == level {
			return item.Name
		}
	}
	return "Fast"
}
