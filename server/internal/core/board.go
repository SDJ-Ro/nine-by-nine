// NOTE: rows and columns are named from 0 to 8 (NOT 1 to 9) --- use ENUMS???

package core

import (
	"fmt"
	"strings"
)

type Board [81]uint8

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
	return b[index(row, col)], nil
}

func (b *Board) Set(row, col int, digit uint8) error {
	if !inRange(row, col) {
		return fmt.Errorf("cell (%d, %d) out of range: rows and columns run from 0 to 8", row, col)
	}
	if digit > 9 {
		return fmt.Errorf("digit %d out of range: must be 0 to 9", digit)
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
	for row := 0; row < 9; row++ {
		if row > 0 && row%3 == 0 {
			sb.WriteString("------+-------+------\n")
		}
		for col := 0; col < 9; col++ {
			if col > 0 && col%3 == 0 {
				sb.WriteString("| ")
			}
			if v := b[index(row, col)]; v == 0 {
				sb.WriteByte('.')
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