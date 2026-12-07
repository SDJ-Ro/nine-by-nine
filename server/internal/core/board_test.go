package core

import (
	"strings"
	"testing"
)

const sample = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"

func TestParseBoardValid(t *testing.T) {
	b, err := ParseBoard(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.cells[0] != 5 || b.cells[1] != 3 || b.cells[2] != 0 {
		t.Errorf("first three cells wrong: %v", b.cells[:3])
	}
}

func TestParseBoardDotsEqualZeros(t *testing.T) {
	withZeros, _ := ParseBoard(sample)
	withDots, err := ParseBoard(strings.ReplaceAll(sample, "0", "."))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if withZeros != withDots {
		t.Error("dots and zeros should give the same board")
	}
}

func TestParseBoardInvalid(t *testing.T) {
	tests := map[string]string{
		"empty":     "",
		"too short": sample[:80],
		"too long":  sample + "0",
		"letter":    "x" + sample[1:],
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseBoard(input); err == nil {
				t.Errorf("expected an error for case %q", name)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	b, _ := ParseBoard(sample)
	if b.String() != sample {
		t.Errorf("round trip changed the puzzle:\n got %s\nwant %s", b.String(), sample)
	}
}

func TestGetSet(t *testing.T) {
	var b Board
	if err := b.Set(4, 7, 9); err != nil {
		t.Fatal(err)
	}
	got, _ := b.Get(4, 7)
	if got != 9 {
		t.Errorf("got %d, want 9", got)
	}
}

func TestOutOfRange(t *testing.T) {
	var b Board
	if _, err := b.Get(0, 9); err == nil {
		t.Error("Get(0, 9) should fail")
	}
	if err := b.Set(9, 0, 1); err == nil {
		t.Error("Set(9, 0, 1) should fail")
	}
	if err := b.Set(0, 0, 10); err == nil {
		t.Error("Set(0, 0, 10) should fail")
	}
}

func TestCopyIsIndependent(t *testing.T) {
	a, _ := ParseBoard(sample)
	c := a
	c.Set(0, 0, 9)
	if v, _ := a.Get(0, 0); v != 5 {
		t.Error("changing the copy changed the original")
	}
}

func TestGrid(t *testing.T) {
	b, _ := ParseBoard(sample)
	want := "5 3 . | . 7 . | . . .\n" +
		"6 . . | 1 9 5 | . . .\n" +
		". 9 8 | . . . | . 6 .\n" +
		"------+-------+------\n" +
		"8 . . | . 6 . | . . 3\n" +
		"4 . . | 8 . 3 | . . 1\n" +
		"7 . . | . 2 . | . . 6\n" +
		"------+-------+------\n" +
		". 6 . | . . . | 2 8 .\n" +
		". . . | 4 1 9 | . . 5\n" +
		". . . | . 8 . | . 7 9\n"
	if b.Grid() != want {
		t.Errorf("grid mismatch:\n%s", b.Grid())
	} else {
		t.Log(b.Grid())
	}
}
