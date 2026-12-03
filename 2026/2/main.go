package main

import (
	"fmt"
	"io/ioutil"
)

type edge struct {
	a, b string
}

var (
	field = "roygbv"
	// vrvbvg -> from r what is the furthest we can go? r, from r again the next is v
	// the distance between each is always fixed...

	gW = map[edge]int{}
)

func main() {
	fmt.Println(solve1())
	fmt.Println(solve2())
}

func constructGraph() map[edge]int {
	// figure out the max distance for each
	m := map[edge]int{}
	easyField := field + field
	for i := 0; i < len(field); i++ {
		for j := i + 1; j < len(easyField); j++ {
			a := string(field[i])
			b := string(easyField[j])
			distance := j - i
			m[edge{a, b}] = distance
			if easyField[j] == field[i] {
				break
			}
		}
	}
	return m
}

func solve2() int {
	instr := parseInput()
	m := constructGraph()
	// at each position, we pick the best "jump to" point and remove it from our set of
	// options.. :)
	steps := 0
	current := "r"
	for len(instr) > 0 {
		// what's the best jump, max is always a 6..
		nextInstr := ""
		maxJmp := 0
		idx := 0
		for i, instr := range instr {
			distance := m[edge{current, string(instr)}]
			if distance > maxJmp {
				idx = i
				nextInstr = string(instr)
				maxJmp = distance
				if distance == 6 {
					break
				}
			}
		}
		// now we know the best jump instruction..
		current = nextInstr
		steps += maxJmp
		// we remove the index from instr
		out := ""
		for j, x := range instr {
			if j != idx {
				out += string(x)
			}
		}
		instr = out
	}

	return steps
}

func solve1() int {
	instr := parseInput()
	m := constructGraph()
	fmt.Println(m)
	steps := 0
	current := "r"
	for _, char := range instr {
		steps += m[edge{current, string(char)}]
		current = string(char)
	}

	return steps
}

func parseInput() string {
	instructions, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return string(instructions)[0 : len(instructions)-1]
}
