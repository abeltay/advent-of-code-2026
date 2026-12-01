package main

import (
	"log"
	"sort"
	"strconv"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) []int {
	in := utilities.ParseFile(filename)

	var arr []int
	for _, row := range in {
		num, err := strconv.Atoi(row)
		if err != nil {
			log.Fatalln(err)
		}
		arr = append(arr, num)
	}
	return arr
}

type numCount struct {
	num   int
	count int
}

type list []numCount

func (a list) Len() int           { return len(a) }
func (a list) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a list) Less(i, j int) bool { return a[i].count < a[j].count }

func convertToSortedNumCount(in []int) []numCount {
	m := make(map[int]int)
	for _, row := range in {
		m[row] = m[row] + 1
	}
	var arr []numCount
	for k, v := range m {
		nc := numCount{
			num:   k,
			count: v,
		}
		arr = append(arr, nc)
	}
	sort.Sort(list(arr))
	return arr
}

func part1(filename string) int {
	in := parseInput(filename)
	arr := convertToSortedNumCount(in)
	ans := 1
	for i := len(arr) - 3; i < len(arr); i++ {
		ans *= arr[i].num
	}
	return ans
}

func part2(filename string) int {
	in := parseInput(filename)
	arr := convertToSortedNumCount(in)
	ans := 1
	for i := range 3 {
		ans *= arr[i].num
	}
	return ans
}
