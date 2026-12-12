// Package day06
package day06

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"aoc2026/internal/aocutil"
)

func Part1(input string) (string, error) {
	graph, err := aocutil.GraphAdjList(input)
	if err != nil {
		return "", err
	}

	for len(graph) > 1 {
		var boundary []int
		for k, neighbors := range graph {
			if len(neighbors) == 2 || len(neighbors) == 3 {
				boundary = append(boundary, k)
			}
		}

		for _, k := range boundary {
			for neighbor := range graph[k] {
				delete(graph[neighbor], k)
			}
			delete(graph, k)
		}
	}

	for center := range graph {
		return fmt.Sprintf("%d", center), nil
	}
	return "", fmt.Errorf("no center node found")
}

func setGrid(id int, coord [2]int, grid *map[int][2]int, revMap *map[[2]int]int) {
	(*grid)[id] = coord
	(*revMap)[coord] = id
}

func findUnplacedCommonNeighbor(a, b int, graph map[int]aocutil.Set, grid map[int][2]int) (int, error) {
	for neighbor := range graph[a] {
		if _, inGrid := grid[neighbor]; inGrid {
			continue
		}
		if inB := graph[b].Contains(neighbor); inB {
			return neighbor, nil
		}
	}
	return 0, fmt.Errorf("no unplaced common neighbor found between %d and %d", a, b)
}

func getSymmetries(p [2]int) [8][2]int {
	x, y := p[0], p[1]
	return [8][2]int{
		{x, y},   // 0°
		{-y, x},  // 90°
		{-x, -y}, // 180°
		{y, -x},  // 270°
		{-x, y},  // Horizontal flip
		{-y, -x}, // Horizontal flip + 90°
		{x, -y},  // Vertical flip
		{y, x},   // Transpose
	}
}

func Part2(input string) (string, error) {
	graph, err := aocutil.GraphAdjList(input)
	if err != nil {
		return "", err
	}
	grid := map[int][2]int{}
	revMap := map[[2]int]int{}
	for k, v := range graph {
		if len(v) == 2 {
			setGrid(k, [2]int{0, 0}, &grid, &revMap)
			break
		}
	}
	v := slices.Collect(maps.Keys(graph[revMap[[2]int{0, 0}]]))

	// v[0] will be x-axis
	x := v[0]
	last := [2]int{0, 0}
	for {
		last = [2]int{last[0] + 1, last[1]}
		setGrid(x, last, &grid, &revMap)
		if len(graph[x]) == 2 {
			break
		}
		for v_ := range graph[x] {
			if _, ok := grid[v_]; ok || len(graph[v_]) > 3 {
				continue
			}
			x = v_
			break
		}
	}

	// v[1] will be y-axis
	y := v[1]
	last = [2]int{0, 0}
	for {
		last = [2]int{last[0], last[1] + 1}
		setGrid(y, last, &grid, &revMap)
		if len(graph[y]) == 2 {
			break
		}
		for v_ := range graph[y] {
			if _, ok := grid[v_]; ok || len(graph[v_]) > 3 {
				continue
			}
			y = v_
			break
		}
	}
	N := int(math.Sqrt(float64(len(graph))))
	for layer := 1; layer < N; layer += 1 {
		cornerPoint := [2]int{layer, layer}
		cornerID, err := findUnplacedCommonNeighbor(revMap[[2]int{layer - 1, layer}], revMap[[2]int{layer, layer - 1}], graph, grid)
		if err != nil {
			return "", err
		}
		setGrid(cornerID, cornerPoint, &grid, &revMap)

		// do the x-axis
		last := cornerPoint
		for range N - layer - 1 {
			upRight, ok := revMap[[2]int{last[0] + 1, last[1] - 1}]
			lastID := revMap[last]
			var k int
			if !ok {
				// The last point in the row -> only neighbour of lastID with deg = 3
				for k_ := range graph[lastID] {
					if len(graph[k_]) == 3 {
						k = k_
						break
					}
				}
				break
			} else {
				k, err = findUnplacedCommonNeighbor(lastID, upRight, graph, grid)
				if err != nil {
					return "", err
				}
			}
			setGrid(k, [2]int{last[0] + 1, last[1]}, &grid, &revMap)
			last = [2]int{last[0] + 1, last[1]}
		}
		last = cornerPoint
		for range N - layer - 1 {
			downLeft, ok := revMap[[2]int{last[0] - 1, last[1] + 1}]
			lastID := revMap[last]
			var k int
			if !ok {
				// The last point in the col -> only neighbour of lastID with deg = 3
				for k_ := range graph[lastID] {
					if len(graph[k_]) == 3 {
						k = k_
						break
					}
				}
				break
			} else {
				k, err = findUnplacedCommonNeighbor(lastID, downLeft, graph, grid)
				if err != nil {
					return "", err
				}
			}
			setGrid(k, [2]int{last[0], last[1] + 1}, &grid, &revMap)
			last = [2]int{last[0], last[1] + 1}
		}
	}

	// Replace these three with the exact (x, y) given in your Part 2 prompt
	target1 := [2]int{47, 30} // given coordinates for light 1
	target2 := [2]int{29, 59} // given coordinates for light 2
	target3 := [2]int{56, 35} // given coordinates for light 3

	syms1 := getSymmetries(grid[1])
	syms2 := getSymmetries(grid[2])
	syms3 := getSymmetries(grid[3])
	syms2026 := getSymmetries(grid[2026])

	for i := range 8 {
		// 1. Calculate shift (dx, dy) needed to move light 1 to target1
		dx := target1[0] - syms1[i][0]
		dy := target1[1] - syms1[i][1]

		// 2. Check if the same orientation + shift puts light 2 and light 3 on target
		shifted2 := [2]int{syms2[i][0] + dx, syms2[i][1] + dy}
		shifted3 := [2]int{syms3[i][0] + dx, syms3[i][1] + dy}

		if shifted2 == target2 && shifted3 == target3 {
			// 3. Winning orientation found! Apply to light 2026
			ansX := syms2026[i][0] + dx
			ansY := syms2026[i][1] + dy
			return fmt.Sprintf("%d,%d", ansX, ansY), nil
		}
	}

	return "", fmt.Errorf("no valid grid orientation matched anchors 1, 2, and 3")
}
