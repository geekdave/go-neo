package main

import (
	"time"

	neo "github.com/geekdave/go-neo"
)

func main() {
	neo.Run(
		neo.WithDuration(10*time.Second),
		neo.WithColor(neo.ColorGreen),
		neo.WithDensity(0.7),
		neo.WithSpeedRange(1, 4),
		neo.WithFlicker(8),
	)
}
