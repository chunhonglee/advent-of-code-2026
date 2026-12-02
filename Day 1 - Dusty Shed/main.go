package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type entry struct {
	key   int
	value int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	seen := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		input := scanner.Text()
		num, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}

		seen[num] = seen[num] + 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	entries := make([]entry, 0, len(seen))
	for k, v := range seen {
		entries = append(entries, entry{key: k, value: v})
	}

	slices.SortFunc(entries, func(i entry, j entry) int {
		return cmp.Compare(j.value, i.value)
	})

	mostCommonID := entries[:3]
	mostCommonIDTotal := 1
	for _, e := range mostCommonID {
		mostCommonIDTotal *= e.key
	}

	fmt.Println(mostCommonIDTotal)

	leastCommonID := entries[len(entries)-3:]
	leastCommonIDTotal := 1
	for _, e := range leastCommonID {
		leastCommonIDTotal *= e.key
	}

	fmt.Println(leastCommonIDTotal)
}
