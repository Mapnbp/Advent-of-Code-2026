package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Solver defines the interface that every daily solution implements.
// Solve receives the raw puzzle input bytes and returns the answers for Part 1 and Part 2.
type Solver interface {
	Part1(input []byte) (string, error)
	Part2(input []byte) (string, error)
}

var registry = make(map[int]Solver)

// Register registers a Solver for a given day (1-25).
func Register(day int, solver Solver) {
	if _, exists := registry[day]; exists {
		panic(fmt.Sprintf("aoc: day %d already registered", day))
	}
	registry[day] = solver
}

// Get returns the Solver for the given day, or an error if not registered.
func Get(day int) (Solver, error) {
	s, ok := registry[day]
	if !ok {
		return nil, fmt.Errorf("day %d is not registered", day)
	}
	return s, nil
}

// RegisteredDays returns all registered day numbers in ascending order.
func RegisteredDays() []int {
	days := make([]int, 0, len(registry))
	for d := range registry {
		days = append(days, d)
	}
	sort.Ints(days)
	return days
}

// ReadInput reads the puzzle input file for a given day (defaulting to days/dayXX/input.txt).
func ReadInput(day int, customPath string) ([]byte, error) {
	path := customPath
	if path == "" {
		path = filepath.Join("days", fmt.Sprintf("day%02d", day), "input.txt")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading input for day %02d (%s): %w", day, path, err)
	}
	return data, nil
}
