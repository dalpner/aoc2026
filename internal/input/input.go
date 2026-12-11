// Package input enthält kleine Helfer zum Einlesen der Rätsel-Inputs.
package input

import (
	"os"
	"strings"
	"testing"
)

// Read liest eine Datei komplett ein und entfernt den abschließenden Zeilenumbruch.
func Read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// Lines teilt einen Input in Zeilen auf.
func Lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// MustRead liest eine Datei für Tests ein.
// Fehlt die Datei (z. B. dein persönlicher input.txt), wird der Test übersprungen statt fehlzuschlagen.
func MustRead(t testing.TB, path string) string {
	t.Helper()
	s, err := Read(path)
	if os.IsNotExist(err) {
		t.Skipf("%s nicht gefunden – übersprungen", path)
	}
	if err != nil {
		t.Fatalf("konnte %s nicht lesen: %v", path, err)
	}
	return s
}
