package main

import (
	"fmt"
	"os"
	"strings"
)

const sample = `
vbgyor
`

func colorToNumber(c byte) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return -1
	}
}

func part1(input string) int {
	travelCost := [6][6]int{
		{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6},
	}

	state := 0
	totalCost := 0

	for i := range len(input) {
		next := colorToNumber(input[i])
		totalCost += travelCost[state][next]
		state = next
	}

	return totalCost
}

func part2(input string) int {
	return 0
}

func main() {
	s := strings.Trim(sample, "\r\n")
	fmt.Println("sample part 1:", part1(s)) // 30
	fmt.Println("sample part 2:", part2(s))

	data, err := os.ReadFile("inputs/input2.txt")
	if err != nil {
		panic(err)
	}
	input := strings.Trim(string(data), "\r\n")
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
