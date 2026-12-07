package core

import (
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
	tests := map[string]string{
		"empty":     "",
		"too short": sample[:80],
		"too long":  sample + "0",
		"letter":    "x" + sample[1:],
		"space":     " " + sample[1:],
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(input); err == nil {
				t.Errorf("expected an error for %q", name)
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