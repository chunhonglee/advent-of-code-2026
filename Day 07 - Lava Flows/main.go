// package main
//
// import (
// 	"bufio"
// 	"fmt"
// 	"io"
// 	"log"
// 	"os"
// 	"strconv"
// 	"strings"
// )
//
// type Point struct {
// 	x int
// 	y int
// }
//
// var mapping = make(map[string]string)
//
// func parsePoint(input string) Point {
// 	splits := strings.Split(input, ",")
// 	x, err := strconv.Atoi(splits[0])
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	y, err := strconv.Atoi(splits[1])
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	return Point{x: x, y: y}
// }
//
// func parseInput(input string) Point {
// 	command := mapping[input]
// 	switch {
// 	case strings.Contains(command, "is at"):
// 		parts := strings.SplitAfter(command, "is at ")
// 		point := parsePoint(parts[1])
// 		return point
// 	case strings.Contains(command, "is between"):
// 		parts := strings.SplitAfter(command, "is between ")
// 		splits := strings.Split(parts[1], " and ")
//
// 		left := parseInput(splits[0])
// 		right := parseInput(splits[1])
//
// 		x := (left.x + right.x) / 2
// 		y := (left.y + right.y) / 2
//
// 		return Point{x: x, y: y}
// 	case strings.Contains(command, "from"):
// 		parts := strings.SplitAfter(command, "is ")
// 		splits := strings.Split(parts[1], " from ")
//
// 		left := parsePoint(splits[0])
// 		right := parseInput(splits[1])
//
// 		x := left.x + right.x
// 		y := left.y + right.y
//
// 		return Point{x: x, y: y}
// 	}
//
// 	log.Fatal("Invalid command found")
// 	return Point{x: 0, y: 0}
// }
//
// func main() {
// 	file, err := os.Open("input.txt")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()
//
// 	scanner := bufio.NewScanner(file)
// 	for scanner.Scan() {
// 		input := scanner.Text()
// 		parts := strings.SplitN(input, " ", 2)
//
// 		key := parts[0]
// 		mapping[key] = input
// 	}
//
// 	if _, err := file.Seek(0, io.SeekStart); err != nil {
// 		log.Fatal(err)
// 	}
//
// 	result := parseInput("SHOVEL")
// 	fmt.Printf("%v,%v\n", result.x, result.y)
// }

package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x float64
	y float64
}

// Equation means: sum of (terms[name] * position of name) = value.
// For example "B is +17,-161 from A" becomes B - A = (17,-161).
type Equation struct {
	terms map[string]float64
	value Point
}

var equations []*Equation

func parsePoint(input string) Point {
	splits := strings.Split(input, ",")
	x, err := strconv.Atoi(splits[0])
	if err != nil {
		log.Fatal(err)
	}
	y, err := strconv.Atoi(splits[1])
	if err != nil {
		log.Fatal(err)
	}

	return Point{x: float64(x), y: float64(y)}
}

func parseInput(input string) *Equation {
	parts := strings.SplitN(input, " ", 2)
	key := parts[0]

	equation := &Equation{terms: make(map[string]float64)}
	switch {
	case strings.Contains(input, "is at"):
		// X = point
		parts := strings.SplitAfter(input, "is at ")
		equation.terms[key] += 1
		equation.value = parsePoint(parts[1])
	case strings.Contains(input, "is between"):
		// Z = (X + Y) / 2, so 2Z - X - Y = 0
		parts := strings.SplitAfter(input, "is between ")
		splits := strings.Split(parts[1], " and ")
		equation.terms[key] += 2
		equation.terms[splits[0]] -= 1
		equation.terms[splits[1]] -= 1
	case strings.Contains(input, "from"):
		// Y = X + offset, so Y - X = offset
		parts := strings.SplitAfter(input, "is ")
		splits := strings.Split(parts[1], " from ")
		equation.terms[key] += 1
		equation.terms[splits[1]] -= 1
		equation.value = parsePoint(splits[0])
	default:
		log.Fatal("Invalid command found")
	}

	removeZeros(equation)
	return equation
}

func removeZeros(equation *Equation) {
	for name, factor := range equation.terms {
		if math.Abs(factor) < 1e-9 {
			delete(equation.terms, name)
		}
	}
}

// substitute removes name from target using source (which contains name).
func substitute(target *Equation, source *Equation, name string) {
	factor := target.terms[name] / source.terms[name]
	for other, value := range source.terms {
		target.terms[other] -= factor * value
	}
	target.value.x -= factor * source.value.x
	target.value.y -= factor * source.value.y
	removeZeros(target)
}

// solve works through the equations one by one: it picks a location from
// each equation and substitutes it away everywhere else. What remains is,
// for each picked location, an equation in terms of only the locations that
// couldn't be pinned down.
func solve() map[string]*Equation {
	solved := make(map[string]*Equation)
	for _, equation := range equations {
		for name, previous := range solved {
			if _, ok := equation.terms[name]; ok {
				substitute(equation, previous, name)
			}
		}
		if len(equation.terms) == 0 {
			continue // nothing new in this one
		}

		var name string
		for name = range equation.terms {
			break
		}
		for _, previous := range solved {
			if _, ok := previous.terms[name]; ok {
				substitute(previous, equation, name)
			}
		}
		solved[name] = equation
	}
	return solved
}

func find(solved map[string]*Equation, name string) (Point, bool) {
	equation, ok := solved[name]
	if !ok || len(equation.terms) != 1 {
		return Point{}, false
	}
	factor := equation.terms[name]
	return Point{x: equation.value.x / factor, y: equation.value.y / factor}, true
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		input := scanner.Text()
		if input == "" {
			continue
		}
		equations = append(equations, parseInput(input))
	}

	solved := solve()
	for _, name := range []string{"SHOVEL", "X"} {
		result, ok := find(solved, name)
		if !ok {
			fmt.Printf("%v: could not be found\n", name)
			continue
		}
		fmt.Printf("%v: %v,%v\n", name, math.Round(result.x), math.Round(result.y))
	}
}
