package main

import (
	"testing"
)

var textInput = []byte(`123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   + `)

func TestPart1(t *testing.T) {
	// Placeholder test for Part 1
	expected := "4277556"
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
	expected := "3263827"
	resultChan := make(chan string)
	progressChan := make(chan float64, 500)
	go part2(textInput, resultChan, progressChan)
	result := <-resultChan
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
