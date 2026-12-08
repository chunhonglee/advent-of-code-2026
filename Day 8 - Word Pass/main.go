package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

// func reverseString(s string) string {
// 	runes := []rune(s)
// 	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
// 		runes[i], runes[j] = runes[j], runes[i]
// 	}
//
// 	return string(runes)
// }

func stepLength(seedLen int64, k int64) int64 {
	return seedLen + k*(k+1)/2
}

func findStep(seedLen int64, pos int64) int64 {
	target := pos - seedLen
	if target <= 0 {
		return 1
	}

	k := max(int64(math.Sqrt(float64(2*target))), 1)

	for stepLength(seedLen, k) < pos {
		k++
	}
	for k > 1 && stepLength(seedLen, k-1) >= pos {
		k--
	}

	return k
}

func charAt(seed string, pos int64) byte {
	seedLen := int64(len(seed))
	for pos > seedLen {
		k := findStep(seedLen, pos)
		prevLen := stepLength(seedLen, k-1)
		offset := pos - prevLen
		pos = 2*k - offset
	}

	return seed[pos-1]
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(nil)
	}
	input := strings.Split(string(file), "\n")

	seed := strings.Split(input[0], ": ")[1]
	start, err := strconv.ParseInt(strings.Split(input[1], ": ")[1], 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	length, err := strconv.ParseInt(strings.Split(input[2], ": ")[1], 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	// fmt.Println(seed)
	// fmt.Println(start)
	// fmt.Println(length)
	//
	// N := 1
	// total := seed
	// for {
	// 	n := len(total)
	// 	if n >= start+length {
	// 		break
	// 	}
	//
	// 	substring := total[N-1 : (N-1)+N]
	// 	reverse := reverseString(substring)
	//
	// 	total += reverse
	// 	N += 1
	// }
	// fmt.Println(total)
	//
	// result := total[start-1 : start+length-1]
	// fmt.Println(result)

	start += 100000000000000
	var sb strings.Builder
	for pos := start; pos < start+length; pos++ {
		sb.WriteByte(charAt(seed, pos))
	}

	result := sb.String()
	fmt.Println(result)
}
