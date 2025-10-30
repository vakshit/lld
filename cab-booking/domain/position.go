package domain

import "math"

type Location struct {
	latitude  float64
	longitude float64
}

func NewLocation(latitude, longitude float64) *Location {
	return &Location{latitude, longitude}
}

func (p *Location) Distance(pos *Location) float64 {
	return math.Sqrt(math.Pow(p.latitude-pos.latitude, 2) + math.Pow(p.longitude-pos.longitude, 2))
}

func Distance(p1, p2 *Location) float64 {
	return math.Sqrt(math.Pow(p1.latitude-p2.latitude, 2) + math.Pow(p1.longitude-p2.longitude, 2))
}
