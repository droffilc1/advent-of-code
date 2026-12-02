package aoc

import (
	"strconv"
	"strings"
)

func Lines(s string) []string {
	return strings.Split(strings.TrimSpace(s), "\n")
}

func Ints(s string) []int {
	var out []int
	for f := range strings.FieldsSeq(s) {
		n, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}
