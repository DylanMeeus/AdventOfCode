package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(solve2())
}

type Calculator struct {
	value int
}

func (c *Calculator) enter(s string) {
	str := strconv.Itoa(c.value)
	str += s
	v, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	if len(str) > 4 {
		return
	}
	c.value = v
}

func (c *Calculator) mult(i int) {
	if c.value*i > 9999 {
		return
	}
	c.value *= i
}

func (c *Calculator) div(i int) {
	if i == 0 {
		panic("div by zero")
	}
	c.value /= i
}

func (c *Calculator) oct() {
	octStr := strconv.FormatInt(int64(c.value), 8)
	if len(octStr) > 4 {
		return
	}
	v, err := strconv.Atoi(octStr)
	if err != nil {
		panic(err)
	}
	c.value = v
}

func (c *Calculator) backspace() {
	str := strconv.Itoa(c.value)
	if len(str) == 1 {
		c.value = 0
		return
	}
	i, err := strconv.Atoi(str[0 : len(str)-1])
	if err != nil {
		panic(err)
	}
	c.value = i
}

func (c *Calculator) replace(a, b string) {
	valueString := strconv.Itoa(c.value)
	rep := strings.Replace(valueString, a, b, -1)
	v, err := strconv.Atoi(rep)
	if err != nil {
		panic(err)
	}
	c.value = v
}

func (c Calculator) display() {
	fmt.Println(c.value)
}

func solve2() int {
	funcs := parseToFunctions()

	sum := 0
	// unique values encountered, can be used to detect cycles..
	uniq := map[int]bool{}

	exhausted := map[int]bool{}

	var recurse func(*Calculator, int)
	recurse = func(c *Calculator, pathL int) {
		if exhausted[c.value] {
			return
		}
		for _, f := range funcs {
			newCalc := &Calculator{c.value}
			f(newCalc)
			res := newCalc.value
			if _, ok := uniq[res]; !ok {
				uniq[res] = true
				recurse(newCalc, pathL+1)
			}
		}
		exhausted[c.value] = true
	}

	c := &Calculator{}
	recurse(c, 0)

	for i, _ := range uniq {
		sum += i
	}

	return sum
}

// find the maximum combination you can create with the input numbers
func solve1() int {
	funcs := parseToFunctions()
	perms := createPermutations(funcs)

	sum := 0
	uniq := map[int]bool{}
	for _, perm := range perms {
		c := &Calculator{}
		for _, p := range perm {
			p(c)
		}
		uniq[c.value] = true
	}
	for k, _ := range uniq {
		sum += k
	}
	return sum
}

func createPermutations(fs []func(*Calculator)) [][]func(*Calculator) {
	// take 3 functions, with each possible combination of functions
	// and in each random order..
	out := [][]func(*Calculator){}
	for a := 0; a < len(fs); a++ {
		out = append(out, []func(*Calculator){fs[a]})
		for b := 0; b < len(fs); b++ {
			out = append(out, []func(*Calculator){fs[a], fs[b]})
			for c := 0; c < len(fs); c++ {
				out = append(out, []func(*Calculator){fs[a], fs[b], fs[c]})
			}
		}
	}
	return out
}

func parseToTestFunctions() []func(*Calculator) {
	funcs := []func(c *Calculator){
		func(c *Calculator) {
			c.enter("9")
		},
		func(c *Calculator) {
			c.mult(9)
		},
		func(c *Calculator) {
			c.div(2)
		},
		func(c *Calculator) {
			c.replace("1", "9")
		},
		func(c *Calculator) {
			c.oct()
		},

		func(c *Calculator) {
			c.backspace()
		},
	}

	return funcs
}

func parseToFunctions() []func(*Calculator) {
	funcs := []func(c *Calculator){
		func(c *Calculator) {
			c.enter("1")
		},
		func(c *Calculator) {
			c.enter("7")
		},
		func(c *Calculator) {
			c.mult(6)
		},
		func(c *Calculator) {
			c.mult(8)
		},
		func(c *Calculator) {
			c.div(2)
		},
		func(c *Calculator) {
			c.replace("1", "9")
		},
		func(c *Calculator) {
			c.replace("0", "3")
		},
		func(c *Calculator) {
			c.oct()
		},

		func(c *Calculator) {
			c.backspace()
		},
	}

	return funcs
}
