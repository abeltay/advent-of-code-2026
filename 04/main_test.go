package main

import (
	"testing"
)

func TestParts(t *testing.T) {
	got := part1("testdata/test.txt")
	want := 16
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	got2 := part2("testdata/test2.txt")
	want2 := 16
	if got2 != want2 {
		t.Fatalf("got %v want %v", got2, want2)
	}

	// fmt.Println("Running input.txt")
	// actualFile := "testdata/input.txt"
	// fmt.Println("Answer for part 1:", part1(actualFile))
	// fmt.Println("Answer for part 2:", part2(actualFile))
}
