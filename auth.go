package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
)

// legacyCookieFile is where older versions kept the login, in the
// current folder. It is read once and then moved to cookiePath.
const legacyCookieFile = "twmd_cookies.json"

// cookiePath is the saved login, in the user's config folder
// (%AppData%\twmd on Windows, ~/.config/twmd on Linux).
func cookiePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return legacyCookieFile
	}
	return filepath.Join(dir, "twmd", "cookies.json")
}

func loadCookies(paths ...string) ([]*http.Cookie, string) {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var c []*http.Cookie
		if json.Unmarshal(b, &c) == nil && len(c) > 0 {
			return c, p
		}
	}
	return nil, ""
}

// saveCookies writes the login readable by the current user only.
func saveCookies(path string, c []*http.Cookie) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600) // WriteFile keeps the mode of an existing file
}

// parseCookieString reads a browser "Cookie:" header value such as
// "auth_token=abc; ct0=def".
func parseCookieString(s string) []*http.Cookie {
	var cookies []*http.Cookie
	for _, pair := range strings.Split(s, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if !ok || name == "" {
			continue
		}
		cookies = append(cookies, &http.Cookie{
			Name:     name,
			Value:    strings.Trim(value, `"`),
			Path:     "/",
			Domain:   ".x.com",
			HttpOnly: true,
			Secure:   true,
		})
	}
	return cookies
}

func readLine(in *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && (line == "" || !errors.Is(err, io.EOF)) {
		return "", errors.New("no input, login cancelled")
	}
	return line, nil
}

// Login signs the scraper in with the saved cookies, or asks for new
// ones until they work. With useCookies it asks for a full cookie
// string, otherwise for the auth_token and ct0 cookies.
func Login(s *twitterscraper.Scraper, useCookies bool, in *bufio.Reader) error {
	path := cookiePath()
	if c, from := loadCookies(path, legacyCookieFile); c != nil {
		s.SetCookies(c)
		if s.IsLoggedIn() {
			if from != path {
				if err := saveCookies(path, c); err == nil {
					os.Remove(legacyCookieFile)
					fmt.Println("Moved saved login to " + path)
				}
			}
			fmt.Println("Logged in.")
			return nil
		}
		fmt.Println("The saved login no longer works, please enter new cookies.")
		s.ClearCookies()
		os.Remove(from)
	}

	for {
		if useCookies {
			line, err := readLine(in, "Enter cookies string: ")
			if err != nil {
				return err
			}
			s.SetCookies(parseCookieString(line))
		} else {
			fmt.Println(`  ╔═══════════════════════════════════════════════════════════════╗
  ║                                                               ║
  ║  User/pass login is no longer supported,                      ║
  ║  Log in using a browser and find auth_token and ct0 cookies.  ║
  ║  (via Inspect → Storage → Cookies).                           ║
  ║                                                               ║
  ╚═══════════════════════════════════════════════════════════════╝`)
			fmt.Println()
			token, err := readLine(in, "auth_token cookie: ")
			if err != nil {
				return err
			}
			ct0, err := readLine(in, "ct0 cookie: ")
			if err != nil {
				return err
			}
			s.SetAuthToken(twitterscraper.AuthToken{Token: token, CSRFToken: ct0})
		}
		if s.IsLoggedIn() {
			if err := saveCookies(path, s.GetCookies()); err != nil {
				fmt.Println("Could not save login:", err)
			}
			fmt.Println("Logged in.")
			return nil
		}
		fmt.Println("Bad cookies, try again.")
		s.ClearCookies()
	}
}
