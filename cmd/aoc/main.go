// Command aoc runs solutions, fetches inputs and scaffolds days.
//
//	aoc run <day|all> [part]   print answers and timings
//	aoc fetch <day>            download inputs/dayNN.txt (needs AOC_SESSION)
//	aoc today [part]           fetch and run today's puzzle in December
//	aoc new <day> [-force]     create days/dayNN from the template
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/lucasctl/advent-of-code-2026/days"
	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const usage = `usage:
  aoc run <day|all> [part]   print answers and timings
  aoc fetch <day>            download inputs/dayNN.txt (needs AOC_SESSION)
  aoc today [part]           fetch and run today's puzzle in December
  aoc new <day> [-force]     create days/dayNN from the template
`

func main() {
	os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr))
}

// errUsage marks bad arguments, which exit with 2 and print the usage text.
var errUsage = errors.New("bad arguments")

// cli runs one subcommand and returns the process exit code.
func cli(args []string, stdout, stderr io.Writer) int {
	err := dispatch(args, stdout)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprintf(stderr, "%v\n\n%s", err, usage)
		return 2
	default:
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
}

func dispatch(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", errUsage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "run":
		if len(rest) == 0 {
			return fmt.Errorf("%w: run needs a day", errUsage)
		}
		part, err := parsePart(rest[1:])
		if err != nil {
			return err
		}
		if rest[0] == "all" {
			return runAll(stdout, part)
		}
		day, err := parseDay(rest[0])
		if err != nil {
			return err
		}
		return runDay(stdout, days.All, day, part)

	case "fetch":
		if len(rest) != 1 {
			return fmt.Errorf("%w: fetch needs exactly one day", errUsage)
		}
		day, err := parseDay(rest[0])
		if err != nil {
			return err
		}
		return fetchDay(stdout, day)

	case "today":
		part, err := parsePart(rest)
		if err != nil {
			return err
		}
		day, ok := today(time.Now())
		if !ok {
			return fmt.Errorf("no puzzle today: AoC %d runs December 1 to %d", aoc.Year, aoc.Days)
		}
		if err := fetchDay(stdout, day); err != nil {
			return err
		}
		return runDay(stdout, days.All, day, part)

	case "new":
		if len(rest) == 0 || len(rest) > 2 || (len(rest) == 2 && rest[1] != "-force") {
			return fmt.Errorf("%w: new needs a day and optionally -force", errUsage)
		}
		day, err := parseDay(rest[0])
		if err != nil {
			return err
		}
		root, err := aoc.RepoRoot()
		if err != nil {
			return err
		}
		if err := newDay(root, day, len(rest) == 2); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "created days/day%02d (register it in days/days.go if it is new)\n", day)
		return nil

	default:
		return fmt.Errorf("%w: unknown command %q", errUsage, cmd)
	}
}

// runAll runs every day that has an input, and says which ones don't.
func runAll(w io.Writer, part int) error {
	for d := 1; d <= aoc.Days; d++ {
		err := runDay(w, days.All, d, part)
		if errors.Is(err, aoc.ErrNoInput) {
			fmt.Fprintf(w, "Day %02d · no input yet\n", d)
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func fetchDay(w io.Writer, day int) error {
	if !unlocked(day, time.Now()) {
		return fmt.Errorf("day %d unlocks at midnight EST on December %d", day, day)
	}
	dest, err := aoc.InputPath(day)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := fetch(ctx, http.DefaultClient, baseURL, os.Getenv("AOC_SESSION"), dest, day); err != nil {
		return err
	}
	fmt.Fprintf(w, "input ready: inputs/day%02d.txt\n", day)
	return nil
}

func parseDay(s string) (int, error) {
	d, err := strconv.Atoi(s)
	if err != nil || d < 1 || d > aoc.Days {
		return 0, fmt.Errorf("%w: day must be a number from 1 to %d, got %q", errUsage, aoc.Days, s)
	}
	return d, nil
}

// parsePart reads the optional part argument. 0 means both parts.
func parsePart(args []string) (int, error) {
	switch {
	case len(args) == 0:
		return 0, nil
	case len(args) == 1 && (args[0] == "1" || args[0] == "2"):
		return int(args[0][0] - '0'), nil
	default:
		return 0, fmt.Errorf("%w: part must be 1 or 2, got %q", errUsage, args)
	}
}
