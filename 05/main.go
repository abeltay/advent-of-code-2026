package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) []string {
	in := utilities.ParseFile(filename)

	str := strings.Split(in[0], " ")
	var instructions []string
	for _, v := range str {
		instructions = append(instructions, v[1:len(v)-1])
	}
	return instructions
}

func pushButton(button string, cur int) int {
	if button[0] == '*' {
		num, err := strconv.Atoi(button[1:])
		if err != nil {
			fmt.Println(err)
		}
		return cur * num
	}
	if button[0] == '/' {
		num, err := strconv.Atoi(button[1:])
		if err != nil {
			fmt.Println(err)
		}
		return cur / num
	}
	var next string
	switch {
	case strings.Contains(button, "->"):
		nums := strings.Split(button, "->")
		str := strconv.Itoa(cur)
		next = strings.ReplaceAll(str, nums[0], nums[1])
	case button == "oct":
		next = strconv.FormatInt(int64(cur), 8)
	case button == "bksp":
		str := strconv.Itoa(cur)
		if len(str) <= 1 {
			next = "0"
			break
		}
		next = str[0 : len(str)-1]
	default:
		next = strconv.Itoa(cur)
		next += button
	}
	num, err := strconv.Atoi(next)
	if err != nil {
		fmt.Println(err)
	}
	return num
}

func pushButtons(buttons []string, seen map[int]bool, prev []int) []int {
	var next []int
	for _, p := range prev {
		for _, b := range buttons {
			num := pushButton(b, p)
			if num > 9999 || seen[num] {
				continue
			}
			seen[num] = true
			next = append(next, num)
		}
	}
	return next
}

func part1(filename string) int {
	in := parseInput(filename)
	seen := make(map[int]bool)
	seen[0] = true
	nums := []int{0}
	for range 3 {
		nums = pushButtons(in, seen, nums)
	}
	var ans int
	for k := range seen {
		ans += k
	}
	return ans
}

func part2(filename string) int {
	in := parseInput(filename)
	seen := make(map[int]bool)
	seen[0] = true
	nums := []int{0}
	for len(nums) > 0 {
		nums = pushButtons(in, seen, nums)
	}
	var ans int
	for k := range seen {
		ans += k
	}
	return ans
}
