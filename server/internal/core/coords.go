package core

import "fmt"

func FromHuman(row, col int) (int, int, error) {
	if row < 1 || row > 9 || col < 1 || col > 9 {
		return 0, 0, fmt.Errorf("cell (%d, %d) is off the board: rows and columns run from 1 to 9", row, col)
	}
	return row - 1, col - 1, nil
}

func ToHuman(i int) (row, col int) {
	return i/9 + 1, i%9 + 1
}

// GetRC and SetRC take human coordinates (1 to 9).
func (b Board) GetRC(row, col int) (uint8, error) {
	r, c, err := FromHuman(row, col)
	if err != nil {
		return 0, err
	}
	return b.Get(r, c)
}

func (b *Board) SetRC(row, col int, digit uint8) error {
	r, c, err := FromHuman(row, col)
	if err != nil {
		return err
	}
	return b.Set(r, c, digit)
}