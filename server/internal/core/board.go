// Package core holds the pure 9x9 Sudoku logic (board, solver, grader).
// It must not import any other package from this project.
//
// Rows, columns and cell indexes are 0-based inside this package.
// Use FromHuman, ToHuman, GetRC and SetRC (coords.go) for 1 to 9 coordinates.
package core

import (
	"fmt"
	"strings"
)

const (
	// Size is the number of rows, columns and digits on the board.
	Size = 9
	// BoxSize is the width and height of one 3x3 box.
	BoxSize = 3
	// TotalCells is the total number of cells (81).
	TotalCells = Size * Size
)

// Board holds the cells row by row. 0 means empty, and the cell at
// (row, col) lives at index row*Size + col.
type Board [TotalCells]uint8

func inRange(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func index(row, col int) int {
	return row*Size + col
}

// Get returns the digit at (row, col), where rows and columns run from 0 to 8.
func (b Board) Get(row, col int) (uint8, error) {
	if !inRange(row, col) {
		return 0, fmt.Errorf("%w: (%d, %d), rows and columns run from 0 to %d", ErrOutOfRange, row, col, Size-1)
	}
	return b[index(row, col)], nil
}

// Set puts digit (0 to 9, where 0 clears the cell) at (row, col).
func (b *Board) Set(row, col int, digit uint8) error {
	if !inRange(row, col) {
		return fmt.Errorf("%w: (%d, %d), rows and columns run from 0 to %d", ErrOutOfRange, row, col, Size-1)
	}
	if digit > Size {
		return fmt.Errorf("%w: %d, must be 0 to %d", ErrInvalidDigit, digit, Size)
	}
	b[index(row, col)] = digit
	return nil
}

// IsEmpty reports whether cell i (0 to 80) is empty. It panics if i is out of range.
func (b Board) IsEmpty(i int) bool {
	return b[i] == 0
}

// Clone returns an independent copy of the board.
func (b Board) Clone() Board {
	return b
}

// String prints the board as a 9x9 grid with lines between the 3x3 boxes.
// Empty cells show as ".".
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
