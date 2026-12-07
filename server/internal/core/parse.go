package core

import "fmt"

func Parse(s string) (Board, error) {
	if len(s) != 81 {
		return Board{}, fmt.Errorf("puzzle must be 81 characters, got %d", len(s))
	}
	var b Board
	for i := 0; i < 81; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			b[i] = c - '0'
		case c == '.':
			b[i] = 0
		default:
			return Board{}, fmt.Errorf("invalid character %q at position %d", c, i)
		}
	}
	return b, nil
}

func Format(b Board) string {
	out := make([]byte, 81)
	for i, v := range b {
		out[i] = '0' + v
	}
	return string(out)
}