package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/abeltay/advent-of-code-2026/utilities"
)

type line struct {
	seed   string
	start  int
	length int
}

func parseInput(filename string) line {
	in := utilities.ParseFile(filename)

	s := strings.Index(in[0], ": ")
	seed := in[0][s+2:]

	s = strings.Index(in[1], ": ")
	start, err := strconv.Atoi(in[1][s+2:])
	if err != nil {
		fmt.Println(err)
	}

	s = strings.Index(in[2], ": ")
	length, err := strconv.Atoi(in[2][s+2:])
	if err != nil {
		fmt.Println(err)
	}

	l := line{
		seed:   seed,
		start:  start,
		length: length,
	}
	return l
}

func password(seed string, start, length int) string {
	b := seed
	curLen := len(b)
	span := 0
	for curLen < start+length {
		for i := span; i >= 0; i-- {
			b += string(b[i])
		}
		span++
		b = b[1:]
		curLen += span
	}
	ptr := start - span - 1
	return b[ptr : ptr+length]
}

func part1(filename string) string {
	in := parseInput(filename)
	return password(in.seed, in.start, in.length)
}

func mapToSeed(length, pos int) int {
	end := length
	var step int
	for end <= pos {
		step++
		end += step
	}
	ptr := pos
	for step > 0 {
		end -= step
		step--
		for end <= ptr {
			ptr = step + (step - (ptr - end))
		}
	}
	return ptr
}

func part2(filename string) string {
	in := parseInput(filename)
	var password string
	for i := range in.length {
		cur := in.start + 100000000000000 + i - 1
		idx := mapToSeed(len(in.seed), cur)
		password += string(in.seed[idx])
	}
	return password
}
