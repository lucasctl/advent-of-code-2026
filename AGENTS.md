# AGENTS.md

Advent of Code 2026 solutions in Go. Read this before changing anything.

## The one rule

Do not solve the puzzles. That means no solution code, no algorithm hints, no
debugging a wrong answer by working the puzzle out, unless Lucas explicitly asks
for that kind of help on a specific day. The AoC FAQ asks people not to use AI to
solve puzzles, and this repo follows it. Tooling, helpers in `internal/aoc`, the
CLI, CI and docs are fair game.

Never commit, print or paste anything from `inputs/` or the puzzle text. Both are
private by AoC's rules.

## Layout

- `days/dayNN/dayNN.go`: `Part1(input string) int` and `Part2`. A part may return
  `string` instead.
- `days/dayNN/dayNN_test.go`: example table, accepted answers (`answer1`,
  `answer2`) and benchmarks. `aoc.Check` skips when the expected value is zero.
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

- Standard library only. Ask before adding a dependency.
- New helpers in `internal/aoc` come with a test written first.
- Tests must pass in a checkout with no `inputs/` directory, which is how CI runs.
- Prose (README, comments) is plain and direct, with no em dashes.
