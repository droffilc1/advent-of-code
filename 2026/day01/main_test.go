package main

import (
	_ "embed"

	"testing"
)

//go:embed example.txt
var example string

func TestPart1(t *testing.T) {
	if got, want := part1(example), 186276; got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 193050; got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
