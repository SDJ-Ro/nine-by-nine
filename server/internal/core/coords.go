package core

import "fmt"

func FromHuman(row, col int) (int, int, error) {
	if row < 1 || row > Size || col < 1 || col > Size {
		return 0, 0, fmt.Errorf("%w: (%d, %d), rows and columns run from 1 to %d", ErrOutOfRange, row, col, Size)
	}
	return row - 1, col - 1, nil
}

// No validation of input i added as it is internally geenerated but it must always be between (inclusive of) 0 and 80.
func ToHuman(i int) (row, col int) {
	return i/Size + 1, i%Size + 1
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
