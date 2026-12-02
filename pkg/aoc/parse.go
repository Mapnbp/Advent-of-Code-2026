package aoc

import "bytes"

// TrimTrailingNewlines removes trailing \r and \n bytes without allocating.
func TrimTrailingNewlines(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

// ForEachLine iterates over lines in b without allocating a slice of lines.
// Both \n and \r\n line endings are handled cleanly.
func ForEachLine(b []byte, fn func(line []byte) error) error {
	b = TrimTrailingNewlines(b)
	for len(b) > 0 {
		idx := bytes.IndexByte(b, '\n')
		var line []byte
		if idx < 0 {
			line = b
			b = nil
		} else {
			line = b[:idx]
			b = b[idx+1:]
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if err := fn(line); err != nil {
			return err
		}
	}
	return nil
}

// ParseInt parses a signed base-10 integer from b without allocating.
// Returns the parsed value and true, or 0 and false if b is empty or invalid.
func ParseInt(b []byte) (int, bool) {
	if len(b) == 0 {
		return 0, false
	}
	neg := false
	i := 0
	if b[0] == '-' {
		neg = true
		i = 1
	} else if b[0] == '+' {
		i = 1
	}
	if i == len(b) {
		return 0, false
	}
	n := 0
	for ; i < len(b); i++ {
		c := b[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if neg {
		n = -n
	}
	return n, true
}
