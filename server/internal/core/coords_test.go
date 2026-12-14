package core

import (
	"errors"
	"testing"
)

func TestFromHuman(t *testing.T) {
	tests := []struct {
		name         string
		row, col     int
		wantR, wantC int
		wantErr      error
	}{
		{"top-left", 1, 1, 0, 0, nil},
		{"centre", 5, 5, 4, 4, nil},
		{"bottom-right", 9, 9, 8, 8, nil},
		{"row 0", 0, 5, 0, 0, ErrOutOfRange},
		{"col 0", 5, 0, 0, 0, ErrOutOfRange},
		{"row 10", 10, 1, 0, 0, ErrOutOfRange},
		{"col 10", 1, 10, 0, 0, ErrOutOfRange},
		{"negative", -1, 3, 0, 0, ErrOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, c, err := FromHuman(tt.row, tt.col)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (r != tt.wantR || c != tt.wantC) {
				t.Errorf("got (%d, %d), want (%d, %d)", r, c, tt.wantR, tt.wantC)
			}
		})
	}
}

func TestToHuman(t *testing.T) {
	tests := []struct {
		name         string
		i            int
		wantR, wantC int
	}{
		{"first cell", 0, 1, 1},
		{"end of first row", 8, 1, 9},
		{"start of second row", 9, 2, 1},
		{"centre", 40, 5, 5},
		{"last cell", 80, 9, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, c := ToHuman(tt.i)
			if r != tt.wantR || c != tt.wantC {
				t.Errorf("ToHuman(%d) = (%d, %d), want (%d, %d)", tt.i, r, c, tt.wantR, tt.wantC)
			}
		})
	}
}

// Every cell must survive a trip: index -> human -> 0-based -> index.
func TestHumanRoundTrip(t *testing.T) {
	for i := 0; i < TotalCells; i++ {
		hr, hc := ToHuman(i)
		r, c, err := FromHuman(hr, hc)
		if err != nil {
			t.Fatalf("cell %d: %v", i, err)
		}
		if got := index(r, c); got != i {
			t.Errorf("cell %d came back as %d", i, got)
		}
	}
}

func TestSetRCGetRC(t *testing.T) {
	var b Board
	if err := b.SetRC(9, 9, 5); err != nil {
		t.Fatal(err)
	}
	if b[80] != 5 {
		t.Errorf("SetRC(9, 9) should write index 80, got %v", b[80])
	}
	if err := b.SetRC(1, 1, 7); err != nil {
		t.Fatal(err)
	}
	if b[0] != 7 {
		t.Errorf("SetRC(1, 1) should write index 0, got %v", b[0])
	}
	got, err := b.GetRC(9, 9)
	if err != nil || got != 5 {
		t.Errorf("GetRC(9, 9) = %d, %v; want 5, nil", got, err)
	}
}

func TestRCOutOfRange(t *testing.T) {
	var b Board
	if _, err := b.GetRC(0, 1); !errors.Is(err, ErrOutOfRange) {
		t.Error("GetRC(0, 1) should fail")
	}
	if _, err := b.GetRC(1, 10); !errors.Is(err, ErrOutOfRange) {
		t.Error("GetRC(1, 10) should fail")
	}
	if err := b.SetRC(0, 1, 5); !errors.Is(err, ErrOutOfRange) {
		t.Error("SetRC(0, 1, 5) should fail")
	}
	if err := b.SetRC(1, 1, 10); !errors.Is(err, ErrInvalidDigit) {
		t.Error("SetRC(1, 1, 10) should fail: digit too big")
	}
}
