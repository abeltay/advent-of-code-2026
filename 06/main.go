package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

type node struct {
	num   int
	edges []node
}

func parseInput(filename string) map[int][]int {
	in := utilities.ParseFile(filename)

	m := make(map[int][]int)
	for _, row := range in {
		s1 := strings.Split(row, "-")
		s2 := strings.Split(s1[1], ",")
		from, err := strconv.Atoi(s1[0])
		if err != nil {
			fmt.Println(err)
			return nil
		}
		for i := range s2 {
			to, err := strconv.Atoi(s2[i])
			if err != nil {
				fmt.Println(err)
				return nil
			}
			list := m[from]
			list = append(list, to)
			m[from] = list
			list = m[to]
			list = append(list, from)
			m[to] = list
		}
	}
	for i := range m {
		list := m[i]
		sort.Ints(list)
		m[i] = list
	}
	return m
}

func filterSeen(seen map[int]bool, a []int) []int {
	var filtered []int
	for _, v := range a {
		if !seen[v] {
			filtered = append(filtered, v)
		}
	}
	return filtered
}

func findCommon(seen map[int]bool, a, b []int) int {
	for _, v1 := range a {
		for _, v2 := range b {
			if v1 == v2 && !seen[v1] {
				return v1
			}
		}
	}
	fmt.Println("error", a, b)
	return 0
}

func findMiddle(m map[int][]int) (int, int) {
	var cur int
	for i := range m {
		if len(m[i]) == 2 {
			cur = i
			break
		}
	}
	seen := make(map[int]bool)
	seen[cur] = true
	var stop bool
	diagonal := []int{}
	for !stop {
		next := m[cur]
		f := filterSeen(seen, next)
		cur = findCommon(seen, m[f[0]], m[f[1]])
		seen[cur] = true
		diagonal = append(diagonal, cur)
		for _, i := range next {
			seen[i] = true
		}
		if len(m[cur]) <= 2 {
			stop = true
		}
	}
	return diagonal[len(diagonal)/2-1], len(diagonal)
}

func part1(filename string) int {
	in := parseInput(filename)
	middle, _ := findMiddle(in)
	return middle
}

func findCorners(m map[int][]int) []int {
	var corners []int
	for i := range m {
		if len(m[i]) == 2 {
			corners = append(corners, i)
		}
	}
	return corners
}

func addEdge(edge []int, m map[int][]int) []int {
	for i := 1; len(m[edge[i]]) > 2; i++ {
		for _, v := range m[edge[i]] {
			if v == edge[i-1] || len(m[v]) > 3 {
				continue
			}
			edge = append(edge, v)
			break
		}
	}
	return edge
}

func retrieve(grid [][]int, x, y int) int {
	if x < 0 || y < 0 || x >= len(grid[0]) || y >= len(grid) {
		return 0
	}
	return grid[y][x]
}

func addLine(grid [][]int, m map[int][]int) []int {
	var line []int
	for i := range grid[0] {
		above := grid[len(grid)-1][i]
		p := m[above]
		for _, v := range p {
			if v == retrieve(grid, i-1, len(grid)-1) ||
				v == retrieve(grid, i+1, len(grid)-1) ||
				v == retrieve(grid, i, len(grid)-2) {
				continue
			}
			line = append(line, v)
		}
	}
	return line
}

func makeGrid(in map[int][]int, length, start, orientation int) [][]int {
	grid := make([][]int, 0, length)
	edge := []int{start, in[start][orientation]}
	grid = append(grid, addEdge(edge, in))
	for i := 1; i < length; i++ {
		grid = append(grid, addLine(grid, in))
	}
	return grid
}

func position(grid [][]int, id int) (int, int) {
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] == id {
				return x, y
			}
		}
	}
	return 0, 0
}

func coords(coord string) (int, int) {
	s1 := strings.Split(coord, ",")
	tx1, err := strconv.Atoi(s1[0])
	if err != nil {
		fmt.Println(err)
	}
	tx2, err := strconv.Atoi(s1[1])
	if err != nil {
		fmt.Println(err)
	}
	return tx1, tx2
}

func findAns(grid [][]int, id1, id2, id3 string, id int) string {
	x1, y1 := position(grid, 1)
	x2, y2 := position(grid, 2)
	x3, y3 := position(grid, 3)

	tx1, ty1 := coords(id1)
	tx2, ty2 := coords(id2)
	tx3, ty3 := coords(id3)

	if tx1-tx2 != x1-x2 || ty1-ty2 != y1-y2 ||
		tx2-tx3 != x2-x3 || ty2-ty3 != y2-y3 {
		return ""
	}
	xid, yid := position(grid, id)
	idx := xid - x1 + tx1
	idy := yid - y1 + ty1
	return fmt.Sprintf("%d,%d", idx, idy)
}

func part2(filename string, id1, id2, id3 string, id int) string {
	in := parseInput(filename)
	_, length := findMiddle(in)
	length++
	var start []int
	for i := range in {
		if len(in[i]) == 2 {
			start = append(start, i)
		}
	}
	for _, v := range start {
		for i := range 1 {
			grid := makeGrid(in, length, v, i)
			// for _, v := range grid {
			// 	for _, v1 := range v {
			// 		fmt.Print(v1, " ")
			// 	}
			// 	fmt.Println()
			// }
			ans := findAns(grid, id1, id2, id3, id)
			if ans != "" {
				return ans
			}
		}
	}
	return ""
}
