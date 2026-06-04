package main

import (
	"time"

	neo "github.com/geekdave/go-neo"
)

// Warm amber rain with sparse columns and a slow, deliberate fall.
func main() {
	neo.Run(
		neo.WithDuration(10*time.Second),
		neo.WithColor(neo.ColorAmber),
		neo.WithDensity(0.45),
		neo.WithSpeedRange(2, 5),
		neo.WithLengthRange(6, 14),
		neo.WithFlicker(20),
	)
}
