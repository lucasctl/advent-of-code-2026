# AGENTS.md

Advent of Code 2026 solutions in Go. Read this before changing anything.

## The one rule

Do not solve the puzzles. That means no solution code, no algorithm hints, no
debugging a wrong answer by working the puzzle out, unless Lucas explicitly asks
for that kind of help on a specific day. The AoC FAQ asks people not to use AI to
solve puzzles, and this repo follows it. Tooling, helpers in `internal/aoc`, the
CLI, CI and docs are fair game.

Never commit, print or paste anything from `inputs/`. Puzzle inputs are private
by AoC's rules. Example inputs and their answers from the puzzle page may be
committed in `dayNN_test.go`.

## Layout

- `days/dayNN/dayNN.go`: `Part1(input string) int` and `Part2`. A part may return
  `string` instead.
- `days/dayNN/dayNN_test.go`: a `cases` table of `aoc.Case` rows (example or
  real input, part 1 or 2, expected `Want`), run by `aoc.Run` in `TestDay`, plus
  benchmarks. A part with no row is not checked, and a `Want` of 0 is a real
  answer. Example rows with empty `Input` and real rows without an input file
  skip.
- `days/days.go`: registry for the CLI. Add a line here when adding a day.
- `cmd/aoc`: the CLI (`run`, `fetch`, `today`, `new`). Day templates are in
  `cmd/aoc/templates/`.
- `internal/aoc`: input loading (`ReadInput`, `TestInput`) and parsing helpers
  (`Lines`, `Blocks`, `Ints`, `MustAtoi`, `Grid`, `Point`).

## Commands

- `just check`: gofmt, vet, golangci-lint and `go test -race ./...`. Run it before
  calling a change done. CI runs the same steps.
- `just test 3`, `just run 3`, `just bench 3`.

## Conventions

- Standard library only in solution and helper code. Tests may use testify
  (`assert`, `require`). Ask before adding any other dependency. Dev tools such as
  gotestsum (`go tool gotestsum`, behind `just test`) are pinned with
  `go get -tool` and never imported.
- New helpers in `internal/aoc` come with a test written first.
- Tests must pass in a checkout with no `inputs/` directory, which is how CI runs.
- Prose (README, comments) is plain and direct, with no em dashes.
