// Package geo holds the strategic map model: game clock, sun position and
// Earth geometry. It has no rendering dependencies.
package geo

import "time"

// Speed is a time compression step.
type Speed struct {
	Label string
	Rate  time.Duration // game time per real second
}

// Speeds lists the steps from paused to fastest.
var Speeds = []Speed{
	{"Pause", 0},
	{"5 s", 5 * time.Second},
	{"1 min", time.Minute},
	{"5 min", 5 * time.Minute},
	{"30 min", 30 * time.Minute},
	{"1 h", time.Hour},
	{"1 day", 24 * time.Hour},
}

// Clock is the campaign calendar.
type Clock struct {
	now    time.Time
	speed  int
	resume int
}

// NewClock starts a campaign at one game minute per second.
func NewClock() *Clock {
	return &Clock{now: time.Date(2031, time.March, 1, 12, 0, 0, 0, time.UTC), speed: 2, resume: 2}
}

func (c *Clock) Now() time.Time { return c.now }
func (c *Clock) Speed() int     { return c.speed }

// SetSpeed selects an index of Speeds. Out of range values are ignored.
func (c *Clock) SetSpeed(i int) {
	if i < 0 || i >= len(Speeds) {
		return
	}
	c.speed = i
	if i > 0 {
		c.resume = i
	}
}

// TogglePause pauses, or returns to the speed used before pausing.
func (c *Clock) TogglePause() {
	if c.speed == 0 {
		c.speed = c.resume
		return
	}
	c.speed = 0
}

// Advance moves the calendar by dt real seconds.
func (c *Clock) Advance(dt float64) {
	c.now = c.now.Add(time.Duration(dt * float64(Speeds[c.speed].Rate)))
}
