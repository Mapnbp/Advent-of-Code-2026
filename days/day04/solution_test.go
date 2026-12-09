package day04

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestDay04(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "part 1 official example",
			input: "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n",
			want:  "16",
		},
		{
			name:  "part 1 individual rgbrgbrgbr",
			input: "rgbrgbrgbr\n",
			want:  "3",
		},
		{
			name:  "part 1 individual ?rv",
			input: "?rv\n",
			want:  "2",
		},
		{
			name:  "part 1 individual o??v???y",
			input: "o??v???y\n",
			want:  "5",
		},
		{
			name:  "part 1 individual ??bg?v??",
			input: "??bg?v??\n",
			want:  "4",
		},
		{
			name:  "part 1 individual ??b?????",
			input: "??b?????\n",
			want:  "1",
		},
		{
			name:  "part 1 individual ???",
			input: "???\n",
			want:  "1",
		},
		{
			name:  "part 1 conflict across wildcard",
			input: "r?g\n",
			want:  "3",
		},
		{
			name:  "part 1 windows line endings",
			input: "rgbrgbrgbr\r\n?rv\r\no??v???y\r\n??bg?v??\r\n??b?????\r\n???\r\n",
			want:  "16",
		},
		{
			name:    "part 1 empty input",
			input:   "\n",
			wantErr: true,
		},
		{
			name:    "part 1 invalid character",
			input:   "rgbx\n",
			wantErr: true,
		},
		{
			name:  "part 2 official example",
			part2: true,
			input: "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n",
			want:  "16",
		},
		{
			name:  "part 2 windows line endings",
			part2: true,
			input: "rro??\r\n?g\r\n?g???\r\n??r?????\r\n??g?\r\n??\r\nyy?v?o\r\n???v\r\nb?g??\r\n?y??v?or\r\n????r?o\r\n??\r\n?????\r\n?r??v?r\r\n",
			want:  "16",
		},
		{
			name:    "part 2 empty input",
			part2:   true,
			input:   "\n\r\n",
			wantErr: true,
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

// minInstructionsNaive is an independent O(n^2) oracle used to cross-check
// both the uint64 bitmask fast-path and the O(n log n) NTT solver.
func minInstructionsNaive(barcode []byte) int {
	n := len(barcode)
	for p := 1; p < n; p++ {
		valid := true
		limit := min(p, n-p)
		for r := range limit {
			var color byte
			for i := r; i < n; i += p {
				c := barcode[i]
				if c == '?' {
					continue
				}
				if color == 0 {
					color = c
				} else if color != c {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
		}
		if valid {
			return p
		}
	}
	return n
}

func TestBitmaskAndNTTMatchOracle(t *testing.T) {
	alphabet := []byte("roygbv??????")
	rng := rand.New(rand.NewPCG(42, 2026))

	lengths := []int{1, 2, 3, 7, 8, 15, 16, 31, 32, 63, 64, 65, 100, 257}
	for _, n := range lengths {
		for trial := range 25 {
			buf := make([]byte, n)
			for i := range buf {
				buf[i] = alphabet[rng.IntN(len(alphabet))]
			}
			want := minInstructionsNaive(buf)

			if n <= 64 {
				gotMask, err := minInstructionsBitmask(buf)
				if err != nil {
					t.Fatalf("bitmask error (n=%d, trial=%d): %v", n, trial, err)
				}
				if gotMask != want {
					t.Fatalf("bitmask mismatch (n=%d, trial=%d, s=%q): got %d, want %d", n, trial, buf, gotMask, want)
				}
			}

			gotNTT, err := minInstructionsNTT(buf)
			if err != nil {
				t.Fatalf("ntt error (n=%d, trial=%d): %v", n, trial, err)
			}
			if gotNTT != want {
				t.Fatalf("ntt mismatch (n=%d, trial=%d, s=%q): got %d, want %d", n, trial, buf, gotNTT, want)
			}
		}
	}
}

func BenchmarkPart1(b *testing.B) {
	sample := []byte("rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n")
	input := bytes.Repeat(sample, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := (Solver{}).Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPart2(b *testing.B) {
	// ~20,000-char giant barcode (representative of Part 2 input size).
	sample := []byte("rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n")
	input := bytes.Repeat(sample, 280)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := (Solver{}).Part2(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPart1LargeNTT(b *testing.B) {
	// 2048-char worst-case barcode with period 2048 (only two conflicting colors at the ends).
	buf := bytes.Repeat([]byte("?"), 2048)
	buf[0] = 'r'
	buf[1] = 'g'
	buf[2046] = 'b'
	buf[2047] = 'v'
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := minInstructions(buf); err != nil {
			b.Fatal(err)
		}
	}
}
