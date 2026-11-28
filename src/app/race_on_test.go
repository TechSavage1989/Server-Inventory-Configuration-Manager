//go:build race

package main

// raceEnabled is true in a -race build, where pixel loops run many times slower.
const raceEnabled = true
