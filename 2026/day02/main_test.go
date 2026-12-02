package main

import (
	_ "embed"
	"testing"
)

//go:embed example.txt
var example string

//go:embed example2.txt
var example2 string

func TestPart1(t *testing.T) {
	if got, want := part1(example), 11; got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestDistance(t *testing.T) {
	tests := map[string]int{
		"obbvb":  16,
		"vbgyor": 30,
		"vvvvvv": 35,
	}

	for prog, want := range tests {
		if got := part1(prog); got != want {
			t.Errorf("part1(%q) = %d, want %d", prog, got, want)
		}
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example2), 32; got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}

func TestDistanceRe(t *testing.T) {
	tests := map[string]int{
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}

	for prog, want := range tests {
		if got := part2(prog); got != want {
			t.Errorf("part2(%q) = %d, want %d", prog, got, want)
		}
	}
}
