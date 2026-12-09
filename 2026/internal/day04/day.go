package day04

import (
	"strconv"
	"strings"

	"aoc2026/internal/aocutil"
)

func check(a string, b *string) bool {
	s := []byte(*b)

	for i := range a {
		if s[i] == '?' {
			s[i] = a[i]
		}

		if a[i] == '?' {
			continue
		}

		if s[i] != a[i] {
			return false
		}
	}

	*b = string(s)
	return true
}

func Part1(input string) (string, error) {
	barcodes := aocutil.Lines(input)
	total := 0

	for _, barcode := range barcodes {
		length := len(barcode)

		for k := len(barcode) - 1; k > 0; k-- {
			candidate := barcode[:k]

			flag := true

			for i := k; i < len(barcode); i += k {
				chunk := barcode[i:min(i+k, len(barcode))]

				if !check(chunk, &candidate) {
					flag = false
					break
				}
			}

			if !flag {
				continue
			}

			length = k
		}

		total += length
	}

	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	lines := aocutil.Lines(input)
	barcode := strings.Join(lines, "")
	return Part1(barcode)
}
