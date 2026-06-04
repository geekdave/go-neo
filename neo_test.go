package neo

import (
	"bytes"
	"context"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// --- charset tests ---

func TestCharsetRunesKatakana(t *testing.T) {
	rs := charsetRunes(CharsetKatakana)
	if len(rs) == 0 {
		t.Fatal("katakana charset is empty")
	}
	// should contain digits
	found := false
	for _, r := range rs {
		if r == '0' {
			found = true
			break
		}
	}
	if !found {
		t.Error("katakana charset missing digit '0'")
	}
}

func TestCharsetRunesASCII(t *testing.T) {
	rs := charsetRunes(CharsetASCII)
	if len(rs) != 94 {
		t.Errorf("ASCII charset: want 94 runes, got %d", len(rs))
	}
	if rs[0] != 0x21 || rs[len(rs)-1] != 0x7E {
		t.Error("ASCII charset out of expected range")
	}
}

func TestCharsetRunesBinary(t *testing.T) {
	rs := charsetRunes(CharsetBinary)
	if len(rs) != 2 {
		t.Fatalf("binary charset: want 2 runes, got %d", len(rs))
	}
	if rs[0] != '0' || rs[1] != '1' {
		t.Error("binary charset wrong runes")
	}
}

func TestCharsetRunesHex(t *testing.T) {
	rs := charsetRunes(CharsetHex)
	if len(rs) != 16 {
		t.Errorf("hex charset: want 16 runes, got %d", len(rs))
	}
}

func TestCharsetRunesBraille(t *testing.T) {
	rs := charsetRunes(CharsetBraille)
	if len(rs) != 256 {
		t.Errorf("braille charset: want 256 runes, got %d", len(rs))
	}
	if rs[0] != 0x2800 || rs[255] != 0x28FF {
		t.Error("braille charset out of expected range")
	}
}

// --- color preset tests ---

func TestColorPresetsAllDefined(t *testing.T) {
	colors := []Color{ColorGreen, ColorAmber, ColorBlue, ColorRed, ColorCyan, ColorWhite}
	for _, c := range colors {
		p, ok := colorPresets[c]
		if !ok {
			t.Errorf("colorPresets missing entry for %d", c)
			continue
		}
		if p.head == "" || p.trail == "" || p.dim == "" {
			t.Errorf("colorPreset %d has empty ANSI string", c)
		}
	}
}

// --- defaults tests ---

func TestDefaults(t *testing.T) {
	cfg := defaults()
	if cfg.tickInterval != 60*time.Millisecond {
		t.Errorf("default tickInterval: want 60ms, got %v", cfg.tickInterval)
	}
	if cfg.density != 1.0 {
		t.Errorf("default density: want 1.0, got %v", cfg.density)
	}
	if cfg.speedMin != 1 || cfg.speedMax != 3 {
		t.Errorf("default speedRange: want [1,3], got [%d,%d]", cfg.speedMin, cfg.speedMax)
	}
	if cfg.flicker != 12 {
		t.Errorf("default flicker: want 12, got %d", cfg.flicker)
	}
	if len(cfg.runes) == 0 {
		t.Error("default runes must not be empty")
	}
}

// --- option tests ---

func TestWithDuration(t *testing.T) {
	r := New(WithDuration(5 * time.Second))
	if r.cfg.duration != 5*time.Second {
		t.Errorf("got %v", r.cfg.duration)
	}
}

func TestWithTickInterval(t *testing.T) {
	r := New(WithTickInterval(40 * time.Millisecond))
	if r.cfg.tickInterval != 40*time.Millisecond {
		t.Errorf("got %v", r.cfg.tickInterval)
	}
}

func TestWithColor(t *testing.T) {
	r := New(WithColor(ColorAmber))
	expected := colorPresets[ColorAmber]
	if r.cfg.headColor != expected.head {
		t.Errorf("headColor: want %q, got %q", expected.head, r.cfg.headColor)
	}
	if r.cfg.trailColor != expected.trail {
		t.Errorf("trailColor: want %q, got %q", expected.trail, r.cfg.trailColor)
	}
	if r.cfg.dimColor != expected.dim {
		t.Errorf("dimColor: want %q, got %q", expected.dim, r.cfg.dimColor)
	}
}

func TestWithHeadColorOverridesPreset(t *testing.T) {
	const custom = "\033[1;35m"
	r := New(WithColor(ColorGreen), WithHeadColor(custom))
	if r.cfg.headColor != custom {
		t.Errorf("expected custom head color, got %q", r.cfg.headColor)
	}
	// trail should still be from preset
	if r.cfg.trailColor != colorPresets[ColorGreen].trail {
		t.Error("trail color should remain from preset")
	}
}

func TestWithCharset(t *testing.T) {
	r := New(WithCharset(CharsetBinary))
	if len(r.cfg.runes) != 2 {
		t.Errorf("expected 2 runes, got %d", len(r.cfg.runes))
	}
}

func TestWithCustomCharset(t *testing.T) {
	r := New(WithCustomCharset("XYZ"))
	if len(r.cfg.runes) != 3 {
		t.Errorf("expected 3 runes, got %d", len(r.cfg.runes))
	}
	if r.cfg.runes[0] != 'X' {
		t.Errorf("expected 'X', got %q", r.cfg.runes[0])
	}
}

func TestWithDensity(t *testing.T) {
	r := New(WithDensity(0.5))
	if r.cfg.density != 0.5 {
		t.Errorf("got %v", r.cfg.density)
	}
}

func TestWithSpeedRange(t *testing.T) {
	r := New(WithSpeedRange(2, 5))
	if r.cfg.speedMin != 2 || r.cfg.speedMax != 5 {
		t.Errorf("got [%d,%d]", r.cfg.speedMin, r.cfg.speedMax)
	}
}

func TestWithLengthRange(t *testing.T) {
	r := New(WithLengthRange(5, 15))
	if r.cfg.lengthMin != 5 || r.cfg.lengthMax != 15 {
		t.Errorf("got [%d,%d]", r.cfg.lengthMin, r.cfg.lengthMax)
	}
}

func TestWithFlicker(t *testing.T) {
	r := New(WithFlicker(4))
	if r.cfg.flicker != 4 {
		t.Errorf("got %d", r.cfg.flicker)
	}
}

func TestWithSeed(t *testing.T) {
	r := New(WithSeed(42))
	if !r.cfg.seeded || r.cfg.seed != 42 {
		t.Errorf("seed not applied correctly")
	}
}

func TestWithSize(t *testing.T) {
	r := New(WithSize(120, 40))
	if r.cfg.width != 120 || r.cfg.height != 40 {
		t.Errorf("got %dx%d", r.cfg.width, r.cfg.height)
	}
}

func TestWithWriter(t *testing.T) {
	var buf bytes.Buffer
	r := New(WithWriter(&buf))
	if r.cfg.writer != &buf {
		t.Error("writer not set")
	}
}

// --- integration: deterministic output ---

func TestDeterministicOutput(t *testing.T) {
	var buf1, buf2 bytes.Buffer
	opts := []Option{
		WithSeed(99),
		WithSize(20, 10),
		WithDuration(3 * cfg_tickInterval()),
		WithWriter(&buf1),
		WithTickInterval(1 * time.Millisecond),
	}
	Run(opts...)
	opts2 := []Option{
		WithSeed(99),
		WithSize(20, 10),
		WithDuration(3 * cfg_tickInterval()),
		WithWriter(&buf2),
		WithTickInterval(1 * time.Millisecond),
	}
	Run(opts2...)
	if buf1.String() != buf2.String() {
		t.Error("same seed should produce identical output")
	}
}

func cfg_tickInterval() time.Duration { return 1 * time.Millisecond }

// TestOutputContainsANSI verifies the runner emits ANSI escape codes.
func TestOutputContainsANSI(t *testing.T) {
	var buf bytes.Buffer
	Run(
		WithSeed(1),
		WithSize(10, 5),
		WithDuration(5*time.Millisecond),
		WithTickInterval(1*time.Millisecond),
		WithWriter(&buf),
	)
	out := buf.String()
	if !strings.Contains(out, "\033[") {
		t.Error("output should contain ANSI escape sequences")
	}
}

// TestRunContextCancelStops verifies context cancellation stops the runner.
func TestRunContextCancelStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var buf bytes.Buffer

	done := make(chan struct{})
	go func() {
		defer close(done)
		RunContext(ctx,
			WithSeed(7),
			WithSize(10, 5),
			WithTickInterval(5*time.Millisecond),
			WithWriter(&buf),
		)
	}()

	time.Sleep(15 * time.Millisecond)
	cancel()

	select {
	case <-done:
		// good
	case <-time.After(500 * time.Millisecond):
		t.Fatal("RunContext did not stop after context cancellation")
	}
}

