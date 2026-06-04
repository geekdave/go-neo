# go-neo

A Matrix-style digital rain animation for your terminal, written in Go.

```
ｦｿﾊ ｶ ﾋ  ｧｶ ｯｱ  ｹ  ﾂﾋ ｳ  ｸ
ﾒ ｴｺ ﾉ  ｩｷ ﾄ  ｬ  ｼﾒ ﾐ  ｵ  ﾗ
 ｻﾈ ﾁ  ｮｽ ｾ  ｭ  ｺﾅ ｯ  ｶ  ﾙ
ﾄ ｲﾀ ｿ  ｫｸ ｺ  ｪ  ｸﾆ ｿ  ｵ  ﾚ
```

**Zero required configuration.** Drop it in and it works. Every aspect is tunable if you want.

---

## Table of contents

- [Run it locally](#run-it-locally)
- [Use it in your own Go program](#use-it-in-your-own-go-program)
- [All options](#all-options)
- [Color presets](#color-presets)
- [Character set presets](#character-set-presets)
- [Advanced usage](#advanced-usage)
- [Requirements](#requirements)

---

## Run it locally

**Prerequisites:** [Go 1.21+](https://go.dev/dl/) installed.

```bash
git clone https://github.com/geekdave/go-neo.git
cd go-neo
```

Four demos are included:

| Command | What it shows | Duration |
|---|---|---|
| `go run ./cmd/demo` | Classic green rain — the default look | 10 s |
| `go run ./cmd/demo-amber` | Warm amber, sparse columns, slow fall | 10 s |
| `go run ./cmd/demo-binary` | Fast binary (`0`/`1`) rain with heavy flicker | 10 s |
| `go run ./cmd/demo-tour` | **Full feature tour** — 5 segments × 3 s each | 15 s |

The tour cycles through: classic green → sparse amber → fast binary → dense braille cyan → slow red alphabet.

All demos exit cleanly on Ctrl+C.

---

## Use it in your own Go program

### 1. Add the dependency

```bash
go get github.com/geekdave/go-neo
```

### 2. Minimal usage — runs until Ctrl+C

```go
package main

import neo "github.com/geekdave/go-neo"

func main() {
    neo.Run()
}
```

### 3. Run for a fixed duration

```go
neo.Run(neo.WithDuration(10 * time.Second))
```

### 4. Use a context (e.g. to stop from another goroutine)

```go
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

neo.RunContext(ctx)
```

### 5. Pre-configure a reusable runner

```go
r := neo.New(
    neo.WithColor(neo.ColorCyan),
    neo.WithTickInterval(40 * time.Millisecond),
)

r.Run()          // blocking
r.RunContext(ctx) // blocking, context-aware
```

---

## All options

Pass any of these to `neo.Run(...)`, `neo.RunContext(ctx, ...)`, or `neo.New(...)`.

| Option | Default | Description |
|---|---|---|
| `WithDuration(d)` | `0` (infinite) | Stop automatically after this duration. |
| `WithTickInterval(d)` | `60ms` | How often the animation advances one frame. Lower = faster rain. |
| `WithColor(c)` | `ColorGreen` | Apply a built-in color preset (see below). |
| `WithHeadColor(ansi)` | `"\033[1;97m"` | Raw ANSI sequence for the leading-edge character. |
| `WithTrailColor(ansi)` | `"\033[0;32m"` | ANSI sequence for the bright trail rows (2 rows behind head). |
| `WithDimColor(ansi)` | `"\033[2;32m"` | ANSI sequence for the dim tail rows. |
| `WithCharset(cs)` | `CharsetKatakana` | Use a built-in character set (see below). |
| `WithCustomCharset(s)` | — | Use your own string of characters. Takes precedence over `WithCharset`. |
| `WithDensity(f)` | `1.0` | Fraction of columns that have an active stream (`0.0`–`1.0`). Try `0.6` for a sparse look. |
| `WithSpeedRange(min, max)` | `1, 3` | Each stream picks a random speed in `[min, max]` ticks-per-step. Higher = slower. |
| `WithLengthRange(min, max)` | auto (¼h–¾h) | Trail length range in rows. Defaults are derived from terminal height. |
| `WithFlicker(n)` | `12` | 1-in-N chance a trail character re-randomizes each tick. Lower = more flicker. Try `4` for heavy flicker. |
| `WithSeed(s)` | random | Fix the random seed for a reproducible animation. |
| `WithWriter(w)` | `os.Stdout` | Send ANSI output to any `io.Writer` (useful for tests or piping). |
| `WithSize(w, h)` | auto-detect | Override terminal size. Falls back to `80×24` if detection fails and this is not set. |

---

## Color presets

```go
neo.WithColor(neo.ColorGreen)  // classic  — bright white head, green trail  (default)
neo.WithColor(neo.ColorAmber)  // warm     — bright yellow head, amber trail
neo.WithColor(neo.ColorBlue)   // cool     — bright white head, blue trail
neo.WithColor(neo.ColorRed)    // alert    — bright white head, red trail
neo.WithColor(neo.ColorCyan)   // ice      — bright white head, cyan trail
neo.WithColor(neo.ColorWhite)  // ghost    — all white, dim white trail
```

Individual color overrides (`WithHeadColor`, `WithTrailColor`, `WithDimColor`) take precedence when specified **after** a preset:

```go
neo.Run(
    neo.WithColor(neo.ColorBlue),       // set all three blue
    neo.WithHeadColor("\033[1;35m"),    // override just the head to magenta
)
```

---

## Character set presets

```go
neo.WithCharset(neo.CharsetKatakana) // halfwidth katakana + digits  (default, authentic look)
neo.WithCharset(neo.CharsetASCII)    // printable ASCII 0x21–0x7E
neo.WithCharset(neo.CharsetBinary)   // '0' and '1' only
neo.WithCharset(neo.CharsetHex)      // '0'–'9' and 'A'–'F'
neo.WithCharset(neo.CharsetBraille)  // Unicode braille block — dense, alien look
```

Or supply your own:

```go
neo.WithCustomCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
```

---

## Advanced usage

### Amber rain with sparse columns

```go
neo.Run(
    neo.WithColor(neo.ColorAmber),
    neo.WithDensity(0.5),
    neo.WithDuration(10*time.Second),
)
```

### Binary rain, fast, heavy flicker

```go
neo.Run(
    neo.WithCharset(neo.CharsetBinary),
    neo.WithColor(neo.ColorWhite),
    neo.WithTickInterval(30*time.Millisecond),
    neo.WithFlicker(3),
    neo.WithDuration(10*time.Second),
)
```

### Slow dramatic fall

```go
neo.Run(
    neo.WithColor(neo.ColorRed),
    neo.WithSpeedRange(4, 8),
    neo.WithLengthRange(5, 10),
    neo.WithDuration(15*time.Second),
)
```

### Deterministic / reproducible

```go
neo.Run(
    neo.WithSeed(42),
    neo.WithDuration(5*time.Second),
)
```

### Capture output (e.g. for testing)

```go
var buf bytes.Buffer
neo.Run(
    neo.WithWriter(&buf),
    neo.WithSize(80, 24),
    neo.WithDuration(100*time.Millisecond),
)
// buf now contains raw ANSI output
```

---

## Project layout

```
go-neo/
├── neo.go              public API, options, Runner
├── rain.go             stream state machine + ANSI render loop
├── color.go            color presets and ANSI helpers
├── charset.go          character set presets
├── neo_test.go         unit + integration tests
├── example_test.go     runnable examples (appear on pkg.go.dev)
└── cmd/
    ├── demo/           classic green rain
    ├── demo-amber/     sparse warm amber rain
    ├── demo-binary/    fast binary rain with heavy flicker
    └── demo-tour/      5-segment feature tour (15 s)
```

Run the examples through the test tool (they compile and are verified, but don't execute during `go test` since there's no expected output to check):

```bash
go test ./...
```

---

## Requirements

- Go 1.21 or newer
- A terminal that supports ANSI escape codes (any modern terminal on macOS, Linux, or Windows Terminal)
- Single external dependency: [`golang.org/x/term`](https://pkg.go.dev/golang.org/x/term) (terminal size detection)
