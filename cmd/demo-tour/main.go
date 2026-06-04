package main

import (
	"time"

	neo "github.com/geekdave/go-neo"
)

// A 15-second tour of go-neo's features, 3 seconds per segment.
func main() {
	const seg = 3 * time.Second

	// 1. Classic — the original Matrix look
	neo.Run(
		neo.WithDuration(seg),
		neo.WithColor(neo.ColorGreen),
	)

	// 2. Amber — warm, sparse, unhurried
	neo.Run(
		neo.WithDuration(seg),
		neo.WithColor(neo.ColorAmber),
		neo.WithDensity(0.45),
		neo.WithSpeedRange(2, 5),
		neo.WithFlicker(20),
	)

	// 3. Binary — fast, flickery, raw
	neo.Run(
		neo.WithDuration(seg),
		neo.WithCharset(neo.CharsetBinary),
		neo.WithColor(neo.ColorWhite),
		neo.WithTickInterval(25*time.Millisecond),
		neo.WithSpeedRange(1, 2),
		neo.WithFlicker(3),
	)

	// 4. Braille cyan — dense alien texture
	neo.Run(
		neo.WithDuration(seg),
		neo.WithCharset(neo.CharsetBraille),
		neo.WithColor(neo.ColorCyan),
		neo.WithDensity(0.6),
		neo.WithSpeedRange(1, 3),
	)

	// 5. Custom alphabet — red, slow, dramatic
	neo.Run(
		neo.WithDuration(seg),
		neo.WithCustomCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		neo.WithColor(neo.ColorRed),
		neo.WithSpeedRange(3, 6),
		neo.WithLengthRange(4, 10),
		neo.WithFlicker(4),
	)
}
