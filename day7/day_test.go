package main

import (
	"testing"
)

var textInput = []byte(`.......S.......
...............
.......^.......
...............
......^.^......
...............
.....^.^.^.....
...............
....^.^...^....
...............
...^.^...^.^...
...............
..^...^.....^..
...............
.^.^.^.^.^...^.
...............`)

func TestPart1(t *testing.T) {
	// Placeholder test for Part 1
	expected := "21"
	resultChan := make(chan string)
	progressChan := make(chan float64, 500)
	go part1(textInput, resultChan, progressChan)
	result := <-resultChan
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestPart2(t *testing.T) {
	// Placeholder test for Part 2
	expected := "40"
	resultChan := make(chan string)
	progressChan := make(chan float64, 500)
	go part2(textInput, resultChan, progressChan)
	result := <-resultChan
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
