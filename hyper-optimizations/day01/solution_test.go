package day01

import (
	"bytes"
	"testing"
)

const exampleInput = "57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76"

func TestHyperDay01(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "part 1 official example",
			input: exampleInput,
			want:  "186276",
		},
		{
			name:  "part 2 official example",
			part2: true,
			input: exampleInput,
			want:  "193050",
		},
		{
			name:  "multiline and windows newlines",
			input: "10\r\n20 10\n30\t20\r\n10 20 30\n40\n",
			want:  "6000",
		},
		{
			name:  "fallback to map for negative and large IDs",
			input: "-5 5000 -5 10 5000 10 5000 -5 10 99999",
			want:  "-250000",
		},
		{
			name:    "fewer than three unique IDs",
			input:   "12 12 5 5 12",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "   \n\t ",
			wantErr: true,
		},
		{
			name:    "invalid token",
			input:   "57 abc 43",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := Part1
			if tc.part2 {
				fn = Part2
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

func BenchmarkHyperPart1(b *testing.B) {
	benchmarkSolve(b, Part1)
}

func BenchmarkHyperPart2(b *testing.B) {
	benchmarkSolve(b, Part2)
}

func BenchmarkHyperPart1Int64(b *testing.B) {
	benchmarkSolveInt64(b, Part1Int64)
}

func BenchmarkHyperPart2Int64(b *testing.B) {
	benchmarkSolveInt64(b, Part2Int64)
}

func benchmarkSolve(b *testing.B, fn func([]byte) (string, error)) {
	input := bytes.Repeat([]byte(exampleInput+"\n"), 500)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkSolveInt64(b *testing.B, fn func([]byte) (int64, error)) {
	input := bytes.Repeat([]byte(exampleInput+"\n"), 500)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}
