// Package alias provides unprefixed names for shuf command flags.
//
//	import shuf "github.com/gloo-foo/cmd-shuf/alias"
//	shuf.Shuf(shuf.Count(3), shuf.Seed(42))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-shuf"
)

// Option is one setting of [Shuf].
type Option = command.Option

// Shuf outputs lines in a random order; see the command package for the flags.
func Shuf(options ...Option) gloo.Command[[]byte, []byte] { return command.Shuf(options...) }

// Count is the maximum number of output lines (-n flag).
type Count = command.ShufCount

// Seed selects one fixed random order (--seed flag).
type Seed = command.ShufSeed

// Range shuffles the integers from low through high (-i flag).
func Range(low, high command.ShufBound) Option { return command.ShufRange(low, high) }

// Echo shuffles the given lines (-e flag).
func Echo(lines ...command.ShufLine) Option { return command.ShufEcho(lines...) }
