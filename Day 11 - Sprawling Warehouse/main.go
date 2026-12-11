package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	lo, hi int
}

func toInt(s string) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return num
}

// reverseInput takes the values acc may have AFTER the instruction,
// and returns the values it could have had BEFORE it.
func reverseInput(input string, after []Range) []Range {
	parts := strings.Split(input, " ")

	// Values of acc for which the instruction runs, and for which it is skipped
	run := Range{math.MinInt, math.MaxInt}
	skip := Range{1, 0} // empty

	if strings.Contains(input, "if") {
		value := toInt(parts[8])
		switch parts[7] {
		case "<":
			run = Range{math.MinInt, value - 1}
			skip = Range{value, math.MaxInt}
		case ">":
			run = Range{value + 1, math.MaxInt}
			skip = Range{math.MinInt, value}
		default:
			log.Fatal("Unknown condition")
		}
	}

	var before []Range
	add := func(r, limit Range) {
		r = Range{max(r.lo, limit.lo), min(r.hi, limit.hi)}
		if r.lo <= r.hi {
			before = append(before, r)
		}
	}

	for _, r := range after {
		// The instruction was skipped: acc did not change
		add(r, skip)

		// The instruction ran: undo it
		switch parts[3] {
		case "+": // acc + X
			x := toInt(parts[4])
			add(Range{r.lo - x, r.hi - x}, run)
		case "-": // X - acc
			x := toInt(parts[2])
			add(Range{x - r.hi, x - r.lo}, run)
		default:
			log.Fatal("Unknown command")
		}
	}

	return merge(before)
}

// merge joins overlapping and touching ranges so the list stays small
func merge(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int {
		return a.lo - b.lo
	})

	var merged []Range
	for _, r := range ranges {
		last := len(merged) - 1
		if last >= 0 && r.lo <= merged[last].hi+1 {
			merged[last].hi = max(merged[last].hi, r.hi)
		} else {
			merged = append(merged, r)
		}
	}
	return merged
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	ranges := []Range{{2026, 2026}}
	for _, line := range slices.Backward(lines) {
		ranges = reverseInput(line, ranges)
	}

	count := 0
	for _, r := range ranges {
		count += r.hi - r.lo + 1
	}

	fmt.Println(count)
}
