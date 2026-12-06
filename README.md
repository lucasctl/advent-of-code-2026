# Advent of Code 2026 🎄

My solutions to [Advent of Code 2026](https://adventofcode.com/2026), in Go. Like 2025, this year has 12 puzzles, one a day from December 1 to 12, each in two parts.

[![CI](https://github.com/lucasctl/advent-of-code-2026/actions/workflows/ci.yml/badge.svg)](https://github.com/lucasctl/advent-of-code-2026/actions/workflows/ci.yml)

## Progress

| Day | Part 1 | Part 2 | Notes |
| ----: | :------: | :------: | ------- |
| [1](https://adventofcode.com/2026/day/1) | ⭐ | ⭐ | map + sort by frequency |
| [2](https://adventofcode.com/2026/day/2) | ⭐ | ⭐ | modular wheel distance + greedy farthest pick |
| [3](https://adventofcode.com/2026/day/3) | ⭐ | ⭐ | grid scan from every corner, side vector and its rotation |
| [4](https://adventofcode.com/2026/day/4) | ⭐ | ⭐ | smallest period, `?` as wildcard |
| [5](https://adventofcode.com/2026/day/5) | ⭐ | ⭐ | breadth-first over reachable numbers, stop when nothing new, cap at 4 digits |
| [6](https://adventofcode.com/2026/day/6) | ⭐ | ⭐ | graph from the pairs, breadth-first distances, corner nodes |
| [7](https://adventofcode.com/2026/day/7) | | | |
| [8](https://adventofcode.com/2026/day/8) | | | |
| [9](https://adventofcode.com/2026/day/9) | | | |
| [10](https://adventofcode.com/2026/day/10) | | | |
| [11](https://adventofcode.com/2026/day/11) | | | |
| [12](https://adventofcode.com/2026/day/12) | | | |

Put a ⭐ in a cell when the site accepts that answer.

## Setup

You need Go 1.27, plus [just](https://github.com/casey/just) and [golangci-lint](https://golangci-lint.run) v2 for the shortcuts and linting:

```sh
brew install go just golangci-lint
```

Fetching inputs needs your adventofcode.com session cookie. Log in, open your browser's dev tools, find the `session` cookie under the site's cookies and export it:

```sh
export AOC_SESSION=53616c7465645f5f...
```

If you keep it in 1Password, read it from there so it never sits in a file or your shell history:

```sh
export AOC_SESSION="$(op read 'op://Private/Advent of Code/session')"
```

The cookie lasts about a month, so one login covers the event.

## A day's workflow

Puzzles unlock at midnight EST, which is 05:00 UTC.

1. `just today` downloads today's input and runs the empty stubs. `just fetch 3` does the download for a given day.
2. Paste the example from the puzzle page into `example` in `days/day03/day03_test.go`, then add a row to `cases` with its expected answer, e.g. `{Part: 1, Input: example, Want: 42}`.
3. Write `Part1` in `days/day03/day03.go` and run `just test 3` until the example passes. `just watch 3` reruns the tests on every save if you have [watchexec](https://github.com/watchexec/watchexec).
4. `just run 3 1` prints the answer for your real input. Submit it on the site.
5. Once it's accepted, add a row for your real input, `{Part: 1, Real: true, Want: 1234}`. From then on the test catches any refactor that breaks the day.
6. Same again for part 2, then `just bench 3` if you want to see how fast it is.

A part with no row in `cases` is simply not checked, and `0` is a real answer like any other. A row whose example text is still empty, or whose real input isn't fetched (always the case in CI), skips instead of failing, so a half-done day doesn't turn CI red.

## Commands

| Command | What it does |
| --------- | -------------- |
| `just today [part]` | Fetch and run today's puzzle (December only) |
| `just run 3 [part]` | Run day 3, both parts or just one |
| `just all` | Run every day that has an input |
| `just fetch 3` | Download `inputs/day03.txt` |
| `just test [3]` | Test one day, or everything |
| `just watch 3` | Rerun day 3's tests on every save |
| `just bench 3` | Benchmark day 3 with allocation counts |
| `just new 3 force` | Reset day 3 to the empty template (this overwrites your code) |
| `just fmt` / `just lint` | Format with gofumpt, lint with golangci-lint |
| `just check` | Everything CI runs, locally |

Without just, call the CLI directly: `go run ./cmd/aoc run 3 1`.

## Layout

```
cmd/aoc/          CLI: run, fetch, today, new (plus the day templates)
days/days.go      table mapping day number to its Part1 and Part2
days/day01/       one package per day: day01.go and day01_test.go
internal/aoc/     shared helpers: input loading, Lines, Ints, Grid, Point
inputs/           your puzzle inputs (gitignored, never committed)
```

Each part has the signature `func(input string) int`. When a puzzle wants text as the answer, change that part to return `string`. In the test file, give the matching rows a string `Want`. The registry, the runner and `aoc.Run` handle either type.

The helpers in `internal/aoc` cover the boring parsing: `Lines` splits input and drops the trailing newline, `Blocks` splits it on blank lines, `Ints` pulls every number out of a string (a dash between digits counts as a range, so `10-14` gives 10 and 14), and `ParseGrid` gives you a `Grid` with `In`, `At` and `Find`. `Point`, `Dirs4` and `Dirs8` handle neighbours.

## Inputs stay private 🔒

Eric Wastl [asks](https://adventofcode.com/2026/about) people not to share puzzle text or inputs, so `inputs/` is gitignored and the tests never need it in CI. The fetcher identifies itself with this repo's URL in its User-Agent, downloads each input once and never retries on its own, which is what the site asks of automated tools.

Answers in the test files aren't inputs, so they're fine to commit.

## AI

The AoC FAQ asks people not to solve the puzzles with AI, and this repo follows that: the solutions are mine. AI tools helped build the tooling around them. [AGENTS.md](AGENTS.md) spells out the rule for any assistant working in here.
