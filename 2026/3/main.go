package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

type Grid struct {
	m    map[point]string
	rows int
	cols int
}

type point struct {
	row, col int
}

func cp(a, b int) point {
	return point{a, b}
}

func main() {
	fmt.Println(solve1())
}

func findRectangles(p1 point, g Grid) int {
	// cast beam to the right, then down if you find another point

	rects := 0
	for newCol := p1.col + 1; newCol < g.cols; newCol++ {
		p2 := point{p1.row, newCol}
		if g.m[p2] == "#" {
			// check the rectangle bounds
			L := p2.col - p1.col
			p3 := point{p1.row + L, p1.col}
			p4 := point{p1.row + L, p2.col}
			if g.m[p3] == "#" && g.m[p4] == "#" {
				rects++
			}
		}
	}

	return rects
}

func solve1() int {
	g := parseInput()
	// now you need to count the rectangles

	sum := 0
	for i := 0; i < g.rows; i++ {
		for j := 0; j < g.cols; j++ {
			p := point{i, j}
			if g.m[p] == "#" {
				sum += findRectangles(p, g)
			}
		}
	}

	return sum
}

func parseInput() Grid {
	f, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(f), "\n")

	m := map[point]string{}
	for row, line := range lines {
		for col, char := range line {
			m[point{row, col}] = string(char)
		}
	}
	return Grid{m, len(lines), len(lines[0])}
}

func printField(m map[point]string) {
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			fmt.Print(m[point{i, j}])
		}
		fmt.Println()
	}
}
