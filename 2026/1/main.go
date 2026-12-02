package main

import (
	"fmt"
	"io/ioutil"
	"sort"
	"strconv"
	"strings"
)

type s struct {
	value int
	freq  int
}

func main() {
	fmt.Println(solve1())
	fmt.Println(solve2())
}

func parseAndSort() []s {
	arr := readInput()
	m := map[int]int{}
	for _, a := range arr {
		m[a]++
	}
	ss := []s{}
	for k, v := range m {
		ss = append(ss, s{k, v})
	}
	// sort the slice by the occurrence

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].freq < ss[j].freq
	})
	return ss
}

func solve2() int {
	ss := parseAndSort()
	return ss[0].value * ss[1].value * ss[2].value
}

func solve1() int {
	ss := parseAndSort()
	N := len(ss)
	return ss[N-1].value * ss[N-2].value * ss[N-3].value
}

func readInput() []int {
	f, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(f), "\n")
	out := make([]int, len(lines)-1)

	for i, line := range lines[0 : len(lines)-1] {
		var err error
		out[i], err = strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
	}

	return out
}
