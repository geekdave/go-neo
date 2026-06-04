package main

import (
	"time"

	neo "github.com/geekdave/go-neo"
)

// Fast binary rain with heavy flicker — looks like raw memory traffic.
func main() {
	neo.Run(
		neo.WithDuration(10*time.Second),
		neo.WithCharset(neo.CharsetBinary),
		neo.WithColor(neo.ColorWhite),
		neo.WithTickInterval(25*time.Millisecond),
		neo.WithSpeedRange(1, 2),
		neo.WithFlicker(3),
		neo.WithDensity(0.85),
	)
}
