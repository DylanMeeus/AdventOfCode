package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

func main() {
	//fmt.Println(solve1())
	fmt.Println(solve2())
}

func findIndices(needle string, stack string) []int {
	out := []int{}

	for i, char := range stack {
		if string(char) == needle {
			out = append(out, i)
		}
	}

	return out
}

func contains(i int, is []int) bool {
	for _, x := range is {
		if i == x {
			return true
		}
	}
	return false
}

func buildPattern(size int, badge string, charmap map[string][]int, placeholders []int) (string, bool) {
	pattern := ""

	var validChar func(int, string) bool
	validChar = func(idx int, char string) bool {
		for idx < len(badge) {
			if !(string(badge[idx]) == char || string(badge[idx]) == "?") {
				return false
			}
			idx += size
		}
		return true
	}

outer:
	for i := 0; i < size; i++ {
		// figure out which letter to take
		for key, _ := range charmap {
			if validChar(i, key) {
				pattern += key
				continue outer
			}
		}
		return "", false
	}

	return pattern, true
}

func minForBadge(badge string) int {
	if len(badge) == 0 {
		return 0
	}
	chars := map[string][]int{}
	placeholders := []int{}
	for i, char := range badge {
		schar := string(char)
		if string(schar) != "?" {
			chars[schar] = append(chars[schar], i)
		} else {
			placeholders = append(placeholders, i)
		}
	}

	if len(chars) == 0 {
		// account for only '?' in barcode
		return 1
	}

	minSize := len(chars)
	for N := minSize; N <= len(badge); N++ {
		_, valid := buildPattern(N, badge, chars, placeholders)
		if valid {
			return N
		}
	}
	panic(fmt.Sprintf("this fubar'd for %v", badge))
	return -1
}

func solve2() int {
	badges := readInput()
	badge := ""

	for _, x := range badges {
		badge += x
	}

	return minForBadge(badge)
}

func solve1() int {
	//	badge := "o??v???y"
	//badge := "??bg?v??"

	badges := readInput()

	sum := 0
	for _, badge := range badges {
		x := minForBadge(badge)
		sum += x
	}

	return sum
}

func readInput() []string {
	f, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(f), "\n")
	return lines
}
