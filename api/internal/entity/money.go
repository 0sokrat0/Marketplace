package entity

import "math"

const _cents = 100

func Round2(v float64) float64 { return math.Round(v*_cents) / _cents }
