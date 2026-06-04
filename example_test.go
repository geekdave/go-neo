package neo_test

import (
	"io"
	"time"

	neo "github.com/geekdave/go-neo"
)

func Example_default() {
	neo.Run(
		neo.WithDuration(3*time.Second),
		neo.WithWriter(io.Discard),
	)
}

func Example_amber() {
	neo.Run(
		neo.WithDuration(5*time.Second),
		neo.WithColor(neo.ColorAmber),
		neo.WithDensity(0.6),
		neo.WithWriter(io.Discard),
	)
}

func Example_binary() {
	neo.Run(
		neo.WithDuration(5*time.Second),
		neo.WithCharset(neo.CharsetBinary),
		neo.WithColor(neo.ColorWhite),
		neo.WithTickInterval(40*time.Millisecond),
		neo.WithWriter(io.Discard),
	)
}

func Example_custom() {
	neo.Run(
		neo.WithDuration(8*time.Second),
		neo.WithCustomCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		neo.WithColor(neo.ColorRed),
		neo.WithSpeedRange(2, 5),
		neo.WithFlicker(4),
		neo.WithWriter(io.Discard),
	)
}
