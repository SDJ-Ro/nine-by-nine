package core

import (
	"errors"
	"testing"
)

func TestGetSet(t *testing.T) {
	var b Board
	if err := b.Set(4, 7, 9); err != nil {
		t.Fatal(err)
	}
	got, err := b.Get(4, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got != 9 {
		t.Errorf("got %d, want 9", got)
	}
	if b[4*9+7] != 9 {
		t.Error("index should be row*9 + col")
	}
}

func TestOutOfRange(t *testing.T) {
	var b Board
	tests := []struct {
		name string
		call func() error
		want error
	}{
		{"get col 9", func() error { _, err := b.Get(0, 9); return err }, ErrOutOfRange},
		{"get row -1", func() error { _, err := b.Get(-1, 0); return err }, ErrOutOfRange},
		{"set row 9", func() error { return b.Set(9, 0, 1) }, ErrOutOfRange},
		{"set col -1", func() error { return b.Set(0, -1, 1) }, ErrOutOfRange},
		{"set digit 10", func() error { return b.Set(0, 0, 10) }, ErrInvalidDigit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestIsEmpty(t *testing.T) {
	var b Board
	if !b.IsEmpty(40) {
		t.Error("new board cell should be empty")
	}
	b.Set(4, 4, 5)
	if b.IsEmpty(40) {
		t.Error("cell 40 should not be empty after Set")
	}
	b.Set(4, 4, 0)
	if !b.IsEmpty(40) {
		t.Error("setting 0 should clear the cell")
	}
}

func TestCloneIsIndependent(t *testing.T) {
	var a Board
	a.Set(0, 0, 5)
	c := a.Clone()
	c.Set(0, 0, 9)
	if v, _ := a.Get(0, 0); v != 5 {
		t.Error("changing the clone changed the original")
	}
	if v, _ := c.Get(0, 0); v != 9 {
		t.Error("clone should hold its own change")
	}
}

func TestString(t *testing.T) {
	var b Board
	b.Set(0, 0, 5)
	b.Set(4, 4, 9)
	b.Set(8, 8, 1)
	want := "5 . . | . . . | . . .\n" +
		". . . | . . . | . . .\n" +
		". . . | . . . | . . .\n" +
		"------+-------+------\n" +
		". . . | . . . | . . .\n" +
		". . . | . 9 . | . . .\n" +
		". . . | . . . | . . .\n" +
		"------+-------+------\n" +
		". . . | . . . | . . .\n" +
		". . . | . . . | . . .\n" +
		". . . | . . . | . . 1\n"
	if got := b.String(); got != want {
		t.Errorf("grid mismatch:\n got:\n%s\nwant:\n%s", got, want)
	}
}
