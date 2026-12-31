package main

import (
	"testing"

	"umbralwatch/internal/dossier"
)

func TestLibraryStepWraps(t *testing.T) {
	var l library
	l.step(-1)
	if l.current != len(dossier.Entries)-1 {
		t.Fatalf("current = %d, want last", l.current)
	}
	l.step(1)
	if l.current != 0 {
		t.Fatalf("current = %d, want 0", l.current)
	}
}

func TestLibraryFitsMinimumWindow(t *testing.T) {
	const w, h = 800.0, 560.0
	rows := libraryRows()
	if len(rows) != len(dossier.Entries) {
		t.Fatalf("%d rows", len(rows))
	}
	for i, r := range rows {
		if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
			t.Fatalf("row %d %+v outside window", i, r)
		}
		if i > 0 && r.Y < rows[i-1].Y+rows[i-1].H {
			t.Fatalf("row %d overlaps the one above", i)
		}
	}
}
