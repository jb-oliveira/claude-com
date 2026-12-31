// Package menu holds the main menu state. It has no rendering dependencies.
package menu

// Screen identifies which list of items is shown.
type Screen int

const (
	ScreenMain Screen = iota
	ScreenOptions
)

// Action is a request the application must carry out after Activate.
type Action int

const (
	ActionNone Action = iota
	ActionQuit
	ActionToggleFullscreen
	ActionStartCampaign
)

type itemID int

const (
	idNewCampaign itemID = iota
	idContinue
	idOptions
	idQuit
	idMotion
	idFullscreen
	idBack
)

// Item is one menu entry.
type Item struct {
	Label    string
	Disabled bool
	id       itemID
}

// Menu is the menu state machine.
type Menu struct {
	screen   Screen
	selected int
	motion   bool
}

// New returns a menu on the main screen with scene motion enabled.
func New() *Menu { return &Menu{motion: true} }

func (m *Menu) Screen() Screen { return m.screen }
func (m *Menu) Selected() int  { return m.selected }
func (m *Menu) Motion() bool   { return m.motion }

// Items returns the entries of the current screen.
func (m *Menu) Items() []Item {
	if m.screen == ScreenOptions {
		motion := "Scene Motion: Off"
		if m.motion {
			motion = "Scene Motion: On"
		}
		return []Item{
			{Label: motion, id: idMotion},
			{Label: "Toggle Fullscreen", id: idFullscreen},
			{Label: "Back", id: idBack},
		}
	}
	return []Item{
		{Label: "New Campaign", id: idNewCampaign},
		{Label: "Continue", Disabled: true, id: idContinue}, // no saves yet
		{Label: "Options", id: idOptions},
		{Label: "Quit", id: idQuit},
	}
}

// Move steps the selection by dir (+1 or -1), wrapping and skipping disabled items.
func (m *Menu) Move(dir int) {
	items := m.Items()
	n := len(items)
	i := m.selected
	for range n {
		i = (i + dir + n) % n
		if !items[i].Disabled {
			break
		}
	}
	m.selected = i
}

// Select highlights item i. Disabled and out of range items are ignored.
func (m *Menu) Select(i int) {
	items := m.Items()
	if i < 0 || i >= len(items) || items[i].Disabled || i == m.selected {
		return
	}
	m.selected = i
}

// Activate triggers the selected item.
func (m *Menu) Activate() Action {
	switch m.Items()[m.selected].id {
	case idNewCampaign:
		return ActionStartCampaign
	case idOptions:
		m.screen, m.selected = ScreenOptions, 0
	case idQuit:
		return ActionQuit
	case idMotion:
		m.motion = !m.motion
	case idFullscreen:
		return ActionToggleFullscreen
	case idBack:
		m.Back()
	}
	return ActionNone
}

// Back leaves the options screen. It does nothing on the main screen.
func (m *Menu) Back() {
	if m.screen != ScreenOptions {
		return
	}
	m.screen, m.selected = ScreenMain, 2
}
