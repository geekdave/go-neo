package neo

import (
	"context"
	"io"
	"math/rand"
	"os"
	"time"

	"golang.org/x/term"
)

type config struct {
	duration     time.Duration
	tickInterval time.Duration
	headColor    string
	trailColor   string
	dimColor     string
	runes        []rune
	density      float64
	speedMin     int
	speedMax     int
	lengthMin    int
	lengthMax    int
	flicker      int
	seed         int64
	seeded       bool
	writer       io.Writer
	width        int
	height       int
}

func defaults() *config {
	return &config{
		duration:     0,
		tickInterval: 60 * time.Millisecond,
		headColor:    "\033[1;97m",
		trailColor:   "\033[0;32m",
		dimColor:     "\033[2;32m",
		runes:        []rune(katakanaGlyphs),
		density:      1.0,
		speedMin:     1,
		speedMax:     3,
		flicker:      12,
		writer:       os.Stdout,
	}
}

// Option is a functional option applied via New or Run.
type Option func(*config)

// WithDuration stops the animation after d. Zero means run until cancelled.
func WithDuration(d time.Duration) Option {
	return func(c *config) { c.duration = d }
}

// WithTickInterval sets how often the animation advances one step.
func WithTickInterval(d time.Duration) Option {
	return func(c *config) { c.tickInterval = d }
}

// WithColor applies a built-in color preset.
func WithColor(color Color) Option {
	return func(c *config) {
		if p, ok := colorPresets[color]; ok {
			c.headColor = p.head
			c.trailColor = p.trail
			c.dimColor = p.dim
		}
	}
}

// WithHeadColor sets the ANSI sequence for the leading-edge character.
func WithHeadColor(ansi string) Option {
	return func(c *config) { c.headColor = ansi }
}

// WithTrailColor sets the ANSI sequence for the bright trail portion.
func WithTrailColor(ansi string) Option {
	return func(c *config) { c.trailColor = ansi }
}

// WithDimColor sets the ANSI sequence for the dim trail portion.
func WithDimColor(ansi string) Option {
	return func(c *config) { c.dimColor = ansi }
}

// WithCharset selects a built-in rune set.
func WithCharset(cs Charset) Option {
	return func(c *config) { c.runes = charsetRunes(cs) }
}

// WithCustomCharset overrides the rune set with a caller-supplied string.
func WithCustomCharset(runes string) Option {
	return func(c *config) { c.runes = []rune(runes) }
}

// WithDensity sets the fraction of columns that carry an active stream (0.0–1.0).
func WithDensity(f float64) Option {
	return func(c *config) { c.density = f }
}

// WithSpeedRange sets the per-stream speed range in ticks-per-step.
func WithSpeedRange(min, max int) Option {
	return func(c *config) {
		c.speedMin = min
		c.speedMax = max
	}
}

// WithLengthRange sets the trail length range in rows.
func WithLengthRange(min, max int) Option {
	return func(c *config) {
		c.lengthMin = min
		c.lengthMax = max
	}
}

// WithFlicker sets the 1-in-N chance each trail character re-randomizes per tick.
func WithFlicker(n int) Option {
	return func(c *config) { c.flicker = n }
}

// WithSeed fixes the random seed for a deterministic animation.
func WithSeed(s int64) Option {
	return func(c *config) {
		c.seed = s
		c.seeded = true
	}
}

// WithWriter redirects ANSI output (useful for testing or piping).
func WithWriter(w io.Writer) Option {
	return func(c *config) { c.writer = w }
}

// WithSize overrides terminal size detection.
func WithSize(width, height int) Option {
	return func(c *config) {
		c.width = width
		c.height = height
	}
}

// Runner holds a pre-configured animation runner.
type Runner struct{ cfg *config }

// New returns a Runner with the given options applied.
func New(opts ...Option) *Runner {
	cfg := defaults()
	for _, o := range opts {
		o(cfg)
	}
	return &Runner{cfg: cfg}
}

// Run starts the animation and blocks until it finishes.
func Run(opts ...Option) { New(opts...).Run() }

// RunContext starts the animation with context and blocks until it finishes.
func RunContext(ctx context.Context, opts ...Option) { New(opts...).RunContext(ctx) }

// Run starts the animation and blocks until it finishes.
func (r *Runner) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.RunContext(ctx)
}

// RunContext starts the animation with context and blocks until it finishes.
func (r *Runner) RunContext(ctx context.Context) {
	cfg := r.cfg

	var seed int64
	if cfg.seeded {
		seed = cfg.seed
	} else {
		seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(seed))

	w, h := cfg.width, cfg.height
	if w == 0 || h == 0 {
		tw, th, err := term.GetSize(int(os.Stdout.Fd()))
		if err == nil && tw > 0 && th > 0 {
			w, h = tw, th
		} else {
			w, h = 80, 24
		}
	}

	runRain(ctx, cfg, rng, w, h)
}
