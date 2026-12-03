package main

import (
	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) [][]byte {
	in := utilities.ParseFile(filename)

	var arr [][]byte
	for _, row := range in {
		arr = append(arr, []byte(row))
	}
	return arr
}

func hasTree(layout [][]byte, x, y int) bool {
	if y < 0 || y >= len(layout) {
		return false
	}
	if x < 0 || x >= len(layout[0]) {
		return false
	}
	return layout[y][x] == '#'
}

func countSquare(layout [][]byte, x, y int) int {
	var count int
	for i := x + 1; i < len(layout[y]); i++ {
		length := i - x
		if hasTree(layout, x+length, y) && hasTree(layout, x, y+length) && hasTree(layout, x+length, y+length) {
			count++
		}
	}
	return count
}

func part1(filename string) int {
	in := parseInput(filename)
	var ans int
	for y, row := range in {
		for x := range row {
			if in[y][x] == '#' {
				ans += countSquare(in, x, y)
			}
		}
	}
	return ans
}

func countCorners(layout [][]byte, x, y int) int {
	var count int
	for i := x + 1; i < len(layout[y]); i++ {
		length := i - x
		for j := y; j < len(layout); j++ {
			offsetY := j - y
			if hasTree(layout, x+length, y+offsetY) && hasTree(layout, x-offsetY, y+length) && hasTree(layout, x-offsetY+length, y+offsetY+length) {
				count++
			}
		}
	}
	return count
}

func part2(filename string) int {
	in := parseInput(filename)
	var ans int
	for y, row := range in {
		for x := range row {
			if in[y][x] == '#' {
				ans += countCorners(in, x, y)
			}
		}
	}
	return ans
}
