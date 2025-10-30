package utils

import (
	"math"
	"math/rand"
)

type FloatRoundPrecision int

const (
	FloatRoundPrecisionTwo FloatRoundPrecision = 2
)

func IntBetween(a, b int) int {
	return rand.Intn(b-a+1) + a
}

func RoundFloat(num float64, precision FloatRoundPrecision) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(num*ratio) / ratio
}
