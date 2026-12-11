package dayXX

import (
	"testing"

	"github.com/dalpner/aoc2026/internal/input"
)

// want == 0 bedeutet: Ergebnis noch unbekannt.
// Der Test schlägt dann nicht fehl, sondern gibt nur aus, was berechnet wurde.
// Sobald AoC eine Antwort bestätigt hat, trägst du sie hier ein – ab dann
// ist der Test ein Regressionstest, falls du später refaktorierst.
var cases = []struct {
	name  string
	file  string
	want1 int
	want2 int
}{
	{name: "example", file: "testdata/example.txt", want1: 0, want2: 0},
	{name: "input", file: "testdata/input.txt", want1: 0, want2: 0},
}

func TestPart1(t *testing.T) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Part1(input.MustRead(t, tc.file))
			check(t, got, tc.want1)
		})
	}
}

func TestPart2(t *testing.T) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Part2(input.MustRead(t, tc.file))
			check(t, got, tc.want2)
		})
	}
}

func check(t *testing.T, got, want int) {
	t.Helper()
	if want == 0 {
		t.Logf("Ergebnis: %d (noch kein erwarteter Wert eingetragen)", got)
		return
	}
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

// Optional: Laufzeit messen mit  go test ./dayXX -bench .
func BenchmarkPart1(b *testing.B) {
	in := input.MustRead(b, "testdata/input.txt")
	for b.Loop() {
		Part1(in)
	}
}

func BenchmarkPart2(b *testing.B) {
	in := input.MustRead(b, "testdata/input.txt")
	for b.Loop() {
		Part2(in)
	}
}
