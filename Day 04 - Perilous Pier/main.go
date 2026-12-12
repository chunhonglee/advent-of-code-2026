package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func checkCandidateLength(P int, input []rune) bool {
	n := len(input)
	seen := map[int]rune{}

	for i := range n {
		c := input[i]
		index := i % P

		if c == '?' {
			continue
		}

		value, ok := seen[index]
		if ok {
			if value != c {
				return false
			}
		}
		seen[index] = c
	}

	return true
}

// func main() {
// 	file, err := os.Open("input.txt")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	scanner := bufio.NewScanner(file)
// 	total := 0
// 	for scanner.Scan() {
// 		input := []rune(scanner.Text())
// 		n := len(input)
// 		for P := 1; P <= n; P++ {
// 			ok := checkCandidateLength(P, input)
//
// 			if ok {
// 				total += P
// 				break
// 			}
// 		}
// 	}
//
// 	if err := scanner.Err(); err != nil {
// 		log.Fatal(err)
// 	}
//
// 	fmt.Println(total)
// }

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	total := 0
	scanner := bufio.NewScanner(file)
	var sb strings.Builder
	for scanner.Scan() {
		input := strings.TrimSuffix(scanner.Text(), "\n")
		sb.WriteString(input)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	input := sb.String()
	n := len(input)
	for P := 1; P <= n; P++ {
		ok := checkCandidateLength(P, []rune(input))

		if ok {
			total += P
			break
		}
	}

	fmt.Println(total)
}