// TestDensityZeroNoOutput verifies density=0 produces no trail characters.
func TestDensityZeroNoActivity(t *testing.T) {
	var buf bytes.Buffer
	Run(
		WithSeed(5),
		WithSize(20, 10),
		WithDensity(0),
		WithDuration(10*time.Millisecond),
		WithTickInterval(1*time.Millisecond),
		WithWriter(&buf),
	)
	out := buf.String()
	// Should have setup/teardown sequences but no cursor-position sequences beyond
	// the initial clear and final reset (no stream rendering at all).
	// Count cursor positioning sequences — initial clear+home counts as 1.
	// With density=0 there are no streams so no per-cell positions are written.
	// We check there's nothing beyond the boilerplate hide/clear/show sequences.
	boilerplate := ansiHideCursor + ansiClearScreen + ansiClearScreen + ansiShowCursor + ansiReset + cursorPos(11, 1)
	remaining := strings.ReplaceAll(out, ansiHideCursor, "")
	remaining = strings.ReplaceAll(remaining, ansiClearScreen, "")
	remaining = strings.ReplaceAll(remaining, ansiShowCursor, "")
	remaining = strings.ReplaceAll(remaining, ansiReset, "")
	remaining = strings.ReplaceAll(remaining, cursorPos(11, 1), "")
	_ = boilerplate
	if strings.Contains(remaining, "\033[") {
		t.Errorf("with density=0 expected no extra ANSI sequences, got extra in: %q", remaining)
	}
}

