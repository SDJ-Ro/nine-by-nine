package core

import (
	"errors"
	"strings"
	"testing"
)

const sample = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"

func TestParseValid(t *testing.T) {
	b, err := Parse(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b[0] != 5 || b[1] != 3 || b[2] != 0 {
		t.Errorf("first three cells wrong: %v", b[:3])
	}
}

func TestParseDotsEqualZeros(t *testing.T) {
	withZeros, _ := Parse(sample)
	withDots, err := Parse(strings.ReplaceAll(sample, "0", "."))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if withZeros != withDots {
		t.Error("dots and zeros should give the same board")
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  error
	}{
		{"empty", "", ErrBadLength},
		{"too short", sample[:80], ErrBadLength},
		{"too long", sample + "0", ErrBadLength},
		{"letter", "x" + sample[1:], ErrBadCharacter},
		{"space", " " + sample[1:], ErrBadCharacter},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.input)
			if !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	b, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := Format(b); got != sample {
		t.Errorf("round trip changed the puzzle:\n got %s\nwant %s", got, sample)
	}
}
