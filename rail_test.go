package main

import (
	"testing"

	"umbralwatch/internal/menu"
)

func TestRailOpensSwitchesAndClosesPanels(t *testing.T) {
	var r rail
	if _, open := r.panel(); open {
		t.Fatal("starts with a panel open")
	}
	if r.press(0) {
		t.Fatal("first entry asked to leave the globe")
	}
	if e, open := r.panel(); !open || e.name != "SCRAMBLE" {
		t.Fatalf("panel = %q %v", e.name, open)
	}
	r.press(1)
	if e, _ := r.panel(); e.name != "HAVENS" {
		t.Fatalf("panel = %q, want HAVENS", e.name)
	}
	r.press(1) // same button closes
	if _, open := r.panel(); open {
		t.Fatal("panel still open")
	}
}

func TestRailLastEntryLeavesGlobe(t *testing.T) {
	var r rail
	if !r.press(len(railEntries) - 1) {
		t.Fatal("system entry should return to the menu")
	}
}

func TestRailClose(t *testing.T) {
	var r rail
	if r.close() {
		t.Fatal("closed nothing")
	}
	r.press(2)
	if !r.close() {
		t.Fatal("did not close the open panel")
	}
}

func TestRailClearOfClockAndTimeBarAtMinimumSize(t *testing.T) {
	const w, h = 800.0, 560.0
	overlap := func(a, b menu.Rect) bool {
		return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
	}
	clock := menu.Rect{X: 20, Y: 20, W: 250, H: 92}
	others := append(timeButtons(w, h), clock)
	for i, a := range append(railButtons(), panelRect()) {
		for _, b := range others {
			if overlap(a, b) {
				t.Fatalf("rail rect %d %+v overlaps %+v", i, a, b)
			}
		}
	}
}
