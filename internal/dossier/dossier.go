// Package dossier is the in-game encyclopedia. All of it is original writing.
package dossier

// Category groups entries in the list.
type Category int

const (
	Gear Category = iota
	Armor
	Craft
	Visitors
)

// CategoryNames is indexed by Category.
var CategoryNames = []string{"FIELD GEAR", "PROTECTION", "CRAFT", "VISITORS"}

// Fact is one line of an entry's data sheet.
type Fact struct{ Label, Value string }

// Entry is one page of the encyclopedia. ID also selects its illustration.
type Entry struct {
	ID       string
	Name     string
	Category Category
	Text     string
	Facts    []Fact
}

// Entries are ordered by category.
var Entries = []Entry{
	{"arclance", "Arc Lance", Gear,
		"A two-handed pole that throws a short, branching bolt. It does not punch through anything, but it follows metal and wet ground, so squads learn not to stand in puddles.",
		[]Fact{{"Reach", "Short"}, {"Charges", "6"}, {"Weight", "Heavy"}}},
	{"flarecaster", "Flare Caster", Gear,
		"A stubby launcher for burning magnesium slugs. The Watch bought it to see in the dark and kept it because most Visitors hate the light more than the heat.",
		[]Fact{{"Reach", "Medium"}, {"Charges", "4"}, {"Effect", "Light and burn"}}},
	{"tether", "Tether Gun", Gear,
		"Fires a weighted net on a braided line. It is the only reliable way to bring something home alive, and the only item researchers ask for by name.",
		[]Fact{{"Reach", "Short"}, {"Charges", "2"}, {"Effect", "Holds target"}}},
	{"chime", "Chime Charge", Gear,
		"A thrown canister that rings at a pitch nobody can hear. Glass cracks, dogs complain, and anything listening for the squad loses it for a few seconds.",
		[]Fact{{"Reach", "Thrown"}, {"Charges", "1"}, {"Effect", "Deafens"}}},
	{"duskweave", "Duskweave Vest", Armor,
		"Layered fabric that drinks light. It will stop a shard or a claw once. Its real value is that sentries tend to look straight past it.",
		[]Fact{{"Protection", "Light"}, {"Stealth", "Good"}, {"Weight", "Light"}}},
	{"bulwark", "Bulwark Rig", Armor,
		"A powered frame carrying ceramic plates. The wearer walks through doors instead of opening them, and everyone for a street around knows it.",
		[]Fact{{"Protection", "Heavy"}, {"Stealth", "None"}, {"Weight", "Very heavy"}}},
	{"lamp", "Lantern Hood", Armor,
		"A sealed hood with a ring of filtered lamps and its own air. Built after the first squad came back coughing up silver dust.",
		[]Fact{{"Protection", "Breathing"}, {"Light", "Wide"}, {"Air", "40 minutes"}}},
	{"nightjar", "Nightjar", Craft,
		"A single-seat interceptor with swept wings and almost no heat signature. Fast to the contact, short on patience once it gets there.",
		[]Fact{{"Role", "Interceptor"}, {"Crew", "1"}, {"Range", "Medium"}}},
	{"packmule", "Packmule", Craft,
		"A twin-rotor lifter that puts a squad down in a field and waits with the engines warm. Nobody calls it graceful.",
		[]Fact{{"Role", "Transport"}, {"Crew", "2 plus 8"}, {"Range", "Long"}}},
	{"lookout", "Lookout Kite", Craft,
		"An unmanned glider that circles for two days on sunlight and listens. It finds most contacts first and cannot do anything about them.",
		[]Fact{{"Role", "Observer"}, {"Crew", "None"}, {"Range", "Very long"}}},
	{"tallow", "Tallow", Visitors,
		"Tall, soft and pale, it sags when it stands still. Cuts close over in seconds. Heat does not close over.",
		[]Fact{{"Threat", "Moderate"}, {"Speed", "Slow"}, {"Weakness", "Fire"}}},
	{"hush", "Hush", Visitors,
		"A drifting veil with a cluster of dim eyes. Sound stops near it, including the radio. Squads notice it by what they can no longer hear.",
		[]Fact{{"Threat", "High"}, {"Speed", "Drifting"}, {"Weakness", "Electricity"}}},
	{"glasswing", "Glasswing", Visitors,
		"A dog-sized flyer with clear, veined wings. One is a nuisance. They are never one.",
		[]Fact{{"Threat", "Low alone"}, {"Speed", "Very fast"}, {"Weakness", "Nets"}}},
	{"cairn", "Cairn", Visitors,
		"A walking stack of dark stones held apart by a red glow. It ignores almost everything until something touches the glow.",
		[]Fact{{"Threat", "Severe"}, {"Speed", "Slow"}, {"Weakness", "The core"}}},
}
