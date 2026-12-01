# Advent of Code 2026 in Go. Run `just` to see every recipe.

set positional-arguments := false

aoc := "go run ./cmd/aoc"

# List recipes
default:
    @just --list --unsorted

# Fetch and run today's puzzle (December only)
today part="":
    {{ aoc }} today {{ part }}

# Run one day, or one part of it: just run 3, just run 3 2
run day part="":
    {{ aoc }} run {{ day }} {{ part }}

# Run every day that has an input
all:
    {{ aoc }} run all

# Download inputs/dayNN.txt (needs AOC_SESSION)
fetch day:
    {{ aoc }} fetch {{ day }}

# Test one day (just test 3) or everything (just test)
test day="":
    #!/usr/bin/env sh
    if [ -z "{{ day }}" ]; then
        go tool gotestsum --format pkgname ./...
    else
        go tool gotestsum --format testdox "./days/day$(printf %02d {{ day }})/"
    fi

# Re-run a day's tests whenever a file changes (needs watchexec)
watch day:
    watchexec -c -e go -- just test {{ day }}

# Benchmark one day with allocation stats
bench day:
    go test -run '^$' -bench . -benchmem "./days/day$(printf %02d {{ day }})/"

# Reset a day to the empty template (careful: overwrites your solution)
new day force="":
    {{ aoc }} new {{ day }} {{ if force == "force" { "-force" } else { "" } }}

# Format all Go code
fmt:
    golangci-lint fmt ./...

# Lint all Go code
lint:
    golangci-lint run ./...

# Everything CI runs: formatting, vet, lint and race-enabled tests
check:
    test -z "$(gofmt -l .)" || (gofmt -l . && exit 1)
    go vet ./...
    golangci-lint run ./...
    go test -race ./...
