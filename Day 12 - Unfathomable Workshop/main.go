package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strings"
)

const inf = 1 << 60

// up, down, left, right
var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type room struct{ recursive, mundane [][]rune }

type edge struct{ to, w int }

type (
	item  struct{ d, v int }
	queue []item
)

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].d < q[j].d }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	rooms := [][]rune{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		input := []rune(scanner.Text())
		rooms = append(rooms, input)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	result := calculateSteps(rooms)
	fmt.Println(result)
}

// parse reads every room: first the recursive diagram, then the mundane one.
func parse(lines [][]rune) map[rune]*room {
	rooms := map[rune]*room{}
	var name rune
	var block [][]rune
	flush := func() {
		if block != nil {
			n := len(block[0])
			rooms[name] = &room{block[:n], block[n:]}
		}
		block = nil
	}
	for _, line := range lines {
		l := strings.TrimSpace(string(line))
		switch {
		case strings.HasPrefix(l, "Room \""):
			flush()
			name = []rune(l)[6]
		case l != "":
			block = append(block, []rune(l))
		}
	}
	flush()
	return rooms
}

// distances finds the shortest paths between the four doors of a graph.
func distances(graph [][]edge, doors [4]int) [4][4]int {
	var result [4][4]int
	for i, src := range doors {
		dist := make([]int, len(graph))
		for j := range dist {
			dist[j] = inf
		}
		dist[src] = 0
		q := &queue{{0, src}}
		for q.Len() > 0 {
			it := heap.Pop(q).(item)
			if it.d > dist[it.v] {
				continue
			}
			for _, e := range graph[it.v] {
				if nd := it.d + e.w; nd < dist[e.to] {
					dist[e.to] = nd
					heap.Push(q, item{nd, e.to})
				}
			}
		}
		for j, dst := range doors {
			result[i][j] = dist[dst]
		}
	}
	return result
}

func calculateSteps(lines [][]rune) int {
	rooms := parse(lines)

	// Every room has the same size, regardless of mode.
	N := len(rooms['T'].recursive)
	doorway := func(d int) (int, int) {
		return N / 2 * (1 + dirs[d][0]), N / 2 * (1 + dirs[d][1])
	}

	// Find the distances between the doorways of the mundane rooms.
	dists := map[rune][4][4]int{}
	for name, r := range rooms {
		graph := make([][]edge, N*N)
		for y := range N {
			for x := range N {
				if r.mundane[y][x] == '#' {
					continue
				}
				for _, d := range dirs {
					ny, nx := y+d[0], x+d[1]
					if ny >= 0 && nx >= 0 && ny < N && nx < N && r.mundane[ny][nx] != '#' {
						graph[y*N+x] = append(graph[y*N+x], edge{ny*N + nx, 1})
					}
				}
			}
		}
		var doors [4]int
		for d := range dirs {
			y, x := doorway(d)
			doors[d] = y*N + x
		}
		dists[name] = distances(graph, doors)
	}

	// The input is designed such that the recursive rooms, like the mundane rooms, have only one
	// functional entrance in the middle of each side. This ensures that the naive recursion works.
	for range 1 + 8 {
		dists0 := map[rune][4][4]int{}
		for name, r := range rooms {
			node := func(y, x, d int) int { return (y*N+x)*4 + d }
			graph := make([][]edge, N*N*4)
			add := func(a, b, w int) {
				graph[a] = append(graph[a], edge{b, w})
				graph[b] = append(graph[b], edge{a, w})
			}
			for y := range N {
				for x := range N {
					ch := r.recursive[y][x]
					for d1 := range 4 {
						for d2 := d1 + 1; d2 < 4; d2++ {
							if w := dists[ch][d1][d2]; w < inf {
								add(node(y, x, d1), node(y, x, d2), w)
							}
						}
					}
					// neighbouring rooms: door facing down meets the door facing up, and so on
					if y+1 < N {
						add(node(y, x, 1), node(y+1, x, 0), 1)
					}
					if x+1 < N {
						add(node(y, x, 3), node(y, x+1, 2), 1)
					}
				}
			}
			var doors [4]int
			for d := range dirs {
				y, x := doorway(d)
				doors[d] = node(y, x, d)
			}
			dists0[name] = distances(graph, doors)
		}
		dists = dists0
	}

	return dists['T'][2][3] // from the left door to the right door
}
