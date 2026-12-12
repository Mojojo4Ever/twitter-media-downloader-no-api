package main

import (
	"bufio"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
)

func TestFormatPrefixCleansEveryField(t *testing.T) {
	tw := &twitterscraper.Tweet{
		ID:        "42",
		Name:      `A/B: "C"`,
		Username:  "user",
		Text:      "line one\nwhat? <yes>|no*",
		Timestamp: time.Date(2024, 3, 5, 14, 30, 0, 0, time.Local).Unix(),
	}
	got := formatPrefix("{DATE} {NAME} {USERNAME} {TITLE} {ID}", "2006-01-02 15:04", tw)
	want := "2024-03-05 14_30 A_B_ _C_ user line one_what_ _yes__no_ 42"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestFormatPrefixLength(t *testing.T) {
	tw := &twitterscraper.Tweet{Text: strings.Repeat("é", 400)}
	got := formatPrefix("{TITLE}", "2006", tw)
	if len(got) > maxPrefixBytes || !utf8.ValidString(got) {
		t.Fatalf("len=%d valid=%v", len(got), utf8.ValidString(got))
	}
}

func TestFormatPrefixTrailingDots(t *testing.T) {
	got := formatPrefix("{TITLE}", "2006", &twitterscraper.Tweet{Text: "wait... "})
	if got != "wait" {
		t.Fatalf("got %q", got)
	}
}

func TestPhotoSize(t *testing.T) {
	for flag, want := range map[string]string{"large": "orig", "small": "small", "normal": ""} {
		if got, ok := photoSize(flag); !ok || got != want {
			t.Errorf("%s: got %q %v", flag, got, ok)
		}
	}
	if _, ok := photoSize("xlarge"); ok {
		t.Error("xlarge accepted")
	}
}

func TestParseCookieString(t *testing.T) {
	got := parseCookieString(` auth_token=abc;ct0="def" ; junk ; x=a=b`)
	if len(got) != 3 {
		t.Fatalf("got %d cookies", len(got))
	}
	if got[0].Name != "auth_token" || got[0].Value != "abc" ||
		got[1].Name != "ct0" || got[1].Value != "def" ||
		got[2].Name != "x" || got[2].Value != "a=b" {
		t.Fatalf("got %+v %+v %+v", got[0], got[1], got[2])
	}
}

func TestSaveAndLoadCookies(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "twmd", "cookies.json")
	in := []*http.Cookie{{Name: "auth_token", Value: "abc"}}
	if err := saveCookies(path, in); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v", st.Mode().Perm())
		}
	}
	got, from := loadCookies(filepath.Join(dir, "missing.json"), path)
	if from != path || len(got) != 1 || got[0].Value != "abc" {
		t.Fatalf("from=%q got=%+v", from, got)
	}
}

func TestReadLineStopsAtEndOfInput(t *testing.T) {
	in := bufio.NewReader(strings.NewReader("abc\n"))
	if s, err := readLine(in, ""); err != nil || s != "abc" {
		t.Fatalf("got %q %v", s, err)
	}
	if _, err := readLine(in, ""); err == nil {
		t.Fatal("empty input should cancel instead of looping")
	}
}
