package day03

import (
	"bytes"
	"testing"
)

func TestDay03(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "part 1 one square 5x5 corners",
			input: "#...#\n.....\n.....\n.....\n#...#\n",
			want:  "1",
		},
		{
			name:  "part 1 one square 2x2 bottom",
			input: ".....\n.....\n.##..\n.##.#\n",
			want:  "1",
		},
		{
			name:  "part 1 two squares checkerboard",
			input: "#.#.\n.#.#\n#.#.\n.#.#\n",
			want:  "2",
		},
		{
			name:  "part 1 five squares example",
			input: "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n",
			want:  "5",
		},
		{
			name:  "part 1 thirty squares 5x5 all trees",
			input: "#####\n#####\n#####\n#####\n#####\n",
			want:  "30",
		},
		{
			name:  "part 1 heavy-light mixed grid 10x10",
			input: "##########\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n##########\n",
			want:  "1",
		},
		{
			name:  "part 1 windows line endings",
			input: "#.#.#\r\n.....\r\n#.#.#\r\n.....\r\n#.#.#\r\n",
			want:  "5",
		},
		{
			name:    "part 1 empty grid",
			input:   "\n",
			wantErr: true,
		},
		{
			name:    "part 1 jagged grid",
			input:   "###\n##\n",
			wantErr: true,
		},
		{
			name:  "part 2 rotated 5x5",
			part2: true,
			input: ".#...\n....#\n.....\n#....\n...#.\n",
			want:  "1",
		},
		{
			name:  "part 2 diamond 5x5",
			part2: true,
			input: "..#..\n.....\n#...#\n.....\n..#..\n",
			want:  "1",
		},
		{
			name:  "part 2 rotated 7x7",
			part2: true,
			input: "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n",
			want:  "1",
		},
		{
			name:  "part 2 six squares 3x3 sparse",
			part2: true,
			input: "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n",
			want:  "6",
		},
		{
			name:  "part 2 six squares rotated",
			part2: true,
			input: "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n",
			want:  "6",
		},
		{
			name:  "part 2 five squares 5x5",
			part2: true,
			input: "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n",
			want:  "5",
		},
		{
			name:  "part 2 7x7 all trees",
			part2: true,
			input: "#######\n#######\n#######\n#######\n#######\n#######\n#######\n",
			want:  "196",
		},
	}

	solver := Solver{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := solver.Part1
			if tc.part2 {
				fn = solver.Part2
			}
			got, err := fn([]byte(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (answer %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	benchmarkSolve(b, Solver{}.Part1)
}

func BenchmarkPart2(b *testing.B) {
	benchmarkSolve(b, Solver{}.Part2)
}

func benchmarkSolve(b *testing.B, fn func([]byte) (string, error)) {
	row := bytes.Repeat([]byte(".........#"), 14)
	row = append(row, '\n')
	input := bytes.Repeat(row, 140)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}
