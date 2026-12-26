package command

import (
	"math/bits"
	"math/rand/v2"
	"slices"
	"strconv"

	gloo "github.com/gloo-foo/framework"
)

// Option is one setting of [Shuf]. The options are [ShufCount], [ShufSeed],
// [ShufRange] and [ShufEcho].
type Option = gloo.Option[Settings]

// ShufCount is the maximum number of output lines (-n). Default: all lines.
type ShufCount int

// ShufSeed selects one fixed random order (--seed).
type ShufSeed int64

// ShufBound is one end of a [ShufRange].
type ShufBound int

// ShufLine is one line of [ShufEcho].
type ShufLine string

// ShufRange shuffles the integers from low through high, and not the input (-i).
func ShufRange(low, high ShufBound) Option { return integers{low: low, high: high} }

// ShufEcho shuffles the given lines, and not the input (-e).
func ShufEcho(lines ...ShufLine) Option { return echo(slices.Clone(lines)) }

// Settings is what the options of one [Shuf] call select.
type Settings struct {
	own    lines
	random func() random
	count  ShufCount
}

// lines are the lines that an option gives in place of the input.
type lines interface {
	// size returns the number of lines. It is negative for a wrong range.
	size() int
	// line returns the line at index i.
	line(i int) []byte
}

// integers is the option of a [ShufRange].
type integers struct{ low, high ShufBound }

func (v integers) size() int         { return int(v.high) - int(v.low) + 1 }
func (v integers) line(i int) []byte { return strconv.AppendInt(nil, int64(v.low)+int64(i), 10) }

// echo is the option of a [ShufEcho].
type echo []ShufLine

func (v echo) size() int         { return len(v) }
func (v echo) line(i int) []byte { return []byte(v[i]) }

// random returns a random integer from 0 through n-1, as [rand.IntN] does.
type random func(n int) int

// Configure sets the maximum number of output lines.
func (v ShufCount) Configure(s Settings) Settings { s.count = v; return s }

// Configure starts each run with the same seed.
func (v ShufSeed) Configure(s Settings) Settings {
	s.random = func() random {
		source := rand.NewPCG(uint64(v), 0)
		return func(n int) int {
			high, _ := bits.Mul64(source.Uint64(), uint64(n))
			return int(high)
		}
	}
	return s
}

// Configure replaces the input with integers.
func (v integers) Configure(s Settings) Settings { s.own = v; return s }

// Configure replaces the input with lines.
func (v echo) Configure(s Settings) Settings { s.own = v; return s }
