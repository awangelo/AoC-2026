package main

import (
	"fmt"
	"os"
	"strings"
)

const sample = `
`

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}

func main() {
	s := strings.Trim(sample, "\r\n")
	fmt.Println("sample part 1:", part1(s))
	fmt.Println("sample part 2:", part2(s))

	data, err := os.ReadFile("inputs/input10.txt")
	if err != nil {
		panic(err)
	}
	input := strings.Trim(string(data), "\r\n")
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
