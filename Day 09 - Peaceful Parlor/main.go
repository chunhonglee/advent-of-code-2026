package main

import (
	"bufio"
	"fmt"
	"log"
	"math/bits"
	"os"
)

// Directions: 0=up, 1=right, 2=down, 3=left
var (
	shapeRunes = []rune{'|', '-', 'F', '7', 'L', 'J'}
	shapeConn  = []uint8{
		1<<0 | 1<<2, // |
		1<<1 | 1<<3, // -
		1<<2 | 1<<1, // F
		1<<2 | 1<<3, // 7
		1<<0 | 1<<1, // L
		1<<0 | 1<<3, // J
	}
)

var (
	dr = [4]int{-1, 0, 1, 0}
	dc = [4]int{0, 1, 0, -1}
)

type solver struct {
	board      [][]rune
	rows, cols int
	total      int // number of non-obstruction tiles
}

func newSolver(board [][]rune) *solver {
	s := &solver{board: board, rows: len(board), cols: len(board[0])}
	for r := range s.rows {
		for c := range s.cols {
			if board[r][c] != '#' {
				s.total++
			}
		}
	}
	return s
}

func (s *solver) initCands() [][]uint8 {
	cands := make([][]uint8, s.rows)
	for r := range s.rows {
		cands[r] = make([]uint8, s.cols)
		for c := range s.cols {
			switch s.board[r][c] {
			case '#':
				cands[r][c] = 0
			case '.':
				cands[r][c] = 0b111111
			default:
				for i, sh := range shapeRunes {
					if sh == s.board[r][c] {
						cands[r][c] = 1 << i
					}
				}
			}
		}
	}
	return cands
}

func (s *solver) isOpen(r, c int) bool {
	return r >= 0 && r < s.rows && c >= 0 && c < s.cols && s.board[r][c] != '#'
}

// Can the tile at (r,c) take a shape that connects toward direction dir?
func (s *solver) canConnect(cands [][]uint8, r, c, dir int) bool {
	if !s.isOpen(r, c) {
		return false
	}
	for k := range shapeRunes {
		if cands[r][c]&(1<<k) != 0 && shapeConn[k]&(1<<dir) != 0 {
			return true
		}
	}
	return false
}

// Can the tile at (r,c) take a shape that does NOT connect toward direction dir?
func (s *solver) canAvoid(cands [][]uint8, r, c, dir int) bool {
	if !s.isOpen(r, c) {
		return true
	}
	for k := range shapeRunes {
		if cands[r][c]&(1<<k) != 0 && shapeConn[k]&(1<<dir) == 0 {
			return true
		}
	}
	return false
}

// propagate prunes candidates to a fixpoint. Returns false on a contradiction.
func (s *solver) propagate(cands [][]uint8) bool {
	for changed := true; changed; {
		changed = false
		for r := range s.rows {
			for c := range s.cols {
				if s.board[r][c] == '#' {
					continue
				}
				for k := range shapeRunes {
					if cands[r][c]&(1<<k) == 0 {
						continue
					}
					ok := true
					for d := range 4 {
						nr, nc := r+dr[d], c+dc[d]
						opp := (d + 2) % 4
						if shapeConn[k]&(1<<d) != 0 {
							ok = s.canConnect(cands, nr, nc, opp)
						} else {
							ok = s.canAvoid(cands, nr, nc, opp)
						}
						if !ok {
							break
						}
					}
					if !ok {
						cands[r][c] &^= 1 << k
						changed = true
					}
				}
				if cands[r][c] == 0 {
					return false
				}
			}
		}
	}
	return true
}

// noPrematureCycle joins all decided tiles along their connections. If a closed
// loop forms that doesn't contain every tile, this branch can never succeed.
func (s *solver) noPrematureCycle(cands [][]uint8) bool {
	n := s.rows * s.cols
	parent := make([]int, n)
	size := make([]int, n)
	for i := range parent {
		parent[i] = i
		size[i] = 1
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	decided := func(r, c int) bool {
		m := cands[r][c]
		return m != 0 && m&(m-1) == 0
	}

	var cyclic []int
	for r := range s.rows {
		for c := range s.cols {
			if !decided(r, c) {
				continue
			}
			conn := shapeConn[bits.TrailingZeros8(cands[r][c])]
			for _, d := range [2]int{1, 2} { // right and down cover every edge once
				if conn&(1<<d) == 0 {
					continue
				}
				nr, nc := r+dr[d], c+dc[d]
				if !s.isOpen(nr, nc) || !decided(nr, nc) {
					continue
				}
				a, b := find(r*s.cols+c), find(nr*s.cols+nc)
				if a == b {
					cyclic = append(cyclic, a)
					continue
				}
				parent[a] = b
				size[b] += size[a]
			}
		}
	}
	for _, x := range cyclic {
		if size[find(x)] != s.total {
			return false
		}
	}
	return true
}

func (s *solver) search(cands [][]uint8) [][]uint8 {
	if !s.propagate(cands) || !s.noPrematureCycle(cands) {
		return nil
	}

	br, bc := -1, -1
	for r := 0; r < s.rows && br < 0; r++ {
		for c := range s.cols {
			if bits.OnesCount8(cands[r][c]) > 1 {
				br, bc = r, c
				break
			}
		}
	}
	if br < 0 {
		return cands // fully decided, and no premature cycle means one single loop
	}

	for k := range shapeRunes {
		if cands[br][bc]&(1<<k) == 0 {
			continue
		}
		next := make([][]uint8, s.rows)
		for r := range next {
			next[r] = append([]uint8(nil), cands[r]...)
		}
		next[br][bc] = 1 << k
		if res := s.search(next); res != nil {
			return res
		}
	}
	return nil
}

func (s *solver) render(cands [][]uint8, fillAll bool) [][]rune {
	result := make([][]rune, s.rows)
	for r := range s.rows {
		result[r] = make([]rune, s.cols)
		copy(result[r], s.board[r])
		for c := range s.cols {
			if s.board[r][c] != '.' {
				continue
			}
			if m := cands[r][c]; m != 0 && m&(m-1) == 0 {
				result[r][c] = shapeRunes[bits.TrailingZeros8(m)]
			}
		}
	}
	return result
}

// Part 1: fill in only what is forced.
func deduceBoard(board [][]rune) [][]rune {
	s := newSolver(board)
	cands := s.initCands()
	s.propagate(cands)
	return s.render(cands, false)
}

// Part 2: fill in everything so all traces form one closed loop.
func repairBoard(board [][]rune) [][]rune {
	s := newSolver(board)
	res := s.search(s.initCands())
	if res == nil {
		log.Fatal("no valid single-loop repair exists")
	}
	return s.render(res, true)
}

func calculateTime(board [][]rune) int {
	total := 0
	rows := len(board)
	cols := len(board[0])

	for row := range rows {
		for col := range cols {
			current := board[row][col]
			positionFactor := (1 + row + 1000*col)
			switch current {
			case '|':
				total += 2 * positionFactor
			case '-':
				total += 3 * positionFactor
			case 'F':
				total += 5 * positionFactor
			case '7':
				total += 7 * positionFactor
			case 'L':
				total += 11 * positionFactor
			case 'J':
				total += 13 * positionFactor
			}
		}
	}

	return total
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
		board = append(board, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	deducedBoard := deduceBoard(board)
	fmt.Println("Part 1:", calculateTime(deducedBoard))
	fullBoard := repairBoard(deducedBoard)
	fmt.Println("Part 2:", calculateTime(fullBoard))
}
