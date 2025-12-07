package main

import (
	"log"
	"strconv"
	"strings"

	"git.mattmohan.com/matt/advent2025/days"
)

func GetDay() days.Day {
	return days.Day{
		Number: 6,
		Name:   "Trash Compactor",
		Parts: [2]days.DayPart{
			{PartFunc: part1},
			{PartFunc: part2},
		},
	}
}

const (
	STATE_MULT = iota
	STATE_ADD
)

func parseInput(inputChars []byte) (nums []int64, operators []byte) {
	nums = make([]int64, 0)
	operators = make([]byte, 0)

	line := 0

	for i := 0; i < len(inputChars); i++ {
		switch inputChars[i] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			currentNum := int64(inputChars[i] - '0')
			for j := i + 1; j < len(inputChars) && inputChars[j] >= '0' && inputChars[j] <= '9'; j++ {
				currentNum = currentNum*10 + int64(inputChars[j]-'0')
				i = j
			}
			nums = append(nums, currentNum)
		case '\n':
			line++
		case '+', '*':
			operators = append(operators, inputChars[i])
		default:
			// Ignore other characters (like spaces)
		}
	}
	return nums, operators
}

func part1(inputChars []byte, result chan string, progress chan float64) {
	defer close(result)
	defer close(progress)
	nums, operators := parseInput(inputChars)
	width := len(operators)

	count := int64(0)
	for col := range operators {
		switch operators[col] {
		case '+':
			tmp := int64(0)
			for cell := col; cell < len(nums); cell += width {
				tmp += nums[cell]
			}
			count += tmp
		case '*':
			tmp := int64(1)
			for cell := col; cell < len(nums); cell += width {
				tmp *= nums[cell]
			}
			count += tmp
		default:
			log.Printf("Unexpected operator %c at column %d", operators[col], col)
		}
		progress <- float64(col) / float64(width-1)
	}
	result <- strconv.FormatInt(count, 10)
}

func part2(inputChars []byte, result chan string, progress chan float64) {
	defer close(result)
	defer close(progress)

	// Grab the last line and track the start of each operation (the operator is always in the leftmost column)
	allLines := strings.Split(string(inputChars), "\n")
	operatorLine := allLines[len(allLines)-1]
	numberLines := allLines[0 : len(allLines)-1]

	operationStartIdxs := make([]int, 0)
	for i := 0; i < len(operatorLine); i++ {
		if operatorLine[i] == '+' || operatorLine[i] == '*' {
			operationStartIdxs = append(operationStartIdxs, i)
		}
	}
	operationStartIdxs = append(operationStartIdxs, len(operatorLine)+1) // Add a sentinel at the end

	count := int64(0)
	// Iterator through each operation and compute the result
	for i := range operationStartIdxs[0 : len(operationStartIdxs)-1] {
		progress <- float64(i) / float64(len(operationStartIdxs)-1)
		// Process each operator column
		switch operatorLine[operationStartIdxs[i]] {
		case '+':
			tmp := int64(0)
			for j := operationStartIdxs[i]; j < operationStartIdxs[i+1]; j++ {
				currentNum := int64(0)
				for _, line := range numberLines {
					if j >= len(line) {
						continue
					}
					if line[j] == ' ' {
						continue
					}
					currentNum = currentNum*10 + int64(line[j]-'0')
				}
				tmp += currentNum
			}
			count += tmp
		case '*':
			tmp := int64(1)
			for j := operationStartIdxs[i]; j < operationStartIdxs[i+1]; j++ {
				currentNum := int64(0)
				for _, line := range numberLines {
					if line[j] == ' ' {
						continue
					}
					currentNum = currentNum*10 + int64(line[j]-'0')
				}
				if currentNum == 0 {
					continue
				}
				tmp *= currentNum
			}
			count += tmp
		}
	}
	result <- strconv.FormatInt(count, 10)
}
