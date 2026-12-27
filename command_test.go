package command_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-shuf"
)

// digits returns the lines 1 through 9.
func digits() []string { return strings.Split("123456789", "") }

// input returns lines as the text of an input.
func input(lines []string) run.Input {
	if len(lines) == 0 {
		return ""
	}
	return run.Input(strings.Join(lines, "\n") + "\n")
}

func TestShuf(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   []string
		of      []string
		options []command.Option
		size    int
	}{
		{name: "F1 each line once", input: []string{"a", "b", "a", "", "c"}, of: []string{"a", "b", "a", "", "c"}, size: 5},
		{name: "F1 no input"},
		{name: "F2 a count", options: []command.Option{command.ShufCount(3)}, input: digits(), of: digits(), size: 3},
		{name: "F2 a large count", options: []command.Option{command.ShufCount(30)}, input: digits(), of: digits(), size: 9},
		{name: "F2 a count of zero", options: []command.Option{command.ShufCount(0)}, input: digits()},
		{name: "F2 a negative count", options: []command.Option{command.ShufCount(-1)}, wantErr: command.ErrCount},
		{name: "F3 a range", options: []command.Option{command.ShufRange(-1, 1)}, input: []string{"x"}, of: []string{"-1", "0", "1"}, size: 3},
		{name: "F3 a range with a count", options: []command.Option{command.ShufRange(1, 9), command.ShufCount(4)}, of: digits(), size: 4},
		{name: "F3 a range of two digits", options: []command.Option{command.ShufRange(9, 11)}, of: []string{"9", "10", "11"}, size: 3},
		{name: "F3 an empty range", options: []command.Option{command.ShufRange(3, 2)}, input: []string{"x"}},
		{name: "F3 a wrong range", options: []command.Option{command.ShufRange(3, 1)}, wantErr: command.ErrRange},
		{name: "F4 arguments", options: []command.Option{command.ShufEcho("a", "b")}, input: []string{"x"}, of: []string{"a", "b"}, size: 2},
		{name: "F4 no arguments", options: []command.Option{command.ShufEcho()}, input: []string{"x"}},
		{name: "F5 the range is last", options: []command.Option{command.ShufEcho("a"), command.ShufRange(7, 7)}, of: []string{"7"}, size: 1},
		{name: "F5 the arguments are last", options: []command.Option{command.ShufRange(7, 7), command.ShufEcho("a")}, of: []string{"a"}, size: 1},
	} {
		for _, seed := range [][]command.Option{nil, {command.ShufSeed(1)}, {command.ShufSeed(-2)}} {
			t.Run(tt.name, func(t *testing.T) {
				lines, err := testable.TestLines(command.Shuf(slices.Concat(tt.options, seed)...), input(tt.input))
				if !errors.Is(err, tt.wantErr) || len(lines) != tt.size || !isPart(lines, tt.of) {
					t.Errorf("got %q, %v, want %d lines of %q, %v", lines, err, tt.size, tt.of, tt.wantErr)
				}
			})
		}
	}
}

// isPart reports whether each line is in all, no more often than all holds it.
func isPart(lines, all []string) bool {
	rest := slices.Clone(all)
	for _, line := range lines {
		i := slices.Index(rest, line)
		if i < 0 {
			return false
		}
		rest = slices.Delete(rest, i, i+1)
	}
	return true
}

func TestShufSeed(t *testing.T) {
	orders := map[string]bool{}
	for seed := range 20 {
		shuffled := command.Shuf(command.ShufSeed(seed), command.ShufRange(1, 50))
		first, err := testable.Test(shuffled, "")
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if again, err := testable.Test(shuffled, ""); err != nil || again != first {
				t.Errorf("F6: seed %d gave %q and %q, %v", seed, first, again, err)
			}
		}
		orders[first] = true
	}
	if len(orders) != 20 {
		t.Errorf("F6: 20 seeds gave %d orders", len(orders))
	}
}

func TestShufReachesEachOrder(t *testing.T) {
	const runs = 6000
	for _, tt := range []struct {
		options func(seed int) []command.Option
		name    string
	}{
		{name: "with a seed", options: func(seed int) []command.Option { return []command.Option{command.ShufSeed(seed)} }},
		{name: "without a seed", options: func(int) []command.Option { return nil }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			counts := map[string]int{}
			for seed := range runs {
				order, err := testable.Test(
					command.Shuf(append(tt.options(seed), command.ShufEcho("a", "b", "c"))...),
					"",
				)
				if err != nil {
					t.Fatal(err)
				}
				counts[order]++
			}
			for order, count := range counts {
				if count < 800 || count > 1200 {
					t.Errorf("F1: the order %q came %d times in %d runs, want about 1000", order, count, runs)
				}
			}
			if len(counts) != 6 {
				t.Errorf("F1: got %d orders, want 6", len(counts))
			}
		})
	}
}

func TestShufTakesALineFromAHugeRange(t *testing.T) {
	for name, count := range map[string]command.ShufCount{"with a count": 1, "until the consumer stops": 1 << 50} {
		t.Run(name, func(t *testing.T) {
			lines, err := testable.TestLines(gloo.Pipe(
				command.Shuf(command.ShufRange(1, 1<<50), count), patterns.Take[[]byte](1),
			), "")
			if err != nil || len(lines) != 1 {
				t.Errorf("F3: got %q, %v", lines, err)
			}
		})
	}
}

func TestShufDoesNotReadAnUnusedInput(t *testing.T) {
	for _, tt := range []struct {
		option command.Option
		name   string
		size   int
	}{
		{name: "F2 a count of zero", option: command.ShufCount(0)},
		{name: "F3 a range", option: command.ShufRange(1, 3), size: 3},
		{name: "F4 arguments", option: command.ShufEcho("a"), size: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			open := gloo.Generate(ctx, func(ctx context.Context, _ func([]byte) bool, _ func(error)) { <-ctx.Done() })
			lines, err := gloo.Collect(ctx, command.Shuf(tt.option).Execute(ctx, open))
			if err != nil || ctx.Err() != nil || len(lines) != tt.size {
				t.Errorf("got %q, %v, want %d lines before the input ends", lines, err, tt.size)
			}
		})
	}
}

func TestShufKeepsItsArguments(t *testing.T) {
	lines := []command.ShufLine{"a", "b"}
	shuffled := command.Shuf(command.ShufEcho(lines...))
	lines[0], lines[1] = "x", "x"
	if got, err := testable.TestLines(shuffled, ""); err != nil || !isPart(got, []string{"a", "b"}) {
		t.Errorf("F4: got %q, %v", got, err)
	}
}
