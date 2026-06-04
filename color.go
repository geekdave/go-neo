package neo

import "fmt"

// Color selects a built-in color preset.
type Color int

const (
	ColorGreen Color = iota // classic — bright white head, green trail
	ColorAmber              // warm — bright yellow head, dark yellow trail
	ColorBlue               // cool — bright white head, blue trail
	ColorRed                // alert — bright white head, red trail
	ColorCyan               // ice — bright white head, cyan trail
	ColorWhite              // ghost — all white, dim white trail
)

type colorPreset struct {
	head  string
	trail string
	dim   string
}

var colorPresets = map[Color]colorPreset{
	ColorGreen: {"\033[1;97m", "\033[0;32m", "\033[2;32m"},
	ColorAmber: {"\033[1;33m", "\033[0;33m", "\033[2;33m"},
	ColorBlue:  {"\033[1;97m", "\033[0;34m", "\033[2;34m"},
	ColorRed:   {"\033[1;97m", "\033[0;31m", "\033[2;31m"},
	ColorCyan:  {"\033[1;97m", "\033[0;36m", "\033[2;36m"},
	ColorWhite: {"\033[1;97m", "\033[0;37m", "\033[2;37m"},
}

const (
	ansiHideCursor  = "\033[?25l"
	ansiShowCursor  = "\033[?25h"
	ansiClearScreen = "\033[2J\033[H"
	ansiReset       = "\033[0m"
)

func cursorPos(row, col int) string {
	// ANSI cursor position is 1-indexed
	return fmt.Sprintf("\033[%d;%dH", row, col)
}
