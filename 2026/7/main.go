package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

type Point struct {
	x, y int
}

type resolver func() Point

func main() {

	m := readInput()

	fmt.Println(m)
	fmt.Println(m["B"]())
}

func readInput() map[string]resolver {
	f, err := ioutil.ReadFile("test_input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(f), "\n")
	_ = lines
	// parse all of them
	// they either encode a fixed position, or a function to get the position :)
	// what about using anonymous functions to parse it at runtime, but encode it previously?

	m := map[string]resolver{}

	m["A"] = func() Point {
		return Point{10606, 13707}
	}
	m["B"] = func() Point {
		p := m["A"]()
		return Point{p.x + 17, p.y - 161}
	}

	return m
}
