package main

import (
	"sort"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

const path = "roygbv"

func parseInput(filename string) string {
	in := utilities.ParseFile(filename)
	return in[0]
}

func move(dest rune, cur int) (int, int) {
	var next int
	for k, v := range path {
		if dest == v {
			next = k
			break
		}
	}
	var movement int
	if cur >= next {
		movement = len(path) - cur + next
	} else {
		movement = next - cur
	}
	return movement, next
}

func part1(in string) int {
	var ans, cur int
	for _, v := range in {
		movement, next := move(v, cur)
		ans += movement
		cur = next
	}
	return ans
}

type instructions []byte

func (a instructions) Len() int      { return len(a) }
func (a instructions) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a instructions) Less(i, j int) bool {
	var posI, posJ int
	for k, v := range path {
		if byte(v) == a[i] {
			if k == 0 {
				return true
			}
			posI = k
		}
		if byte(v) == a[j] {
			if k == 0 {
				return false
			}
			posJ = k
		}
	}
	return posI > posJ
}

func part2(in string) int {
	next := []byte(in)
	sort.Sort(instructions(next))
	return part1(string(next))
}
