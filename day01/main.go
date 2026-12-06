package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const sample = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func part1(input string) int {
	counts := make(map[int]int)

	for x := range strings.FieldsSeq(input) {
		n, _ := strconv.Atoi(x)
		counts[n]++
	}

	var top [3]int

	for n, count := range counts {
		if count > counts[top[0]] {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = n
		} else if count > counts[top[1]] {
			top[2] = top[1]
			top[1] = n
		} else if count > counts[top[2]] {
			top[2] = n
		}
	}

	return top[0] * top[1] * top[2]
}

func part2(input string) int {
	counts := make(map[int]int)
	for x := range strings.FieldsSeq(input) {
		n, _ := strconv.Atoi(x)
		counts[n]++
	}

	var bottom [3]int
	counts[0] = math.MaxInt // 0 nao eh um numero valido do input

	for n, count := range counts {
		if count < counts[bottom[0]] {
			bottom[2] = bottom[1]
			bottom[1] = bottom[0]
			bottom[0] = n
		} else if count < counts[bottom[1]] {
			bottom[2] = bottom[1]
			bottom[1] = n
		} else if count < counts[bottom[2]] {
			bottom[2] = n
		}
	}

	return bottom[0] * bottom[1] * bottom[2]
}
func main() {
	s := strings.Trim(sample, "\r\n")
	fmt.Println("sample part 1:", part1(s)) // 186276
	fmt.Println("sample part 2:", part2(s)) // 193050

	data, err := os.ReadFile("inputs/input1.txt")
	if err != nil {
		panic(err)
	}
	input := strings.Trim(string(data), "\r\n")
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
