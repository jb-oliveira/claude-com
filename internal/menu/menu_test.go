package menu

import "testing"

func TestStartsOnFirstEnabledItem(t *testing.T) {
	m := New()
	if got := m.Items()[m.Selected()].Label; got != "New Campaign" {
		t.Fatalf("selected %q, want New Campaign", got)
	}
}

func TestMoveSkipsDisabledAndWraps(t *testing.T) {
	m := New()
	m.Move(1) // Continue is disabled
	if got := m.Items()[m.Selected()].Label; got != "Options" {
		t.Fatalf("down: selected %q, want Options", got)
	}
	m.Move(1)
	m.Move(1) // past Quit
	if m.Selected() != 0 {
		t.Fatalf("wrap down: selected %d, want 0", m.Selected())
	}
	m.Move(-1)
	if got := m.Items()[m.Selected()].Label; got != "Quit" {
		t.Fatalf("wrap up: selected %q, want Quit", got)
	}
}

func TestSelectIgnoresDisabledAndOutOfRange(t *testing.T) {
	m := New()
	for _, i := range []int{1, -1, 99} {
		m.Select(i)
		if m.Selected() != 0 {
			t.Fatalf("Select(%d) moved selection to %d", i, m.Selected())
		}
	}
}

func TestNewCampaignStarts(t *testing.T) {
	m := New()
	if a := m.Activate(); a != ActionStartCampaign {
		t.Fatalf("action %v, want start campaign", a)
	}
}

func TestQuit(t *testing.T) {
	m := New()
	m.Move(-1)
	if a := m.Activate(); a != ActionQuit {
		t.Fatalf("action %v, want quit", a)
	}
}

func openOptions(m *Menu) {
	m.Select(2)
	m.Activate()
}

func TestOptionsToggleAndBack(t *testing.T) {
	m := New()
	openOptions(m)
	if m.Screen() != ScreenOptions {
		t.Fatal("want options screen")
	}
	if !m.Motion() || m.Items()[0].Label != "Scene Motion: On" {
		t.Fatalf("motion should start on, label %q", m.Items()[0].Label)
	}
	m.Activate()
	if m.Motion() || m.Items()[0].Label != "Scene Motion: Off" {
		t.Fatalf("motion should be off, label %q", m.Items()[0].Label)
	}
	m.Move(1)
	if a := m.Activate(); a != ActionToggleFullscreen {
		t.Fatalf("action %v, want toggle fullscreen", a)
	}
	m.Back()
	if m.Screen() != ScreenMain || m.Items()[m.Selected()].Label != "Options" {
		t.Fatal("back should return to main with Options selected")
	}
}

func TestBackOnMainDoesNothing(t *testing.T) {
	m := New()
	m.Back()
	if m.Screen() != ScreenMain || m.Selected() != 0 {
		t.Fatal("back on main changed state")
	}
}

func TestHitTest(t *testing.T) {
	r := Layout(1280, 720, 4)
	if len(r) != 4 {
		t.Fatalf("got %d rects", len(r))
	}
	for i, rc := range r {
		if rc.X < 0 || rc.Y < 0 || rc.X+rc.W > 1280 || rc.Y+rc.H > 720 {
			t.Fatalf("rect %d outside window: %+v", i, rc)
		}
		if got := Hit(r, rc.X+rc.W/2, rc.Y+rc.H/2); got != i {
			t.Fatalf("Hit centre of %d = %d", i, got)
		}
	}
	if got := Hit(r, 1279, 1); got != -1 {
		t.Fatalf("Hit empty space = %d", got)
	}
}
