package main

import (
	"container/heap"
	"fmt"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) [][][]byte {
	in := utilities.ParseFile(filename)

	var arr [][][]byte
	var loc [][]byte
	for _, row := range in {
		if row != "" {
			loc = append(loc, []byte(row))
		} else {
			arr = append(arr, loc)
			loc = [][]byte{}
		}
	}
	arr = append(arr, loc)
	return arr
}

type coord struct {
	x int
	y int
}

func isValid(region [][]byte, explored [][]bool, x, y int) bool {
	if x < 0 || x >= len(region[0]) || y < 0 || y >= len(region) {
		return false
	}
	if region[y][x] == '#' || explored[y][x] {
		return false
	}
	explored[y][x] = true
	return true
}

func explore(region [][]byte, x, y int) int {
	var explored [][]bool
	for y := range region {
		row := make([]bool, len(region[y]))
		explored = append(explored, row)
	}
	explored[y][x] = true
	next := []coord{{x: x, y: y}}
	for steps := 0; len(next) > 0; steps++ {
		var queue []coord
		for _, n := range next {
			if region[n.y][n.x] == 'S' {
				return steps
			}
			if isValid(region, explored, n.x, n.y-1) {
				queue = append(queue, coord{x: n.x, y: n.y - 1})
			}
			if isValid(region, explored, n.x, n.y+1) {
				queue = append(queue, coord{x: n.x, y: n.y + 1})
			}
			if isValid(region, explored, n.x-1, n.y) {
				queue = append(queue, coord{x: n.x - 1, y: n.y})
			}
			if isValid(region, explored, n.x+1, n.y) {
				queue = append(queue, coord{x: n.x + 1, y: n.y})
			}
		}
		next = queue
	}
	return 0
}

func navigate(region [][]byte) int {
	var robots []coord
	for y := range region {
		for x := range region[y] {
			if region[y][x] == '@' {
				robots = append(robots, coord{x: x, y: y})
			}
		}
	}
	var ans int
	for _, r := range robots {
		steps := explore(region, r.x, r.y)
		ans += steps
	}
	return ans
}

func part1(in [][][]byte) int {
	ans := 1
	for _, region := range in {
		ans *= navigate(region)
	}
	return ans
}

func posKey(robots []coord) string {
	var s string
	for k, v := range robots {
		s += fmt.Sprintf("bot %d,%d,%d|", k, v.x, v.y)
	}
	return s
}

func move(region [][]byte, costs [][]int, robot []coord, queue *states, seen map[string]int, steps, dx, dy int) int {
	var newBot []coord
	for _, r := range robot {
		nx, ny := r.x+dx, r.y+dy
		if region[ny][nx] == '#' {
			nx, ny = r.x, r.y
		}
		newBot = append(newBot, coord{x: nx, y: ny})
	}
	key := posKey(newBot)
	newStep := steps + 1
	s, ok := seen[key]
	if !ok || s > newStep {
		seen[key] = newStep
		var done int
		for _, r := range newBot {
			if region[r.y][r.x] == 'S' {
				done++
			}
		}
		if done == len(newBot) {
			return newStep
		}
		stars := calcAStar(costs, newBot, newStep)
		heap.Push(queue, &state{
			robots: newBot,
			steps:  newStep,
			stars:  stars,
		})
	}
	return 0
}

func valid(region [][]byte, costs [][]int, cost, x, y int) (coord, bool) {
	if region[y][x] == '#' || costs[y][x] <= cost {
		return coord{}, false
	}
	costs[y][x] = cost
	return coord{x: x, y: y}, true
}

func updateCosts(region [][]byte, cost [][]int, x, y int) {
	queue := []coord{{x: x, y: y}}
	for steps := 1; len(queue) > 0; steps++ {
		var next []coord
		for _, n := range queue {
			if c, ok := valid(region, cost, steps, n.x, n.y-1); ok {
				next = append(next, c)
			}
			if c, ok := valid(region, cost, steps, n.x, n.y+1); ok {
				next = append(next, c)
			}
			if c, ok := valid(region, cost, steps, n.x-1, n.y); ok {
				next = append(next, c)
			}
			if c, ok := valid(region, cost, steps, n.x+1, n.y); ok {
				next = append(next, c)
			}
		}
		queue = next
	}
}

type state struct {
	robots []coord
	steps  int
	stars  int
}

type states []*state

func (a states) Len() int           { return len(a) }
func (a states) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a states) Less(i, j int) bool { return a[i].stars < a[j].stars }
func (a *states) Push(x any) {
	item := x.(*state)
	*a = append(*a, item)
}
func (a *states) Pop() any {
	old := *a
	n := len(old)
	item := old[n-1]
	*a = old[0 : n-1]
	return item
}

func calcAStar(costs [][]int, robots []coord, steps int) int {
	var max int
	for _, v := range robots {
		cost := costs[v.y][v.x]
		if cost > max {
			max = cost
		}
	}
	return max + steps
}

func moveTogether(region [][]byte) int {
	var robots []coord
	var end []coord
	for y := range region {
		for x := range region[y] {
			if region[y][x] == '@' {
				robots = append(robots, coord{x: x, y: y})
			}
			if region[y][x] == 'S' {
				end = append(end, coord{x: x, y: y})
			}
		}
	}
	var costs [][]int
	for y := range region {
		cost := make([]int, len(region[y]))
		for x := range region[y] {
			switch region[y][x] {
			case '#':
				cost[x] = -1
			case 'S':
				cost[x] = 0
			default:
				cost[x] = 999
			}
		}
		costs = append(costs, cost)
	}
	for _, v := range end {
		updateCosts(region, costs, v.x, v.y)
	}
	queue := states{
		{
			robots: robots,
			steps:  0,
			stars:  calcAStar(costs, robots, 0),
		},
	}
	heap.Init(&queue)

	seen := make(map[string]int)
	seen[posKey(robots)] = 0
	for len(queue) > 0 {
		s := heap.Pop(&queue).(*state)
		steps := move(region, costs, s.robots, &queue, seen, s.steps, 0, -1)
		if steps != 0 {
			return steps
		}
		steps = move(region, costs, s.robots, &queue, seen, s.steps, 0, 1)
		if steps != 0 {
			return steps
		}
		steps = move(region, costs, s.robots, &queue, seen, s.steps, -1, 0)
		if steps != 0 {
			return steps
		}
		steps = move(region, costs, s.robots, &queue, seen, s.steps, 1, 0)
		if steps != 0 {
			return steps
		}
	}
	return 0
}

func part2(in [][][]byte) int {
	ans := 1
	for _, region := range in {
		steps := moveTogether(region)
		ans *= steps
	}
	return ans
}
