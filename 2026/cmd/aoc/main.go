package main

import (
	"flag"
	"fmt"
	"os"

	"aoc2026/internal/day06"
)

func main() {
	day := flag.Int("day", 1, "Puzzle day")
	sample := flag.Bool("sample", false, "Use sample input")
	input := flag.String("input", "", "Custom input file")
	flag.Parse()

	path := *input

	if path == "" {
		path = fmt.Sprintf("inputs/day%02d.in", *day)

		if *sample {
			path = fmt.Sprintf("inputs/day%02d_sample.in", *day)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
		os.Exit(1)
	}

	switch *day {
	case 6:
		p1, err := day06.Part1(string(data))
		if err != nil {
			panic(err)
		}

		p2, err := day06.Part2(string(data))
		if err != nil {
			panic(err)
		}

		fmt.Println("Part 1:", p1)
		fmt.Println("Part 2:", p2)

	default:
		fmt.Printf("Day %d not implemented\n", *day)
	}
}
