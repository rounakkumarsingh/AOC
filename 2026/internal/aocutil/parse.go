// Package aocutil
package aocutil

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Lines Split input into lines.
func Lines(input string) []string {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	return lines
}

// IntLines Parse each line into an integer.
func IntLines(input string) ([]int, error) {
	lines := Lines(input)
	nums := make([]int, 0, len(lines))

	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		nums = append(nums, n)
	}

	return nums, nil
}

// ParseLines Generic line parser.
func ParseLines[T any](
	input string,
	parser func(string) (T, error),
) ([]T, error) {
	scanner := bufio.NewScanner(strings.NewReader(input))
	result := make([]T, 0)

	for scanner.Scan() {
		value, err := parser(strings.TrimSpace(scanner.Text()))
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

type Set map[int]struct{}

func (s Set) Add(v int) {
	s[v] = struct{}{}
}

func (s Set) Contains(v int) bool {
	_, ok := s[v]
	return ok
}

func GraphAdjList(input string) (map[int]Set, error) {
	input = strings.Trim(input, "\n")
	lines := Lines(input)
	graph := make(map[int]Set)
	for _, line := range lines {
		v := strings.Split(line, "-")
		if len(v) != 2 {
			fmt.Printf("%s -> %v\n", line, v)
			return nil, errors.New(" `-` split had != 2 elements")
		}
		vt, err := strconv.Atoi(v[0])
		if err != nil {
			return nil, err
		}
		edges := strings.SplitSeq(v[1], ",")
		for edge := range edges {
			edgeInt, err := strconv.Atoi(edge)
			if err != nil {
				return nil, err
			}

			if graph[edgeInt] == nil {
				graph[edgeInt] = make(Set)
			}

			graph[edgeInt].Add(vt)
			if graph[vt] == nil {
				graph[vt] = make(Set)
			}
			graph[vt].Add(edgeInt)
		}
	}
	return graph, nil
}
