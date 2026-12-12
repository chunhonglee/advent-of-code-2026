package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	mapping := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	sequence := []rune(string(file))
	slices.SortFunc(sequence, func(i, j rune) int {
		switch {
		case i == 'r' && j == 'r':
			return 0
		case i == 'r':
			return -1
		case j == 'r':
			return 1
		default:
			return cmp.Compare(mapping[j], mapping[i])
		}
	})
	n := len(sequence)
	total := 0

	curr := 'r'
	for k := 0; k < n-1; k++ {
		next := sequence[k]

		i := mapping[curr]
		j := mapping[next]

		switch {
		case i > j:
			total += (6 - i) + j
		case i < j:
			total += j - i
		default: // i == j
			total += 6
		}

		curr = next

	}

	fmt.Println(total)
}
