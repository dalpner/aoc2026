#!/usr/bin/env bash
# Legt einen neuen Tag aus der Vorlage an.
# Aufruf: ./scripts/newday.sh 5   -> erzeugt day05/
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "Aufruf: $0 <tag>" >&2
  exit 1
fi

day=$(printf "%02d" "$((10#$1))")
root=$(cd "$(dirname "$0")/.." && pwd)
dir="$root/day$day"

if [ -e "$dir" ]; then
  echo "$dir existiert bereits" >&2
  exit 1
fi

mkdir -p "$dir/testdata"
sed "s/XX/$day/g" "$root/.template/dayXX.go"      > "$dir/day$day.go"
sed "s/XX/$day/g" "$root/.template/dayXX_test.go" > "$dir/day${day}_test.go"
touch "$dir/testdata/example.txt" "$dir/testdata/input.txt"

echo "Angelegt: day$day/"
echo "  -> Beispiel aus der Aufgabe nach day$day/testdata/example.txt"
echo "  -> deinen Input nach              day$day/testdata/input.txt"
