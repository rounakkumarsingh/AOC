// Package day03
package day03

import "aoc2026/internal/aocutil"

func Part1(input string) (int, error) {
	lines := aocutil.Lines(input)

	grid := make([][]byte, len(lines))
	for i, s := range lines {
		grid[i] = []byte(s)
	}
	n := len(grid)
	sqCount := 0
	for squareLength := 1; squareLength <= n; squareLength += 1 {
		for i := range n {
			for j := range n {
				if grid[i][j] == '#' && i+squareLength < n && j+squareLength < n && grid[i][j+squareLength] == '#' && grid[i+squareLength][j] == '#' && grid[i+squareLength][j+squareLength] == '#' {
					sqCount += 1
				}
			}
		}
	}
	return sqCount, nil
}

func Part2(input string) (int, error) {
	lines := aocutil.Lines(input)

	grid := make([][]byte, len(lines))
	for i, s := range lines {
		grid[i] = []byte(s)
	}
	n := len(grid)
	sqCount := 0
	for squareLength := 1; squareLength <= n; squareLength += 1 {
		for i := range n {
			for j := range n {
				if grid[i][j] == '#' && i+squareLength < n && j+squareLength < n && grid[i][j+squareLength] == '#' && grid[i+squareLength][j] == '#' && grid[i+squareLength][j+squareLength] == '#' {
					sqCount += 1
				}
			}
		}
	}
	// type Point struct {
	// 	X int
	// 	Y int
	// }
	// AB
	// CD
	for i := range n {
		for j := range n {
			if grid[i][j] != '#' {
				continue
			}
			// ptA := Point{i, j}
			for i_ := i + 1; i_ < n; i_ += 1 {
				for j_ := j + 1; j_ < n; j_ += 1 {
					if grid[i_][j_] != '#' {
						continue
					}
					dr := i_ - i
					dc := j_ - j

					c_i := i + dc
					c_j := j - dr

					if c_j < 0 || c_i >= n || c_j >= n || grid[c_i][c_j] != '#' {
						continue
					}

					d_i := i_ + dc
					d_j := j_ - dr
					if d_j < 0 || d_i >= n || d_j >= n || grid[d_i][d_j] != '#' {
						continue
					}
					sqCount += 1
				}
			}
		}
	}

	return sqCount, nil
}
