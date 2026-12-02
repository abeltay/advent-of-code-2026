package main

import (
	"testing"
)

func TestParts(t *testing.T) {
	got := part1("obbvb")
	want := 16
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part1("roygbv")
	want = 11
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part1("vbgyor")
	want = 30
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part1("vvvvvv")
	want = 35
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part2("rybryb")
	want = 32
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part2("vrvbvg")
	want = 33
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part2("groovyyoyo")
	want = 55
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got = part2("roygbvroygbvroygbv")
	want = 103
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}

	// fmt.Println("Running input.txt")
	// in := parseInput("testdata/input.txt")
	// fmt.Println("Answer for part 1:", part1(in))
	// fmt.Println("Answer for part 2:", part2(in))
}
