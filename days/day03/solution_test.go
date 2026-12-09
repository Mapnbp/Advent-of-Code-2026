package day03

import (
	"bytes"
	"testing"
)

func TestDay03(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "one square 5x5 corners",
			input: "#...#\n.....\n.....\n.....\n#...#\n",
			want:  "1",
		},
		{
			name:  "one square 2x2 bottom",
			input: ".....\n.....\n.##..\n.##.#\n",
			want:  "1",
		},
		{
			name:  "two squares checkerboard",
			input: "#.#.\n.#.#\n#.#.\n.#.#\n",
			want:  "2",
		},
		{
			name:  "five squares example",
			input: "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n",
			want:  "5",
		},
		{
			name:  "thirty squares 5x5 all trees",
			input: "#####\n#####\n#####\n#####\n#####\n",
			want:  "30",
		},
		{
			name:  "heavy-light mixed grid 10x10",
			input: "##########\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n#........#\n##########\n",
			want:  "1",
		},
		{
			name:  "windows line endings",
			input: "#.#.#\r\n.....\r\n#.#.#\r\n.....\r\n#.#.#\r\n",
			want:  "5",
		},
		{
			name:    "empty grid",
			input:   "\n",
			wantErr: true,
		},
		{
			name:    "jagged grid",
			input:   "###\n##\n",
			wantErr: true,
		},
	}

	solver := Solver{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solver.Part1([]byte(tc.input))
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
				t.Errorf("Part1() = %q, want %q", got, tc.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	// 140x140 sparse grid (~10% trees)
	row := bytes.Repeat([]byte(".........#"), 14)
	row = append(row, '\n')
	input := bytes.Repeat(row, 140)
	solver := Solver{}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := solver.Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}
