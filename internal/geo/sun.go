package geo

import (
	"math"
	"time"
)

const axialTilt = 23.44

// Subsolar returns the latitude and longitude, in degrees, where the sun is
// overhead at t. It ignores the equation of time (at most about 4 degrees).
func Subsolar(t time.Time) (lat, lon float64) {
	t = t.UTC()
	hours := float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600
	day := float64(t.YearDay()-1) + hours/24
	lat = -axialTilt * math.Cos(2*math.Pi*(day+10)/365.25)
	lon = -15 * (hours - 12)
	return lat, lon
}

// Vector converts degrees to a unit vector: +Y is north, +Z is longitude 0,
// +X is longitude 90 east.
func Vector(lat, lon float64) [3]float64 {
	la, lo := lat*math.Pi/180, lon*math.Pi/180
	return [3]float64{math.Cos(la) * math.Sin(lo), math.Sin(la), math.Cos(la) * math.Cos(lo)}
}
