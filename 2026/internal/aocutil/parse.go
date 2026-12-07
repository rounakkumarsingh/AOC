// Package aocutil
package aocutil

import (
	"bufio"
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
