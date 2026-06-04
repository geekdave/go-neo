package neo

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"time"
)

type stream struct {
	head   int    // current row of the leading character (1-indexed, may be <=0 while off-screen)
	length int    // number of rows in the trail
	speed  int    // ticks per step (higher = slower)
	tick   int    // current tick counter
	cells  []rune // per-row character buffer, indexed mod len
}

func newStream(rng *rand.Rand, height, speedMin, speedMax, lengthMin, lengthMax int, runes []rune) stream {
	length := lengthMin + rng.Intn(lengthMax-lengthMin+1)
	speed := speedMin
	if speedMax > speedMin {
		speed += rng.Intn(speedMax - speedMin + 1)
	}
	head := -(rng.Intn(height) + 1) // staggered start above screen
	cellCount := height + length + 4
	cells := make([]rune, cellCount)
	for i := range cells {
		cells[i] = runes[rng.Intn(len(runes))]
	}
	return stream{head: head, length: length, speed: speed, cells: cells}
}

func (s *stream) reset(rng *rand.Rand, height, speedMin, speedMax, lengthMin, lengthMax int, runes []rune) {
	s.length = lengthMin + rng.Intn(lengthMax-lengthMin+1)
	s.speed = speedMin
	if speedMax > speedMin {
		s.speed += rng.Intn(speedMax - speedMin + 1)
	}
	s.head = -(rng.Intn(height) + 1)
	s.tick = 0
	needed := height + s.length + 4
	if len(s.cells) < needed {
		s.cells = make([]rune, needed)
	}
	for i := range s.cells {
		s.cells[i] = runes[rng.Intn(len(runes))]
	}
}

func runRain(ctx context.Context, cfg *config, rng *rand.Rand, width, height int) {
	lengthMin, lengthMax := cfg.lengthMin, cfg.lengthMax
	if lengthMin == 0 && lengthMax == 0 {
		lengthMin = height / 4
		if lengthMin < 2 {
			lengthMin = 2
		}
		lengthMax = (height * 3) / 4
		if lengthMax < lengthMin {
			lengthMax = lengthMin
		}
	}

	streams := make([]stream, width)
	colActive := make([]bool, width)
	for col := 0; col < width; col++ {
		if rng.Float64() < cfg.density {
			colActive[col] = true
			streams[col] = newStream(rng, height, cfg.speedMin, cfg.speedMax, lengthMin, lengthMax, cfg.runes)
		}
	}

	out := cfg.writer
	fmt.Fprint(out, ansiHideCursor)
	fmt.Fprint(out, ansiClearScreen)

	defer func() {
		fmt.Fprint(out, ansiClearScreen)
		fmt.Fprint(out, ansiShowCursor)
		fmt.Fprint(out, ansiReset)
	}()

	var sigCh chan os.Signal
	if out == os.Stdout {
		sigCh = make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt)
		defer signal.Stop(sigCh)
	}

	var timeoutCh <-chan time.Time
	if cfg.duration > 0 {
		timer := time.NewTimer(cfg.duration)
		defer timer.Stop()
		timeoutCh = timer.C
	}

	ticker := time.NewTicker(cfg.tickInterval)
	defer ticker.Stop()

	var buf strings.Builder

	for {
		select {
		case <-ctx.Done():
			return
		case <-timeoutCh:
			return
		case <-sigCh:
			return
		case <-ticker.C:
			buf.Reset()
			for col := 0; col < width; col++ {
				if !colActive[col] {
					continue
				}
				s := &streams[col]
				s.tick++
				if s.tick < s.speed {
					// flicker trail chars without advancing head
					if cfg.flicker > 0 {
						tail := s.head - s.length
						for row := tail + 1; row < s.head; row++ {
							if row < 1 || row > height {
								continue
							}
							if rng.Intn(cfg.flicker) == 0 {
								ch := cfg.runes[rng.Intn(len(cfg.runes))]
								s.cells[row%len(s.cells)] = ch
								distFromHead := s.head - row
								color := cfg.dimColor
								if distFromHead <= 2 {
									color = cfg.trailColor
								}
								buf.WriteString(cursorPos(row, col+1))
								buf.WriteString(color)
								buf.WriteRune(ch)
							}
						}
					}
					continue
				}
				s.tick = 0

				tail := s.head - s.length

				// erase old tail cell
				if tail >= 1 && tail <= height {
					buf.WriteString(cursorPos(tail, col+1))
					buf.WriteString(ansiReset)
					buf.WriteRune(' ')
				}

				// redraw trail
				for row := tail + 1; row < s.head; row++ {
					if row < 1 || row > height {
						continue
					}
					distFromHead := s.head - row
					color := cfg.dimColor
					if distFromHead <= 2 {
						color = cfg.trailColor
					}
					// flicker
					if cfg.flicker > 0 && rng.Intn(cfg.flicker) == 0 {
						s.cells[row%len(s.cells)] = cfg.runes[rng.Intn(len(cfg.runes))]
					}
					buf.WriteString(cursorPos(row, col+1))
					buf.WriteString(color)
					buf.WriteRune(s.cells[row%len(s.cells)])
				}

				// advance head then draw it
				s.head++
				if s.head >= 1 && s.head <= height {
					ch := cfg.runes[rng.Intn(len(cfg.runes))]
					s.cells[s.head%len(s.cells)] = ch
					buf.WriteString(cursorPos(s.head, col+1))
					buf.WriteString(cfg.headColor)
					buf.WriteRune(ch)
				}

				// reset when tail has fully scrolled past bottom
				if tail > height {
					streams[col].reset(rng, height, cfg.speedMin, cfg.speedMax, lengthMin, lengthMax, cfg.runes)
				}
			}
			buf.WriteString(ansiReset)
			buf.WriteString(cursorPos(height+1, 1))
			fmt.Fprint(out, buf.String())
		}
	}
}
