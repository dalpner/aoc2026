# Advent of Code in Go

## Struktur

```
aoc2026/
├── go.mod
├── .gitignore              # schließt input.txt aus
├── .template/              # Vorlage (Ordner mit "." ignoriert Go)
│   ├── dayXX.go
│   └── dayXX_test.go
├── internal/input/         # gemeinsame Helfer zum Einlesen
│   └── input.go
├── scripts/newday.sh       # legt einen neuen Tag an
└── day01/
    ├── day01.go            # Part1 / Part2
    ├── day01_test.go       # Tests gegen Beispiel + echten Input
    └── testdata/           # wird von Go beim Bauen ignoriert
        ├── example.txt
        └── input.txt
```

## Ablauf pro Tag

1. `./scripts/newday.sh 2` legt `day02/` an
2. Beispiel aus der Aufgabe in `testdata/example.txt` kopieren
3. Erwartete Beispiel-Lösung in `day02_test.go` bei `example` → `want1` eintragen
4. Lösen, bis `go test ./day02 -run Part1 -v` grün ist
5. Ausgabe für `input` ablesen, bei AoC einreichen, danach als `want1` eintragen
6. Dasselbe für Part 2

## Befehle

```bash
go test ./day01 -v              # ein Tag
go test ./day01 -run Part2 -v   # nur Teil 2
go test ./... -v                # alle Tage
go test ./day01 -bench .        # Laufzeit messen
```
