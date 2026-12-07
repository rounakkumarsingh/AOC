// Package day02
package day02

import (
	"fmt"
	"strings"
)

var position = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var color []byte = []byte{'r', 'o', 'y', 'g', 'b', 'v'}

func Part1(input string) (int, error) {
	currPos := 0

	for i := 0; i < len(input)-1; i++ {
		target, ok := position[input[i]]
		if !ok {
			return 0, fmt.Errorf("invalid instruction: %q", input[i])
		}

		dist := (target - currPos%6 + 6) % 6
		if dist == 0 {
			dist = 6
		}

		currPos += dist
	}

	return currPos, nil
}

func Part2(input string) (int, error) {
	input = strings.Trim(input, "\r\n")
	fmt.Println(input)
	freq := map[byte]int{}
	for i := range input {
		freq[input[i]]++
	}
	currPos := 0
	for range input {
		target := currPos % 6
		for range 6 {
			if freq[color[target]] > 0 {
				freq[color[target]] -= 1
				break
			} else {
				target--
				if target < 0 {
					target += 6
				}
			}
		}
		dist := (target - currPos%6 + 6) % 6
		if dist == 0 {
			dist = 6
		}
		currPos += dist
	}
	return currPos, nil
}
