package main

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

type resolver func() Point

func main() {
	m := readInput()
	fmt.Println(m["SHOVEL"]())
}

func strToPoint(s string) Point {
	parts := strings.Split(s, ",")
	xs, err := strconv.Atoi(parts[0])
	if err != nil {
		panic(err)
	}
	ys, err := strconv.Atoi(parts[1])
	if err != nil {
		panic(err)
	}
	return Point{xs, ys}
}

func midPoint(pa, pb Point) Point {
	return Point{
		x: (pa.x + pb.x) / 2,
		y: (pa.y + pb.y) / 2,
	}
}

func readInput() map[string]resolver {
	f, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(f), "\n")

	m := map[string]resolver{}

	/*
		m["A"] = func() Point {
			return Point{10606, 13707}
		}
		m["B"] = func() Point {
			p := m["A"]()
			return Point{p.x + 17, p.y - 161}
		}
	*/

	for _, line := range lines {
		parts := strings.Split(line, " ")
		if strings.Contains(line, "at") {
			idx := parts[0]
			coords := strToPoint(parts[3])
			m[idx] = func() Point { return coords }
		}
		if strings.Contains(line, "from") {
			coords := strToPoint(parts[2])
			target := parts[0]
			source := parts[len(parts)-1]
			m[target] = func() Point {
				ps := m[source]()
				return Point{ps.x + coords.x, ps.y + coords.y}
			}
		}
		if strings.Contains(line, "between") {
			idx := parts[0]
			pointA := parts[3]
			pointB := parts[5]
			m[idx] = func() Point {
				pA := m[pointA]()
				pB := m[pointB]()
				// half way between..
				return midPoint(pA, pB)
			}
		}
	}

	return m

}
