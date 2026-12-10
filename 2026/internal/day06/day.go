// Package day06
package day06

import (
	"fmt"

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

