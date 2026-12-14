package core

import (
	"fmt"
	"strings"
)

const (
	Size       = 9
	BoxSize    = 3
	TotalCells = Size * Size
)

type Board [TotalCells]uint8

func inRange(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func index(row, col int) int {
	return row*Size + col
}

func (b Board) Get(row, col int) (uint8, error) {
	if !inRange(row, col) {
		return 0, fmt.Errorf("%w: (%d, %d), rows and columns run from 0 to %d", ErrOutOfRange, row, col, Size-1)
	}
	return b[index(row, col)], nil
}

func (b *Board) Set(row, col int, digit uint8) error {
	if !inRange(row, col) {
		return 0, fmt.Errorf("%w: (%d, %d), rows and columns run from 0 to %d", ErrOutOfRange, row, col, Size-1)
	}
	if digit > Size {
		return fmt.Errorf("%w: %d, must be 0 to %d", ErrInvalidDigit, digit, Size)
	}
	b[index(row, col)] = digit
	return nil
}

func (b Board) IsEmpty(i int) bool {
	return b[i] == 0
}

func (b Board) Clone() Board {
	return b
}

func (b Board) String() string {
	var sb strings.Builder
	for row := 0; row < Size; row++ {
		if row > 0 && row%BoxSize == 0 {
			sb.WriteString("------+-------+------\n")
		}
		for col := 0; col < Size; col++ {
			if col > 0 && col%BoxSize == 0 {
				sb.WriteString("| ")
			}
			if v := b[index(row, col)]; v == 0 {
				sb.WriteByte('.')
			} else {
				sb.WriteByte('0' + v)
			}
			if col < Size-1 {
				sb.WriteByte(' ')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
