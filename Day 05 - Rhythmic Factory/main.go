package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func parseOperation(input string, operation string) string {
	command := operation[1 : len(operation)-1]
	switch {
	case strings.HasPrefix(command, "*"):
		num1, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}
		num2, err := strconv.Atoi(command[1:])
		if err != nil {
			log.Fatal(err)
		}

		result := num1 * num2

		return strconv.Itoa(result)
	case strings.HasPrefix(command, "/"):
		num1, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}
		num2, err := strconv.Atoi(command[1:])
		if err != nil {
			log.Fatal(err)
		}

		result := num1 / num2

		return strconv.Itoa(result)
	case strings.Contains(command, "->"):
		parts := strings.Split(command, "->")
		A := parts[0]
		B := parts[1]
		return strings.ReplaceAll(input, A, B)
	case command == "oct":
		num, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}
		return fmt.Sprintf("%o", num)
	case command == "bksp":
		n := len(input)
		if n == 1 {
			return "0"
		}
		return input[:n-1]
	}

	if input == "0" {
		return command
	}

	return input + command
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	operations := strings.Fields(string(file))
	seen := make(map[string]struct{})

	// for _, op1 := range operations {
	// 	for _, op2 := range operations {
	// 		for _, op3 := range operations {
	// 			current := "0"
	// 			current = parseOperation(current, op1)
	// 			seen[current] = struct{}{}
	// 			current = parseOperation(current, op2)
	// 			seen[current] = struct{}{}
	// 			current = parseOperation(current, op3)
	// 			seen[current] = struct{}{}
	// 		}
	// 	}
	// }

	queue := []string{"0"}
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		seen[curr] = struct{}{}

		for _, op := range operations {
			next := parseOperation(curr, op)
			if len(next) > 4 {
				continue
			}

			_, ok := seen[next]
			if ok {
				continue
			}

			queue = append(queue, next)
		}
	}

	total := 0
	for op := range seen {
		num, err := strconv.Atoi(op)
		if err != nil {
			log.Fatal(num)
		}
		total += num
	}
	fmt.Println(total)
}
