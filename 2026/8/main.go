package main

import "fmt"

type Input struct {
	seed          string
	start, length int
}

var (
	TEST_INPUT = Input{
		seed:   "abcde",
		start:  60,
		length: 8,
	}

	REAL_INPUT = Input{
		seed:   "gsvckrtf",
		start:  1476,
		length: 16,
	}
)

func main() {
	fmt.Println(solve1(REAL_INPUT))
}

func reverse(str string) string {
	out := ""
	for _, s := range str {
		out = string(s) + out
	}
	return out
}

func solve1(input Input) string {
	str := input.seed
	n := 1

	for len(str) < input.start+input.length {
		var repeat string
		if n == 1 {
			repeat = string(str[0])
		} else {
			repeat = str[n-1:]
			repeat = repeat[0:n]
		}

		repeat = reverse(repeat)

		str += repeat
		n++
	}

	return str[input.start-1 : input.start-1+input.length]
}
