package main

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(solve1())
}

func solve1() int {
	m := parseInput()
	fg := buildFullGraph(m)
	// we need to check each ID and figure out if all other IDs are reachable within 2 hops..
	adj := buildAdj(fg)
	_ = adj

	distanceMap := map[int]int{}

	i := 0
	for k, _ := range fg {
		fmt.Printf("checked %v out of %v\n", i, len(fg))
		i++
		maxDistance := findMax(traverse(k, fg))
		distanceMap[k] = maxDistance
	}

	minDistance := int(10e3)
	minK := 0
	for k, v := range distanceMap {
		if v < minDistance {
			minK = k
			minDistance = v
		}
	}
	return minK
}

func findMax(m map[int]int) int {
	mx := 0
	for _, v := range m {
		if v > mx {
			mx = v
		}
	}
	return mx
}

func contains(is []int, i int) bool {
	for _, x := range is {
		if i == x {
			return true
		}
	}
	return false
}

func buildFullGraph(m map[int][]int) map[int][]int {
	for k, v := range m {
		for _, id := range v {
			if !contains(m[id], k) {
				m[id] = append(m[id], k)
			}
		}
	}
	return m
}

// distance to each node returned..
func traverse(start int, fg map[int][]int) map[int]int {
	var recurse func(int, int)
	steps := map[int]int{}
	visited := map[int]bool{}
	recurse = func(curr, s int) {
		if steps[curr] == 0 || steps[curr] > s {
			steps[curr] = s
		} else {
			return
		}

		visited[curr] = true
		children := fg[curr]
		for _, c := range children {
			recurse(c, s+1)
		}
	}

	recurse(start, 0)
	return steps
}

func buildAdj(fg map[int][]int) [][]int {
	m := 0
	for k, _ := range fg {
		if k > m {
			m = k
		}
	}
	out := make([][]int, m)
	for i := 0; i < m; i++ {
		if out[i] == nil {
			out[i] = make([]int, m)
		}
		for j := 0; j < m; j++ {
			if out[j] == nil {
				out[j] = make([]int, m)
			}
			if i == j {
				out[i][j] = -1
			}
			if contains(fg[i], j) {
				out[i][j] = 1
				out[j][i] = 1
			}
		}
	}
	//printAdj(out)
	// now you fill out the adjacency matrix one step at a time

	for row := 0; row < m; row++ {
		for otherRow := row + 1; otherRow < m; otherRow++ {

		}
	}

	return nil
}

func toInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func parseInput() map[int][]int {
	f, err := ioutil.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	m := map[int][]int{}

	lines := strings.Split(string(f), "\n")

	parseLine := func(line string) (int, []int) {
		parts := strings.Split(line, "-")
		connected := strings.Split(parts[1], ",")
		root := parts[0]

		out := []int{}
		for _, i := range connected {
			out = append(out, toInt(i))
		}

		return toInt(root), out
	}

	for _, line := range lines {
		if line == "" {
			continue
		}
		r, c := parseLine(line)
		m[r] = c
	}

	return m
}

func printAdj(adj [][]int) {
	fmt.Print("  ")
	for i := 0; i < len(adj[0]); i++ {
		fmt.Printf(" %v ", i)
	}
	fmt.Println()
	for i := 0; i < len(adj); i++ {
		fmt.Printf("%v|", i)
		for j := 0; j < len(adj[i]); j++ {
			fmt.Printf(" %v ", adj[i][j])
		}
		fmt.Println()
	}
}
