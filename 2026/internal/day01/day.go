// package day01
package day01

import (
	"AOC2026/internal/aocutil"
	"errors"
)

func Part1(input string) (int, error) {
	values, err := aocutil.IntLines(input)
	if err != nil {
		panic(err)
	}
	counter := make(map[int]int)

	for _, v := range values {
		counter[v]++
	}

	buckets := make([][]int, len(values)+1)

	for k, v := range counter {
		buckets[v] = append(buckets[v], k)
	}

	top := make([]int, 0, 3)

	for i := len(values); i > 0 && len(top) < 3; i-- {
		for _, v := range buckets[i] {
			top = append(top, v)

			if len(top) == 3 {
				break
			}
		}
	}

	if len(top) < 3 {
		return 0, errors.New("need atleast 3 unique values")
	}

	return top[0] * top[1] * top[2], nil
}

func Part2(input string) (int, error) {
	values, err := aocutil.IntLines(input)
	if err != nil {
		panic(err)
	}
	counter := make(map[int]int)

	for _, v := range values {
		counter[v]++
	}

	buckets := make([][]int, len(values)+1)

	for k, v := range counter {
		buckets[v] = append(buckets[v], k)
	}

	top := make([]int, 0, 3)

	for i := 1; i < len(values) && len(top) < 3; i++ {
		for _, v := range buckets[i] {
			top = append(top, v)

			if len(top) == 3 {
				break
			}
		}
	}

	if len(top) < 3 {
		return 0, errors.New("need atleast 3 unique values")
	}

	return top[0] * top[1] * top[2], nil
}
