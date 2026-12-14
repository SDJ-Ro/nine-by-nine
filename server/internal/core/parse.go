package core

import "fmt"

func Parse(s string) (Board, error) {
	if len(s) != TotalCells {
		return Board{}, fmt.Errorf("%w: want %d characters, got %d", ErrBadLength, TotalCells, len(s))
	}
	var b Board
	for i := 0; i < TotalCells; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			b[i] = c - '0'
		case c == '.':
			b[i] = 0
		default:
			return Board{}, fmt.Errorf("%w: %q at position %d", ErrBadCharacter, c, i)
		}
	}
	return b, nil
}

func Format(b Board) string {
	out := make([]byte, TotalCells)
	for i, v := range b {
		out[i] = '0' + v
	}
	return string(out)
}
