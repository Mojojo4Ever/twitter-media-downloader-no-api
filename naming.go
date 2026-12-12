package main

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
)

// maxPrefixBytes keeps "RE-" + prefix + "_" + media name + ".part" under
// the 255 limit of common file systems.
const maxPrefixBytes = 180

var formatFields = regexp.MustCompile(`{ID}|{DATE}|{NAME}|{USERNAME}|{TITLE}`)

// Characters Windows refuses in file names, plus control characters.
var unsafeChars = regexp.MustCompile(`[/\\:*?"<>|\x00-\x1f\x7f]`)

// cleanName makes s safe as part of a file name on Windows and Unix.
func cleanName(s string) string {
	return unsafeChars.ReplaceAllString(s, "_")
}

func truncateBytes(s string, max int) string {
	for len(s) > max {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}

// formatPrefix fills the --file-format placeholders for t.
func formatPrefix(format, dateFormat string, t *twitterscraper.Tweet) string {
	r := strings.NewReplacer(
		"{DATE}", time.Unix(t.Timestamp, 0).Format(dateFormat),
		"{NAME}", t.Name,
		"{USERNAME}", t.Username,
		"{TITLE}", t.Text,
		"{ID}", t.ID,
	)
	s := truncateBytes(cleanName(r.Replace(format)), maxPrefixBytes)
	// Windows drops trailing dots and spaces from names.
	return strings.TrimRight(s, ". ")
}

// photoSize turns the --size flag into the value tweetMedia expects.
func photoSize(flag string) (string, bool) {
	switch flag {
	case "large", "orig", "":
		return "orig", true
	case "small":
		return "small", true
	case "normal":
		return "", true
	}
	return "", false
}