// TestNewRunnerReuse verifies a Runner can be called Run multiple times.
func TestNewRunnerReuse(t *testing.T) {
	var buf bytes.Buffer
	r := New(
		WithSeed(3),
		WithSize(5, 5),
		WithDuration(5*time.Millisecond),
		WithTickInterval(1*time.Millisecond),
		WithWriter(&buf),
	)
	r.Run()
	first := buf.Len()
	buf.Reset()
	r.Run()
	second := buf.Len()
	if first == 0 || second == 0 {
		t.Error("runner produced no output on one of the runs")
	}
}

// TestStreamNewAndReset verifies stream initialization and reset produce valid state.
func TestStreamNewAndReset(t *testing.T) {
	rng := rand.New(rand.NewSource(0))
	runes := charsetRunes(CharsetBinary)
	s := newStream(rng, 24, 1, 3, 6, 18, runes)
	if s.length < 6 || s.length > 18 {
		t.Errorf("stream length %d out of [6,18]", s.length)
	}
	if s.speed < 1 || s.speed > 3 {
		t.Errorf("stream speed %d out of [1,3]", s.speed)
	}
	if s.head >= 0 {
		t.Errorf("stream should start off-screen, got head=%d", s.head)
	}
	s.reset(rng, 24, 1, 3, 6, 18, runes)
	if s.length < 6 || s.length > 18 {
		t.Errorf("after reset: stream length %d out of [6,18]", s.length)
	}
}
