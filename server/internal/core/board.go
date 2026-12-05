package core

import "fmt"

type Board struct {
	cells [81]uint8
}

func ParseBoard(s string) (Board, error) {
	if len(s) != 81 {
		return Board{}, fmt.Errorf("Puzzle must be 81 characters, received only %d", len(s))
	}

	var b Board

	for i := 0; i < 81; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			b.cells[i] = c - '0'
		case c == '.':
			b.cells[i] = 0
		default:
			return Board{}, fmt.Errorf("invalid character %q at position %d", c, i)
		}
	}
	return b, nil
}

func (b Board) CellAddress(row, col int) uint8
