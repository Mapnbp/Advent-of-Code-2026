package day02

import (
	"bytes"
	"testing"
)

func TestDay02(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "obbvb example",
			input: "obbvb",
			want:  "16",
		},
		{
			name:  "roygbv example",
			input: "roygbv",
			want:  "11",
		},
		{
			name:  "vbgyor example",
			input: "vbgyor",
			want:  "30",
		},
		{
			name:  "vvvvvv example",
			input: "vvvvvv",
			want:  "35",
		},
		{
			name:  "trailing newline",
			input: "obbvb\r\n",
			want:  "16",
		},
		{
			name:    "invalid instruction",
			input:   "obx",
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
	input := bytes.Repeat([]byte("roygbvvbgyorobbvb"), 100)
	solver := Solver{}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := solver.Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}
