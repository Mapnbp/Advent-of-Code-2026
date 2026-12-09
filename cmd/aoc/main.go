package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"

	_ "github.com/Mapnbp/Advent-of-Code-2026/days/day01"
	_ "github.com/Mapnbp/Advent-of-Code-2026/days/day02"
	_ "github.com/Mapnbp/Advent-of-Code-2026/days/day03"
	_ "github.com/Mapnbp/Advent-of-Code-2026/days/day04"
)

func main() {
	day := flag.Int("day", 0, "day number to run (1-25)")
	all := flag.Bool("all", false, "run all registered days")
	inputPath := flag.String("input", "", "custom input file path (only with -day)")
	flag.Parse()

	if *all {
		days := aoc.RegisteredDays()
		if len(days) == 0 {
			fmt.Println("No days registered yet.")
			return
		}
		for _, d := range days {
			if err := runDay(d, ""); err != nil {
				fmt.Fprintf(os.Stderr, "day %02d error: %v\n", d, err)
				os.Exit(1)
			}
		}
		return
	}

	if *day < 1 || *day > 25 {
		fmt.Fprintln(os.Stderr, "usage: aoc -day <1-25> [-input path] | aoc -all")
		os.Exit(2)
	}

	if err := runDay(*day, *inputPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runDay(day int, customInput string) error {
	solver, err := aoc.Get(day)
	if err != nil {
		return err
	}
	input, err := aoc.ReadInput(day, customInput)
	if err != nil {
		return err
	}

	t1 := time.Now()
	p1, err := solver.Part1(input)
	d1 := time.Since(t1)
	if err != nil {
		return fmt.Errorf("part 1: %w", err)
	}
	fmt.Printf("Day %02d\n  Part 1: %-20s (%s)\n", day, p1, d1)

	t2 := time.Now()
	p2, err := solver.Part2(input)
	d2 := time.Since(t2)
	if err != nil {
		fmt.Printf("  Part 2: pending (%v)\n", err)
		return nil
	}
	fmt.Printf("  Part 2: %-20s (%s)\n", p2, d2)
	return nil
}
