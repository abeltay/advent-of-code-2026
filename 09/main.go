package main

import (
	"sort"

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

const (
	North = iota
	East
	South
	West
)

func valid(paths [][]byte, x, y int) byte {
	if x < 0 || x >= len(paths[0]) || y < 0 || y >= len(paths) {
		return 0
	}
	if paths[y][x] == '#' {
		return 0
	}
	return paths[y][x]
}

func exists(source []int, check int) bool {
	for _, v := range source {
		if v == check {
			return true
		}
	}
	return false
}

func connected(paths [][]byte, path map[byte][]int, x, y int) ([]int, []int) {
	var mustConn, conn []int
	if loc := valid(paths, x, y-1); loc != 0 {
		if loc != '.' {
			if exists(path[loc], South) {
				mustConn = append(mustConn, North)
			}
		} else {
			conn = append(conn, North)
		}
	}
	if loc := valid(paths, x+1, y); loc != 0 {
		if loc != '.' {
			if exists(path[loc], West) {
				mustConn = append(mustConn, East)
			}
		} else {
			conn = append(conn, East)
		}
	}
	if loc := valid(paths, x, y+1); loc != 0 {
		if loc != '.' {
			if exists(path[loc], North) {
				mustConn = append(mustConn, South)
			}
		} else {
			conn = append(conn, South)
		}
	}
	if loc := valid(paths, x-1, y); loc != 0 {
		if loc != '.' {
			if exists(path[loc], East) {
				mustConn = append(mustConn, West)
			}
		} else {
			conn = append(conn, West)
		}
	}
	return mustConn, conn
}

func reverseMap(path map[byte][]int, exits []int) byte {
	sort.Ints(exits)
	for k, v := range path {
		if v[0] == exits[0] && v[1] == exits[1] {
			return k
		}
	}
	return 0
}

var path = map[byte][]int{
	'|': {North, South},
	'-': {East, West},
	'F': {East, South},
	'7': {South, West},
	'L': {North, East},
	'J': {North, West},
}

func options(paths [][]byte, x, y int, noloop bool) []byte {
	if paths[y][x] != '.' {
		return nil
	}
	must, conn := connected(paths, path, x, y)
	if len(must) > 2 {
		return nil
	}
	if len(must) == 2 {
		return []byte{reverseMap(path, must)}
	}
	var possibles []byte
	if len(must) == 1 {
		if len(conn) == 1 {
			return append(possibles, reverseMap(path, []int{must[0], conn[0]}))
		}
		for _, v := range conn {
			if noloop {
				nextX, nextY := x, y
				switch v {
				case North:
					nextY--
				case East:
					nextX++
				case South:
					nextY++
				default:
					nextX--
				}
				fixed, _ := connected(paths, path, nextX, nextY)
				if len(fixed) != 0 && isLoop(paths, x, y, must[0], nextX, nextY) {
					continue
				}
			}
			possibles = append(possibles, reverseMap(path, []int{must[0], v}))
		}
	} else {
		for i := range conn {
			for j := i + 1; j < len(conn); j++ {
				possibles = append(possibles, reverseMap(path, []int{conn[i], conn[j]}))
			}
		}
	}
	return possibles
}

func calcCost(paths [][]byte) int {
	cost := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	const costX = 1000
	const costY = 1
	var ans int
	for y := range paths {
		for x := range paths[y] {
			if paths[y][x] == '#' || paths[y][x] == '.' {
				continue
			}
			ans += (1 + x*costX + y) * cost[paths[y][x]]
		}
	}
	return ans
}

func deterministic(paths [][]byte, noloop bool) {
	changed := true
	for changed {
		changed = false
		for y := range paths {
			for x := range paths[y] {
				opt := options(paths, x, y, noloop)
				if len(opt) == 1 {
					paths[y][x] = opt[0]
					changed = true
				}
			}
		}
	}
}

func part1(paths [][]byte) int {
	deterministic(paths, false)
	return calcCost(paths)
}

func invert(direction int) int {
	return (direction + 2) % 4
}

func isLoop(paths [][]byte, x, y, fixed, nextX, nextY int) bool {
	direction := fixed
	for {
		switch direction {
		case North:
			y--
		case East:
			x++
		case South:
			y++
		default:
			x--
		}
		if x == nextX && y == nextY {
			return true
		}
		if paths[y][x] == '.' {
			return false
		}
		next := path[paths[y][x]]
		direction = invert(direction)
		for _, v := range next {
			if v != direction {
				direction = v
				break
			}
		}
	}
}

func part2(paths [][]byte) int {
	deterministic(paths, true)
	return calcCost(paths)
}
