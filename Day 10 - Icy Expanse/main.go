package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"slices"
)

const maxRobots = 1000

// state holds the robot positions as cell indices, sorted ascending (robots are
// interchangeable). Unused slots stay zero.
type state [maxRobots]int32

// Directions in the order up, down, left, right.
var deltas = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type region struct {
	next    [][4]int32 // neighbour of each open cell per direction, -1 if blocked
	shelter []bool
	dist    []int // steps from each cell to the nearest shelter, -1 if none
	start   state
	robots  int
}

func parseRegion(grid [][]rune) *region {
	id := map[[2]int]int32{}
	var cells [][2]int
	for r, row := range grid {
		for c, ch := range row {
			if ch != '#' {
				id[[2]int{r, c}] = int32(len(cells))
				cells = append(cells, [2]int{r, c})
			}
		}
	}

	g := &region{
		next:    make([][4]int32, len(cells)),
		shelter: make([]bool, len(cells)),
		dist:    make([]int, len(cells)),
	}
	var queue []int32
	for i, p := range cells {
		for d, delta := range deltas {
			j, ok := id[[2]int{p[0] + delta[0], p[1] + delta[1]}]
			if !ok {
				j = -1
			}
			g.next[i][d] = j
		}
		g.dist[i] = -1
		switch grid[p[0]][p[1]] {
		case 'S':
			g.shelter[i] = true
			g.dist[i] = 0
			queue = append(queue, int32(i))
		case '@':
			if g.robots == maxRobots {
				log.Fatalf("more than %d robots in a region: raise maxRobots", maxRobots)
			}
			g.start[g.robots] = int32(i)
			g.robots++
		}
	}

	for head := 0; head < len(queue); head++ {
		p := queue[head]
		for _, n := range g.next[p] {
			if n >= 0 && g.dist[n] < 0 {
				g.dist[n] = g.dist[p] + 1
				queue = append(queue, n)
			}
		}
	}
	return g
}

// move applies one broadcast instruction. A robot stays put if it faces a
// crystal, or a robot that is itself unable to move.
func (g *region) move(s state, d int) state {
	var out state
	n := g.robots
	// Handle the front-most robots first. Cells are numbered row by row, so
	// that is ascending order for up/left and descending for down/right.
	for k := 0; k < n; k++ {
		i := k
		if d == 1 || d == 3 {
			i = n - 1 - k
		}
		to := g.next[s[i]][d]
		// Only robots already handled can be ahead of this one.
		if to >= 0 {
			for m := 0; m < k; m++ {
				j := m
				if d == 1 || d == 3 {
					j = n - 1 - m
				}
				if out[j] == to {
					to = -1
					break
				}
			}
		}
		if to < 0 {
			to = s[i]
		}
		out[i] = to
	}
	slices.Sort(out[:n])
	return out
}

// estimate is a lower bound on the instructions still needed: the robot
// furthest from a shelter moves at most one step per instruction.
func (g *region) estimate(s state) int {
	h := 0
	for _, p := range s[:g.robots] {
		if g.dist[p] < 0 {
			log.Fatal("a robot cannot reach any shelter")
		}
		h = max(h, g.dist[p])
	}
	return h
}

func (g *region) solved(s state) bool {
	for _, p := range s[:g.robots] {
		if !g.shelter[p] {
			return false
		}
	}
	return true
}

// solve runs A* with a bucket queue indexed by steps taken + estimate.
func (g *region) solve() int {
	type node struct {
		s     state
		steps int
	}
	best := map[state]int{g.start: 0}
	buckets := [][]node{}
	push := func(s state, steps int) {
		f := steps + g.estimate(s)
		for len(buckets) <= f {
			buckets = append(buckets, nil)
		}
		buckets[f] = append(buckets[f], node{s, steps})
	}
	push(g.start, 0)

	for f := 0; f < len(buckets); f++ {
		for len(buckets[f]) > 0 {
			last := len(buckets[f]) - 1
			cur := buckets[f][last]
			buckets[f] = buckets[f][:last]
			if cur.steps > best[cur.s] {
				continue // outdated entry
			}
			if g.solved(cur.s) {
				return cur.steps
			}
			for d := range deltas {
				s := g.move(cur.s, d)
				if old, seen := best[s]; !seen || cur.steps+1 < old {
					best[s] = cur.steps + 1
					push(s, cur.steps+1)
				}
			}
		}
	}
	log.Fatal("region has no solution")
	return 0
}

func calculateInstructions(board [][]rune) *big.Int {
	product := big.NewInt(1)
	start, count := 0, 0
	for i := 0; i <= len(board); i++ {
		if i == len(board) || len(board[i]) == 0 {
			if i > start {
				g := parseRegion(board[start:i])
				slices.Sort(g.start[:g.robots])
				steps := g.solve()
				count++
				fmt.Fprintf(os.Stderr, "region %d: %d\n", count, steps)
				product.Mul(product, big.NewInt(int64(steps)))
			}
			start = i + 1
		}
	}
	return product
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
		input := []rune(scanner.Text())
		board = append(board, input)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	result := calculateInstructions(board)
	fmt.Println(result)
}
