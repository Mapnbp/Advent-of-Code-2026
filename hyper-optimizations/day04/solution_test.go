package day04

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestHyperDay04(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    int64
		wantErr bool
	}{
		{
			name:  "part 1 official example",
			input: "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n",
			want:  16,
		},
		{
			name:  "part 1 conflict across wildcard",
			input: "r?g\n",
			want:  3,
		},
		{
			name:  "part 1 windows line endings",
			input: "rgbrgbrgbr\r\n?rv\r\no??v???y\r\n??bg?v??\r\n??b?????\r\n???\r\n",
			want:  16,
		},
		{
			name:    "part 1 empty input",
			input:   "\n",
			wantErr: true,
		},
		{
			name:    "part 1 invalid char",
			input:   "rgbx\n",
			wantErr: true,
		},
		{
			name:  "part 2 official example",
			part2: true,
			input: "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n",
			want:  16,
		},
		{
			name:  "part 2 windows line endings",
			part2: true,
			input: "rro??\r\n?g\r\n?g???\r\n??r?????\r\n??g?\r\n??\r\nyy?v?o\r\n???v\r\nb?g??\r\n?y??v?or\r\n????r?o\r\n??\r\n?????\r\n?r??v?r\r\n",
			want:  16,
		},
		{
			name:    "part 2 empty input",
			part2:   true,
			input:   "\r\n\n",
			wantErr: true,
		},
		{
			name:    "part 2 invalid char",
			part2:   true,
			input:   "rro?\n?z\n",
			wantErr: true,
		},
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

func TestHyperPart2AdversarialNTTFallback(t *testing.T) {
	// Mostly wildcards with conflicts only at the extreme ends: exhausts AVX2 budget
	// and must transparently fall back to exact O(n log n) NTT.
	buf := bytes.Repeat([]byte("?"), 1024)
	buf[0] = 'r'
	buf[1023] = 'g'
	// Only conflicting distance is d = 1023 = 3 * 11 * 31.
	// Period 1 fails (1 | 1023), period 2 succeeds (2 does not divide 1023)!
	got, err := Part2Int64(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 2 {
		t.Fatalf("got %d, want 2", got)
	}

	// Now make all small primes divide a conflicting distance: put 'g' at 1020 and 'b' at 1021, etc.
	buf2 := bytes.Repeat([]byte("?"), 512)
	buf2[0] = 'r'
	buf2[1] = 'g'
	buf2[2] = 'b'
	buf2[511] = 'v'
	got2, err := Part2Int64(buf2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want2, err := minInstructionsNTT(buf2)
	if err != nil {
		t.Fatalf("ntt error: %v", err)
	}
	if got2 != int64(want2) {
		t.Fatalf("got %d, want %d", got2, want2)
	}
}

func TestHyperMatchesRealInput(t *testing.T) {
	path := filepath.Join("..", "..", "days", "day04", "input.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("real input not present at %s: %v", path, err)
	}

	p1, err := Part1Int64(data)
	if err != nil {
		t.Fatalf("Part1Int64 error: %v", err)
	}
	if p1 != 7936 {
		t.Fatalf("Part1Int64 got %d, want 7936", p1)
	}

	p2, err := Part2Int64(data)
	if err != nil {
		t.Fatalf("Part2Int64 error: %v", err)
	}
	if p2 != 1532 {
		t.Fatalf("Part2Int64 got %d, want 1532", p2)
	}
}

func BenchmarkHyperPart1(b *testing.B) {
	sample := []byte("rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n")
	input := bytes.Repeat(sample, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHyperPart1Int64(b *testing.B) {
	sample := []byte("rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n")
	input := bytes.Repeat(sample, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Part1Int64(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHyperPart2(b *testing.B) {
	sample := []byte("rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n")
	input := bytes.Repeat(sample, 280)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Part2(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHyperPart2Int64(b *testing.B) {
	sample := []byte("rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n")
	input := bytes.Repeat(sample, 280)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Part2Int64(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHyperRealInput(b *testing.B) {
	path := filepath.Join("..", "..", "days", "day04", "input.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		b.Skipf("real input not present: %v", err)
	}

	b.Run("Part1Int64", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			if _, err := Part1Int64(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Part2Int64", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			if _, err := Part2Int64(data); err != nil {
				b.Fatal(err)
			}
		}
	})
}
