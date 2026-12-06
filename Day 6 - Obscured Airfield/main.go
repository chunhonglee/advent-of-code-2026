package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	v int
	d int
}

type Coord struct {
	x int
	y int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// Create the adjacency list
	graph := make(map[int][]int, 16)
	degrees := make(map[int]int, 16)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		input := scanner.Text()
		parts := strings.Split(input, "-")

		from, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Fatal(err)
		}
		tos := strings.SplitSeq(parts[1], ",")

		for n := range tos {
			to, err := strconv.Atoi(n)
			if err != nil {
				log.Fatal(err)
			}
			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)

			degrees[from]++
			degrees[to]++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// fmt.Println("Graph: ", graph)
	// fmt.Println("Degrees: ", degrees)

	// Determine the four corners
	corners := []int{}
	for k, v := range degrees {
		if v != 2 {
			continue
		}

		corners = append(corners, k)
	}

	// fmt.Println("Corners: ", corners)

	// Apply BFS from all corners to get the distances
	seens := make([]map[int]int, 4)
	for i := range seens {
		seens[i] = make(map[int]int)
	}

	for i, corner := range corners {
		queue := []Node{{corner, 0}}
		seen := seens[i]
		seen[corner] = 0
		// fmt.Println("Start corner: ", corner)

		for len(queue) != 0 {
			current := queue[0]
			queue = queue[1:]

			neighbours := graph[current.v]
			for _, neighbour := range neighbours {
				_, ok := seen[neighbour]
				if ok {
					continue
				}

				d := current.d + 1
				seen[neighbour] = d
				queue = append(queue, Node{neighbour, d})
			}
		}

		// fmt.Println("Finished", seen)
	}

	// Calculate the distance to the middle node
	middle := 0
	for _, v := range seens[0] {
		if v <= middle {
			continue
		}

		middle = v
	}
	middle /= 2

	// fmt.Println("Middle: ", middle)

	// Determine consensus for the middle node
	// The most occuring node is the middle one
	count := map[int]int{}
	for _, seen := range seens {
		for k, v := range seen {
			if v != middle {
				continue
			}
			count[k]++
		}
	}

	// fmt.Println("Count: ", count)
	result := 0
	num := 0
	for n, v := range count {
		if v <= num {
			continue
		}

		result = n
		num = v
	}

	fmt.Println("Result: ", result)

	d1 := seens[0]
	var d2, d3 map[int]int
	for i := 1; i < len(corners); i++ {
		if d1[corners[i]] == middle {
			if d2 == nil {
				d2 = seens[i]
			} else if d3 == nil {
				d3 = seens[i]
			}
		}
	}

	local := make(map[int]Coord, len(d1))
	for node, dist1 := range d1 {
		u := (dist1 - d2[node] + middle) / 2
		v := (dist1 - d3[node] + middle) / 2
		local[node] = Coord{x: u, y: v}
	}

	// Solve x = a*u + b*v + x0 and y = c*u + d*v + y0 using lights 1, 2, and 3
	p1, p2, p3 := local[1], local[2], local[3]
	t1 := Coord{47, 30}
	t2 := Coord{29, 59}
	t3 := Coord{56, 35}

	du21, dv21 := p2.x-p1.x, p2.y-p1.y
	du31, dv31 := p3.x-p1.x, p3.y-p1.y
	dx21, dy21 := t2.x-t1.x, t2.y-t1.y
	dx31, dy31 := t3.x-t1.x, t3.y-t1.y

	det := du21*dv31 - dv21*du31

	a := (dx21*dv31 - dv21*dx31) / det
	b := (du21*dx31 - dx21*du31) / det
	c := (dy21*dv31 - dv21*dy31) / det
	d := (du21*dy31 - dy21*du31) / det

	x0 := t1.x - (a*p1.x + b*p1.y)
	y0 := t1.y - (c*p1.x + d*p1.y)

	target := local[2026]
	ansX := a*target.x + b*target.y + x0
	ansY := c*target.x + d*target.y + y0

	fmt.Printf("Result: %d,%d\n", ansX, ansY)
}
