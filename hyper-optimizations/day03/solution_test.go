package day03

import (
	"bytes"
	"testing"
)

func TestHyperDay03(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    int64
		wantErr bool
	}{
		{name: "part 1 5x5 corners", input: "#...#\n.....\n.....\n.....\n#...#\n", want: 1},
		{name: "part 1 5x5 five squares", input: "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n", want: 5},
		{name: "part 1 5x5 all trees", input: "#####\n#####\n#####\n#####\n#####\n", want: 30},
		{name: "part 1 heavy-light 10x10", input: "##########\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n##########\n", want: 1},
		{name: "part 1 avx2 >32 cols", input: "#...............................#\n.................................\n#...............................#\n", want: 0},
		{name: "part 1 avx2 33x33 square", input: string(makeBox(33)), want: 1},
		{name: "part 1 empty grid", input: "\n", wantErr: true},
		{name: "part 2 rotated 5x5", part2: true, input: ".#...\n....#\n.....\n#....\n...#.\n", want: 1},
		{name: "part 2 diamond 5x5", part2: true, input: "..#..\n.....\n#...#\n.....\n..#..\n", want: 1},
		{name: "part 2 rotated 7x7", part2: true, input: "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n", want: 1},
		{name: "part 2 six squares 3x3 sparse", part2: true, input: "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n", want: 6},
		{name: "part 2 six squares rotated", part2: true, input: "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n", want: 6},
		{name: "part 2 five squares 5x5", part2: true, input: "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n", want: 5},
		{name: "part 2 7x7 all trees", part2: true, input: "#######\n#######\n#######\n#######\n#######\n#######\n#######\n", want: 196},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := Part1Int64
			if tc.part2 {
				fn = Part2Int64
			}
			got, err := fn([]byte(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (answer %d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func makeBox(n int) []byte {
	var buf bytes.Buffer
	for r := range n {
		for c := range n {
			if (r == 0 || r == n-1) && (c == 0 || c == n-1) {
				buf.WriteByte('#')
			} else {
				buf.WriteByte('.')
			}
		}
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func BenchmarkHyperPart1(b *testing.B) {
	benchmarkStr(b, Part1)
}

func BenchmarkHyperPart2(b *testing.B) {
	benchmarkStr(b, Part2)
}

func BenchmarkHyperPart1Int64(b *testing.B) {
	benchmarkInt64(b, Part1Int64)
}

func BenchmarkHyperPart2Int64(b *testing.B) {
	benchmarkInt64(b, Part2Int64)
}

func benchmarkStr(b *testing.B, fn func([]byte) (string, error)) {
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

func benchmarkInt64(b *testing.B, fn func([]byte) (int64, error)) {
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
