// Package day05
package day05

import (
	"fmt"
	"strconv"
	"strings"
)

func transform(button string, value int, limit bool) int {
	var newVal int

	switch {
	case button == "[bksp]":
		newVal = value / 10

	case button == "[oct]":
		val, err := strconv.Atoi(fmt.Sprintf("%o", value))
		if err != nil {
			panic(err)
		}
		newVal = val

	case strings.HasPrefix(button, "[*"):
		arg, err := strconv.Atoi(button[2 : len(button)-1])
		if err != nil {
			panic(err)
		}
		newVal = value * arg

	case strings.HasPrefix(button, "[/"):
		arg, err := strconv.Atoi(button[2 : len(button)-1])
		if err != nil {
			panic(err)
		}
		newVal = value / arg

	case strings.Contains(button, "->"):
		inner := button[1 : len(button)-1]
		parts := strings.Split(inner, "->")
		replaced := strings.ReplaceAll(strconv.Itoa(value), parts[0], parts[1])
		val, err := strconv.Atoi(replaced)
		if err != nil {
			panic(err)
		}
		newVal = val

	default:
		digitStr := button[1 : len(button)-1]
		if _, err := strconv.Atoi(digitStr); err != nil {
			panic("NONE: " + button)
		}

		if value == 0 {
			newVal, _ = strconv.Atoi(digitStr)
		} else {
			val, err := strconv.Atoi(strconv.Itoa(value) + digitStr)
			if err != nil {
				panic(err)
			}
			newVal = val
		}
	}

	if limit && newVal > 9999 {
		return value
	}

	return newVal
}

// Part 1: At most 3 presses.
func backtrackPart1(
	val int,
	buttons []string,
	depth int,
	set *map[int]struct{},
) {
	if depth == 3 {
		return
	}

	for _, button := range buttons {
		newVal := transform(button, val, false)

		if _, exists := (*set)[newVal]; exists {
			continue
		}

		(*set)[newVal] = struct{}{}
		backtrackPart1(newVal, buttons, depth+1, set)
	}
}

// Part 2: Unlimited presses.
func backtrackPart2(
	val int,
	buttons []string,
	set *map[int]struct{},
) {
	for _, button := range buttons {
		newVal := transform(button, val, true)

		if _, exists := (*set)[newVal]; exists {
			continue
		}

		(*set)[newVal] = struct{}{}
		backtrackPart2(newVal, buttons, set)
	}
}

func Part1(input string) (string, error) {
	set := map[int]struct{}{0: {}}
	buttons := strings.Fields(input)

	backtrackPart1(0, buttons, 0, &set)

	ans := 0
	for k := range set {
		ans += k
	}

	return strconv.Itoa(ans), nil
}

func Part2(input string) (string, error) {
	set := map[int]struct{}{0: {}}
	buttons := strings.Fields(input)

	backtrackPart2(0, buttons, &set)

	ans := 0
	for k := range set {
		ans += k
	}

	return strconv.Itoa(ans), nil
}
