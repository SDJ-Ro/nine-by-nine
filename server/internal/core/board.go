// NOTE: rows and columns are named from 0 to 8 (NOT 1 to 9)

package core

import (
	"fmt"
	"strings"
)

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

func inRange(row, col int) bool {
	return row >= 0 && row <= 8 && col >= 0 && col <= 8
}

func index(row, col int) int {
	return row*9 + col
}

func (b Board) Get(row, col int) (uint8, error) {
	if !inRange(row, col) {
		return 0, fmt.Errorf("cell (%d, %d) out of range: rows and columns run from 0 to 8", row, col)
	}
	i := index(row, col)
	return b.cells[i], nil
}

func (b *Board) Set(row, col int, v uint8) error {
	if !inRange(row, col) {
		return fmt.Errorf("cell (%d, %d) out of range: rows and columns run from 0 to 8", row, col)
	}

	if v > 9 {
		return fmt.Errorf("value %d out of range: must be 0 to 9", v)
	}
	
	i := index(row, col)
	b.cells[i] = v
	return nil
}

func (b Board) String() string {
	out := make([]byte, 81)
	for i, v := range b.cells {
		out[i] = '0' + v
	}
	return string(out)
}

func (b Board) Grid() string {
	var sb strings.Builder

	for row := 0; row < 9; row++ {
		if row > 0 && row%3 == 0 {
			sb.WriteString("------+-------+------\n")
		}
		for col := 0; col < 9; col++ {
			if col > 0 && col%3 == 0 {
				sb.WriteString("| ")
			}

			v := b.cells[index(row, col)]
			if v == 0 {
				sb.WriteString(".")
			} else {
				sb.WriteByte('0' + v)
			}

			if col < 8 {
				sb.WriteByte(' ')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}