package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const (
	baseURL = "https://adventofcode.com"
	// AoC asks automated tools to identify themselves so Eric can reach the
	// author if a script misbehaves.
	userAgent = "github.com/lucasctl/advent-of-code-2026 (Go net/http)"
)

// est is the puzzle clock. December has no DST, so a fixed zone is exact.
var est = time.FixedZone("EST", -5*60*60)

// unlocked reports whether a day's puzzle is out: midnight EST on December day.
func unlocked(day int, now time.Time) bool {
	return !now.Before(time.Date(aoc.Year, time.December, day, 0, 0, 0, 0, est))
}

// today returns the puzzle day for now, or false outside the event.
func today(now time.Time) (int, bool) {
	n := now.In(est)
	if n.Year() != aoc.Year || n.Month() != time.December || n.Day() > aoc.Days {
		return 0, false
	}
	return n.Day(), true
}

// fetch downloads a day's input to dest. It never downloads twice (inputs
// don't change, and AoC asks people not to hammer the server) and it writes
// nothing unless the server answers 200.
func fetch(ctx context.Context, client *http.Client, base, session, dest string, day int) error {
	if _, err := os.Stat(dest); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if session == "" {
		return errors.New("AOC_SESSION is empty: copy the session cookie from adventofcode.com and export it")
	}

	url := fmt.Sprintf("%s/%d/day/%d/input", base, aoc.Year, day)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetching day %d: %s: %.200s", day, resp.Status, body)
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o600)
}
