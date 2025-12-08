package main

import (
	"maps"
	"strconv"
	"strings"

	"git.mattmohan.com/matt/advent2025/days"
)

func GetDay() days.Day {
	return days.Day{
		Number: 7,
		Name:   "Laboratories",
		Parts: [2]days.DayPart{
			{PartFunc: part1},
			{PartFunc: part2},
		},
	}
}

type Line []bool

func parseInput(inputChars []byte) (start int, lines []Line) {
	input := strings.Split(string(inputChars), "\n")
	for i := range input[0] {
		if input[0][i] == 'S' {
			start = i
			break
		}
	}
	if start <= 0 {
		panic("No start found")
	}

	lines = make([]Line, 0, len(input)-1)
	for _, lineStr := range input[0 : len(input)-1] {
		line := make(Line, len(lineStr))
		for i := range lineStr {
			if lineStr[i] == '^' {
				line[i] = true
			} else {
				line[i] = false
			}
		}
		lines = append(lines, line)
	}
	return start, lines
}

func part1(inputChars []byte, result chan string, progress chan float64) {
	defer close(result)
	defer close(progress)

	start, lines := parseInput(inputChars)
	width := len(lines[0])
	currentRays := make(map[int]bool, width)
	nextRays := make(map[int]bool, width)
	currentRays[start] = true

	count := int64(0)

	for row := 1; row < len(lines); row++ {
		clear(nextRays)
		for rayIdx := range currentRays {
			if !lines[row][rayIdx] {
				// Continue straight
				nextRays[rayIdx] = true
			} else {
				count++
				// Split left and right if possible
				if rayIdx > 0 {
					nextRays[rayIdx-1] = true
				}
				if rayIdx < width-1 {
					nextRays[rayIdx+1] = true
				}
			}
		}
		currentRays = maps.Clone(nextRays)
		progress <- float64(row) / float64(len(lines))
	}

	result <- strconv.FormatInt(count, 10)
}

func part2(inputChars []byte, result chan string, progress chan float64) {
	defer close(result)
	defer close(progress)

	start, lines := parseInput(inputChars)
	width := len(lines[0])
	currentRays := make(map[int]int, width)
	nextRays := make(map[int]int, width)
	currentRays[start] = 1

	count := int64(0)

	for row := 1; row < len(lines); row++ {
		clear(nextRays)
		// At each new ray point add the number of ways we could have arrived there to the current cell
		for rayIdx := range currentRays {
			if !lines[row][rayIdx] {
				// Continue straight
				nextRays[rayIdx] += currentRays[rayIdx]
			} else {
				if rayIdx > 0 {
					nextRays[rayIdx-1] += currentRays[rayIdx]
				}
				if rayIdx < width-1 {
					nextRays[rayIdx+1] += currentRays[rayIdx]
				}
			}
		}
		currentRays = maps.Clone(nextRays)
		progress <- float64(row) / float64(len(lines))
	}

	for _, v := range currentRays {
		count += int64(v)
	}
	result <- strconv.FormatInt(count, 10)
}
