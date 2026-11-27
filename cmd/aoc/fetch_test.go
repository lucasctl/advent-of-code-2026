package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUnlocked(t *testing.T) {
	tests := []struct {
		day  int
		now  string
		want bool
	}{
		{1, "2026-12-01T04:59:59Z", false},
		{1, "2026-12-01T05:00:00Z", true},
		{12, "2026-12-11T23:00:00Z", false},
		{12, "2027-01-15T00:00:00Z", true},
	}
	for _, tt := range tests {
		now, _ := time.Parse(time.RFC3339, tt.now)
		if got := unlocked(tt.day, now); got != tt.want {
			t.Errorf("unlocked(%d, %s) = %v, want %v", tt.day, tt.now, got, tt.want)
		}
	}
}

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2026/day/3/input" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if c, err := r.Cookie("session"); err != nil || c.Value != "s3cret" {
			t.Errorf("session cookie = %v, %v", c, err)
		}
		if ua := r.UserAgent(); !strings.Contains(ua, "github.com/lucasctl/advent-of-code-2026") {
			t.Errorf("User-Agent = %q, want repo URL", ua)
		}
		_, _ = w.Write([]byte("1 2 3\n"))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "inputs", "day03.txt")
	if err := fetch(t.Context(), srv.Client(), srv.URL, "s3cret", dest, 3); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dest)
	if err != nil || string(b) != "1 2 3\n" {
		t.Errorf("dest = %q, %v", b, err)
	}
}

func TestFetchNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Puzzle inputs differ by user. Please log in.", http.StatusBadRequest)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "day03.txt")
	err := fetch(t.Context(), srv.Client(), srv.URL, "expired", dest, 3)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("err = %v, want one mentioning 400", err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Error("fetch wrote a file after a failed request")
	}
}

func TestFetchCached(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("server hit although the input was cached")
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "day03.txt")
	if err := os.WriteFile(dest, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fetch(t.Context(), srv.Client(), srv.URL, "s", dest, 3); err != nil {
		t.Fatal(err)
	}
}

func TestFetchNoSession(t *testing.T) {
	err := fetch(t.Context(), http.DefaultClient, "http://unused", "", filepath.Join(t.TempDir(), "x"), 1)
	if err == nil || !strings.Contains(err.Error(), "AOC_SESSION") {
		t.Errorf("err = %v, want hint about AOC_SESSION", err)
	}
}

func TestToday(t *testing.T) {
	tests := []struct {
		now  string
		want int
		ok   bool
	}{
		{"2026-12-01T04:59:00Z", 0, false}, // still Nov 30 in EST
		{"2026-12-01T05:00:00Z", 1, true},
		{"2026-12-12T20:00:00Z", 12, true},
		{"2026-12-13T05:00:00Z", 0, false},
		{"2027-12-03T12:00:00Z", 0, false},
	}
	for _, tt := range tests {
		now, _ := time.Parse(time.RFC3339, tt.now)
		if got, ok := today(now); got != tt.want || ok != tt.ok {
			t.Errorf("today(%s) = %d, %v, want %d, %v", tt.now, got, ok, tt.want, tt.ok)
		}
	}
}
