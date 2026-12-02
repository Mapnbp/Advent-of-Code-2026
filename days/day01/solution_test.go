package day01

import (
	"bytes"
	"testing"
)

const exampleInput = "57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76"

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "official example",
			input: exampleInput,
			want:  "186276",
		},
		{
			name:  "multiline and windows newlines",
			input: "10\r\n20 10\n30\t20\r\n10 20 30\n40\n",
			want:  "6000",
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
	// Repeat the example 500 times (~10,500 IDs) to benchmark realistic input size.
	input := bytes.Repeat([]byte(exampleInput+"\n"), 500)
	solver := Solver{}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := solver.Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}
