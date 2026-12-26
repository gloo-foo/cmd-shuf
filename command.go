// Package command provides shuf, which puts lines in a random order.
package command

import (
	"context"
	"math"
	"math/rand/v2"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

const (
	// ErrCount is the error of a run whose ShufCount is negative.
	ErrCount gloo.Error = "shuf: the count is negative"
	// ErrRange is the error of a run whose ShufRange ends before it starts.
	ErrRange gloo.Error = "shuf: invalid range"
)

// Shuf outputs lines in a random order, as GNU shuf does.
//
//   - F1: Each line of the input is output once.
//   - F2: ShufCount(n) outputs a maximum of n lines. ShufCount(0) outputs nothing
//     and does not read the input. A negative count fails with ErrCount.
//   - F3: ShufRange(low, high) shuffles these integers, and does not read the
//     input. It uses memory only for the output lines. A range with high = low-1
//     is empty, and a lower high fails with ErrRange.
//   - F4: ShufEcho shuffles its arguments, and does not read the input.
//   - F5: The last of ShufRange and ShufEcho counts.
//   - F6: ShufSeed gives the same order in each run. The order differs from the
//     order of GNU shuf.
func Shuf(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{
		random: func() random { return rand.IntN }, count: math.MaxInt,
	}, options...)
	switch {
	case s.count < 0:
		return patterns.Fail[[]byte](ErrCount.With(nil, "count", int(s.count)))
	case s.count == 0:
		return patterns.Take[[]byte](0)
	case s.own == nil:
		return patterns.Accumulate(func(input [][]byte) ([][]byte, error) {
			out := make([][]byte, 0, min(len(input), int(s.count)))
			s.pick(len(input), func(i int) bool { out = append(out, input[i]); return true })
			return out, nil
		})
	case s.own.size() < 0:
		return patterns.Fail[[]byte](ErrRange.With(nil, "size", s.own.size()))
	}
	return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, in gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		return gloo.GenerateFrom(ctx, in, func(_ context.Context, send func([]byte) bool, _ func(error)) {
			s.pick(s.own.size(), func(i int) bool { return send(s.own.line(i)) })
		})
	})
}

// pick calls yield with different random indexes below size, until it has count
// of them, or all, or until yield returns false. It is the Fisher-Yates shuffle
// of the indexes. The map moved holds only the indexes that changed their place.
func (s Settings) pick(size int, yield func(i int) bool) {
	next := s.random()
	moved := map[int]int{}
	at := func(place int) int {
		if index, isMoved := moved[place]; isMoved {
			return index
		}
		return place
	}
	for place := range min(size, int(s.count)) {
		other := place + next(size-place)
		index := at(other)
		moved[other] = at(place)
		if !yield(index) {
			return
		}
	}
}
