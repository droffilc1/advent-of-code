package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/droffilc1/advent-of-code/internal/aoc"
)

//go:embed input.txt
var input string

const colors = "roygbv"

func part1(in string) int {
	return distance(aoc.Lines(in)[0])
}

func distance(line string) int {
	res := 0
	current := 0
	for _, ch := range line {
		idx := strings.IndexRune(colors, ch)
		d := idx - current
		if d < 1 {
			d += len(colors)
		}
		res += d
		current = idx
	}
	return res
}

func part2(in string) int {
	total := 0
	for _, line := range aoc.Lines(in) {
		total += distance(rearange(line))
	}
	return total
}

func rearange(line string) string {
	var counts [6]int
	for _, ch := range line {
		counts[strings.IndexRune(colors, ch)]++
	}

	var sb strings.Builder
	current := 0
	for range line {
		best, bestD := -1, 0
		for c := range len(colors) {
			if counts[c] == 0 {
				continue
			}
			d := c - current
			if d < 1 {
				d += len(colors)
			}
			if d > bestD {
				best, bestD = c, d
			}
		}
		counts[best]--
		sb.WriteByte(colors[best])
		current = best
	}
	return sb.String()
}

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
