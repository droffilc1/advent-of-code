#!/usr/bin/env bash
set -euo pipefail

# usage: scripts/new-day.sh <day> [year]
if [ $# -lt 1 ]; then
  echo "usage: $0 <day> [year]" >&2
  exit 1
fi

day=$(printf "%02d" "$1")
year=${2:-$(date +%Y)}
dir="$year/day$day"

if [ -e "$dir" ]; then
  echo "$dir already exists" >&2
  exit 1
fi

mkdir -p "$dir"

cat > "$dir/main.go" <<'EOF'
package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func part1(in string) int {
	lines := strings.Split(strings.TrimSpace(in), "\n")
	_ = lines
	return 0
}

func part2(in string) int {
	return 0
}

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
EOF

cat > "$dir/main_test.go" <<'EOF'
package main

import (
	_ "embed"
	"testing"
)

//go:embed example.txt
var example string

func TestPart1(t *testing.T) {
	if got, want := part1(example), 0; got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 0; got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
EOF

# embed requires these files to exist at compile time
touch "$dir/input.txt" "$dir/example.txt"

echo "created $dir"
