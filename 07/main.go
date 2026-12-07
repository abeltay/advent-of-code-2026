package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) []string {
	in := utilities.ParseFile(filename)

	var arr []string
	for _, row := range in {
		arr = append(arr, row)
	}
	return arr
}

const shovel = "SHOVEL"

func find(instr []string, found map[string][]int, target string) []int {
	coord, ok := found[target]
	if ok {
		return coord
	}
	for _, v := range instr {
		if !strings.HasPrefix(v, target+" ") {
			continue
		}
		switch {
		case strings.Contains(v, " is at "):
			s := strings.Split(v, " is at ")
			s1 := strings.Split(s[1], ",")
			x, err := strconv.Atoi(s1[0])
			if err != nil {
				fmt.Println(err)
			}
			y, err := strconv.Atoi(s1[1])
			if err != nil {
				fmt.Println(err)
			}
			coord = []int{x, y}
			found[target] = coord
			return coord
		case strings.Contains(v, " from "):
			s := v[strings.Index(v, "is ")+3:]
			s1 := strings.Split(s, " from ")
			next := find(instr, found, s1[1])
			s2 := strings.Split(s1[0], ",")
			x, err := strconv.Atoi(s2[0])
			if err != nil {
				fmt.Println(err)
			}
			y, err := strconv.Atoi(s2[1])
			if err != nil {
				fmt.Println(err)
			}
			if next == nil {
				continue
			}
			coord = []int{next[0] + x, next[1] + y}
			found[target] = coord
			return coord
		default:
			s := v[strings.Index(v, " between ")+9:]
			s1 := strings.Split(s, " and ")
			next1 := find(instr, found, s1[0])
			next2 := find(instr, found, s1[1])
			if next1 == nil || next2 == nil {
				continue
			}
			coord = []int{(next1[0] + next2[0]) / 2, (next1[1] + next2[1]) / 2}
			found[target] = coord
			return coord
		}
	}
	return nil
}

func part1(filename string) string {
	in := parseInput(filename)
	found := make(map[string][]int)
	end := find(in, found, shovel)
	return fmt.Sprintf("%d,%d", end[0], end[1])
}

func findSimilar(instr []string, target string) string {
	idx := strings.Index(target, " ")
	for _, v := range instr {
		if strings.HasSuffix(v, target[idx:]) {
			fmt.Println(v)
			return v
		}
	}
	return ""
}

func parseCoord(coord string) (int, int) {
	s := strings.Split(coord, ",")
	x, err := strconv.Atoi(s[0])
	if err != nil {
		fmt.Println(err)
	}
	y, err := strconv.Atoi(s[1])
	if err != nil {
		fmt.Println(err)
	}
	return x, y
}

func replace(instr []string, coords map[string]string, drop int, node, coord string) []string {
	coords[node] = coord
	var newInst []string
	for k, v := range instr {
		if k == drop {
			continue
		}
		s := strings.Split(v, " ")
		for k1, v1 := range s {
			if v1 == node {
				s[k1] = coord
			}
		}
		combined := strings.Join(s, " ")
		newInst = append(newInst, combined)
	}
	return newInst
}

func condenseInstructions(instr []string, coords map[string]string) []string {
	for k, v := range instr {
		s := strings.Split(v, " ")
		switch {
		case s[1] == "is" && s[2] == "at":
			x, y := parseCoord(s[3])
			coord := fmt.Sprintf("%d,%d", x, y)
			return replace(instr, coords, k, s[0], coord)
		case s[3] == "from":
			// 2 unknowns, cannot solve
			if 'A' <= s[0][0] && s[0][0] <= 'Z' && 'A' <= s[4][0] && s[4][0] <= 'Z' {
				break
			}

			dx, dy := parseCoord(s[2])

			if 'A' <= s[0][0] && s[0][0] <= 'Z' {
				x, y := parseCoord(s[4])
				coord := fmt.Sprintf("%d,%d", x+dx, y+dy)
				return replace(instr, coords, k, s[0], coord)
			}

			x, y := parseCoord(s[0])
			coord := fmt.Sprintf("%d,%d", x-dx, y-dy)
			return replace(instr, coords, k, s[4], coord)
		default:
			var unknown int
			if 'A' <= s[0][0] && s[0][0] <= 'Z' {
				unknown++
			}
			if 'A' <= s[3][0] && s[3][0] <= 'Z' {
				unknown++
			}
			if 'A' <= s[5][0] && s[5][0] <= 'Z' {
				unknown++
			}
			if unknown > 1 {
				break
			}
			if 'A' <= s[0][0] && s[0][0] <= 'Z' {
				x1, y1 := parseCoord(s[3])
				x2, y2 := parseCoord(s[5])
				coord := fmt.Sprintf("%d,%d", (x1+x2)/2, (y1+y2)/2)
				return replace(instr, coords, k, s[0], coord)
			}
			x1, y1 := parseCoord(s[0])
			x2, y2 := parseCoord(s[3])
			dx := x1 - x2
			dy := y1 - y2
			coord := fmt.Sprintf("%d,%d", x1+dx, y1+dy)
			return replace(instr, coords, k, s[0], coord)
		}
	}
	return instr
}

// https://github.com/erik-adelbert/aoc/blob/main/2026/7/aoc7.go
func part2(filename string) string {
	in := parseInput(filename)
	found := make(map[string]string)
	next := in
	var last int
	for len(next) != last {
		last = len(next)
		next = condenseInstructions(next, found)
	}
	// for _, v := range next {
	// 	fmt.Println(v)
	// }
	// fmt.Println(len(next))
	// fmt.Println(found)
	return found["X"]
}
