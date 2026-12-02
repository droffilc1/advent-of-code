package main

import (
	_ "embed"
	"fmt"
	"sort"

	"github.com/droffilc1/advent-of-code/2026/day01/internal/aoc"
)

//go:embed input.txt
var input string

func part1(in string) int {
	return solve(in, true)
}

func part2(in string) int {
	return solve(in, false)
}

func solve(in string, descending bool) int {
	product := 1
	leastCommon := make(map[int]int)
	for _, i := range aoc.Ints(in) {
		leastCommon[i]++
	}

	arr := make([][2]int, 0, len(leastCommon))
	for num, count := range leastCommon {
		arr = append(arr, [2]int{count, num})
	}

	sort.Slice(arr, func(i, j int) bool {
		if descending {
			return arr[i][0] > arr[j][0]
		}
		return arr[i][0] < arr[j][0]
	})

	res := make([]int, 3)
	for i := range 3 {
		res[i] = arr[i][1]
	}

	for _, num := range res {
		product *= num
	}
	return product
}

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
