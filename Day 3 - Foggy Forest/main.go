package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Point struct {
	r int
	c int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	board := [][]rune{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		board = append(board, []rune(line))
	}

	// for _, row := range board {
	// 	fmt.Println(string(row))
	// }

	result := 0
	rows := len(board)
	cols := len(board[0])

	// for row := range rows {
	// 	for col := range cols {
	// 		leftUpperCorner := board[row][col]
	// 		if leftUpperCorner == '#' {
	// 			// Check the rest of the row to see whether is another tree #
	// 			// This would be the right upper corner
	// 			for next := col + 1; next < cols; next++ {
	// 				rightUpperCorner := board[row][next]
	// 				if rightUpperCorner == '#' {
	// 					// Calculating the lower left and lower right corners
	// 					length := next - col
	// 					lowerBound := row + length
	// 					if lowerBound >= rows {
	// 						continue
	// 					}
	//
	// 					leftLowerCorner := board[lowerBound][col]
	// 					rightLowerCorner := board[lowerBound][next]
	//
	// 					// Check if the lower corners also have a tree
	// 					if leftLowerCorner == '#' && rightLowerCorner == '#' {
	// 						result++
	// 					}
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	trees := []Point{}
	for row := range rows {
		for col := range cols {
			curr := board[row][col]
			if curr == '#' {
				point := Point{r: row, c: col}
				trees = append(trees, point)
			}
		}
	}

	for i := range trees {
		for j := range trees {
			if i != j {
				p1 := trees[i]
				p2 := trees[j]
				deltaR := p2.r - p1.r
				deltaC := p2.c - p1.c
				p3 := Point{r: p2.r - deltaC, c: p2.c + deltaR}
				p4 := Point{r: p1.r - deltaC, c: p1.c + deltaR}

				if p3.r >= rows || p3.c >= cols || p4.r >= rows || p4.c >= cols {
					continue
				}

				if p3.r < 0 || p3.c < 0 || p4.r < 0 || p4.c < 0 {
					continue
				}

				if board[p3.r][p3.c] == '#' && board[p4.r][p4.c] == '#' {
					result++
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(result / 4)
}
