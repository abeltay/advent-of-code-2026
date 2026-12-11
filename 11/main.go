package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

func parseInput(filename string) []string {
	return utilities.ParseFile(filename)
}

func fulfilCondition(s []string, acc int) bool {
	if len(s) <= 5 {
		return true
	}
	num, err := strconv.Atoi(s[8])
	if err != nil {
		fmt.Println(err)
	}
	if s[7] == "<" {
		return acc < num
	}
	return acc > num
}

func processInstruction(instr string, acc int) int {
	s := strings.Split(instr, " ")
	if !fulfilCondition(s, acc) {
		return acc
	}
	if s[3] == "+" {
		num, err := strconv.Atoi(s[4])
		if err != nil {
			fmt.Println(err)
		}
		return acc + num
	}
	num, err := strconv.Atoi(s[2])
	if err != nil {
		fmt.Println(err)
	}
	return num - acc
}

func part1(in []string) int {
	const item = 2026
	acc := item
	for _, row := range in {
		acc = processInstruction(row, acc)
	}
	return acc
}

type minMax struct {
	min int
	max int
}

type minMaxes []minMax

func (a minMaxes) Len() int           { return len(a) }
func (a minMaxes) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a minMaxes) Less(i, j int) bool { return a[i].min < a[j].min }

func reverseCalculate(s []string, acc minMax) minMax {
	if s[3] == "+" {
		num, err := strconv.Atoi(s[4])
		if err != nil {
			fmt.Println(err)
		}
		return minMax{
			min: acc.min - num,
			max: acc.max - num,
		}
	} else {
		num, err := strconv.Atoi(s[2])
		if err != nil {
			fmt.Println(err)
		}
		return minMax{
			min: num - acc.max,
			max: num - acc.min,
		}
	}

}

func ranges(instr []string, split minMax) []minMax {
	if len(instr) == 5 {
		return []minMax{reverseCalculate(instr, split)}
	}
	num, err := strconv.Atoi(instr[8])
	if err != nil {
		fmt.Println(err)
	}
	var newSplits []minMax
	if instr[7] == "<" {
		if split.min >= num {
			newSplits = append(newSplits, split)
		}
		if split.min < num && num <= split.max {
			newSplits = append(newSplits, minMax{num, split.max})
		}
	} else {
		if split.max <= num {
			newSplits = append(newSplits, split)
		}
		if split.min <= num && num < split.max {
			newSplits = append(newSplits, minMax{split.min, num})
		}
	}
	oppo := reverseCalculate(instr, split)
	if instr[7] == "<" {
		if oppo.max < num {
			newSplits = append(newSplits, oppo)
		}
		if oppo.min < num && num <= oppo.max {
			newSplits = append(newSplits, minMax{oppo.min, num - 1})
		}
	} else {
		if oppo.min > num {
			newSplits = append(newSplits, oppo)
		}
		if oppo.min <= num && num < oppo.max {
			newSplits = append(newSplits, minMax{num + 1, oppo.max})
		}
	}
	return newSplits
}

func compressRanges(ranges []minMax) []minMax {
	sort.Sort(minMaxes(ranges))
	var compress []minMax
	prev := ranges[0]
	for i := 1; i < len(ranges); i++ {
		if prev.max+1 >= ranges[i].min {
			prev.max = ranges[i].max
		} else {
			compress = append(compress, prev)
			prev = ranges[i]
		}
	}
	compress = append(compress, prev)
	return compress
}

func part2(in []string) int {
	const item = 2026
	splits := []minMax{{min: item, max: item}}
	for _, row := range slices.Backward(in) {
		instr := strings.Split(row, " ")
		var next []minMax
		for _, split := range splits {
			s := ranges(instr, split)
			next = append(next, s...)
		}
		splits = compressRanges(next)
	}
	var ans int
	for _, v := range splits {
		ans += v.max - v.min + 1
	}
	return ans
}
