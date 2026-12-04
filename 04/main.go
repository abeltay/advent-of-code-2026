package main

import (
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) []string {
	in := utilities.ParseFile(filename)
	return in
}

func minInstr(text string, length int) []byte {
	ins := make([]byte, length)
	for k := range ins {
		ins[k] = '?'
	}
	var ptr int
	for i := 0; i < len(text); i, ptr = i+1, ptr+1 {
		if ptr >= length {
			ptr = 0
		}
		if ins[ptr] == '?' {
			if text[i] != '?' {
				ins[ptr] = text[i]
			}
			continue
		}
		if ins[ptr] != '?' {
			if text[i] == '?' {
				continue
			}
			if text[i] != ins[ptr] {
				return nil
			}
		}
	}
	return ins
}

func part1(filename string) int {
	in := parseInput(filename)
	var ans int
	for _, row := range in {
		for i := 1; i <= len(row); i++ {
			ins := minInstr(row, i)
			if ins != nil {
				ans += i
				break
			}
		}
	}
	return ans
}

func part2(filename string) int {
	in := parseInput(filename)
	var full strings.Builder
	for _, row := range in {
		full.WriteString(row)
	}
	var ans int
	for i := 1; i <= len(full.String()); i++ {
		ins := minInstr(full.String(), i)
		if ins != nil {
			ans += i
			break
		}
	}
	return ans
}
