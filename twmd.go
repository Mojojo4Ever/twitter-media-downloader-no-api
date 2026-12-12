package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
	"github.com/mmpx12/optionparser"
)

var (
	format  string
	version = "1.15.0"
	scraper *twitterscraper.Scraper
	datefmt = "2006-01-02"
)

func processCookieString(cookieStr string) []*http.Cookie {
	cookiePairs := strings.Split(cookieStr, "; ")
	cookies := make([]*http.Cookie, 0)
	expiresTime := time.Now().AddDate(1, 0, 0)

	for _, pair := range cookiePairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			continue
		}

		name := parts[0]
		value := parts[1]
		value = strings.Trim(value, "\"")

		cookie := &http.Cookie{
			Name:     name,
			Value:    value,
			Path:     "/",
			Domain:   ".x.com",
			Expires:  expiresTime,
			HttpOnly: true,
			Secure:   true,
		}

		cookies = append(cookies, cookie)
	}
	return cookies
}

func askPass() {
	for {
		var auth_token, ct0 string
		fmt.Println(`  ╔═══════════════════════════════════════════════════════════════╗
  ║                                                               ║
  ║  User/pass login is no longer supported,                      ║
  ║  Log in using a browser and find auth_token and ct0 cookies.  ║
  ║  (via Inspect → Storage → Cookies).                           ║
  ║                                                               ║
  ╚═══════════════════════════════════════════════════════════════╝`)
		fmt.Println()
		fmt.Printf("auth_token cookie: ")
		fmt.Scanln(&auth_token)
		fmt.Printf("ct0 cookie: ")
		fmt.Scanln(&ct0)
		scraper.SetAuthToken(twitterscraper.AuthToken{Token: auth_token, CSRFToken: ct0})
		if !scraper.IsLoggedIn() {
			fmt.Println("Bad Cookies.")
			askPass()
		}
		cookies := scraper.GetCookies()
		js, _ := json.Marshal(cookies)
		f, _ := os.OpenFile("twmd_cookies.json", os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0666)
		defer f.Close()
		f.Write(js)
		break
	}
}

func Login(useCookies bool) {
	if useCookies {
		if _, err := os.Stat("twmd_cookies.json"); errors.Is(err, fs.ErrNotExist) {
			fmt.Print("Enter cookies string: ")
			var cookieStr string
			cookieStr, _ = bufio.NewReader(os.Stdin).ReadString('\n')
			cookieStr = strings.TrimSpace(cookieStr)

			cookies := processCookieString(cookieStr)
			scraper.SetCookies(cookies)

			// Save cookies to file
			js, _ := json.MarshalIndent(cookies, "", "  ")
			f, _ := os.OpenFile("twmd_cookies.json", os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0666)
			defer f.Close()
			f.Write(js)
		} else {
			f, _ := os.Open("twmd_cookies.json")
			var cookies []*http.Cookie
			json.NewDecoder(f).Decode(&cookies)
			scraper.SetCookies(cookies)
			fmt.Println(scraper.IsLoggedIn())
		}
	} else {
		if _, err := os.Stat("twmd_cookies.json"); errors.Is(err, fs.ErrNotExist) {
			askPass()
		} else {
			f, _ := os.Open("twmd_cookies.json")
			var cookies []*http.Cookie
			json.NewDecoder(f).Decode(&cookies)
			scraper.SetCookies(cookies)
		}
	}

	if !scraper.IsLoggedIn() {
		if useCookies {
			fmt.Println("Invalid cookies. Please try again.")
			os.Remove("twmd_cookies.json")
			Login(useCookies)
		} else {
			askPass()
		}
	} else {
		fmt.Println("Logged in.")
	}
}

func getFormat(tweet *twitterscraper.Tweet) string {
	var formatNew string
	pattern := `[/\\:*?"<>|]`
	regex, err := regexp.Compile(pattern)
	if err != nil {
		fmt.Println("Error compiling regular expression:", err)
		return ""
	}

	replacer := map[string]string{}

	replacer["{DATE}"] = time.Unix(tweet.Timestamp, 0).Format(datefmt)
	replacer["{NAME}"] = tweet.Name
	replacer["{USERNAME}"] = tweet.Username
	replacer["{TITLE}"] = sanitizeText(tweet.Text, regex, 255)
	replacer["{ID}"] = tweet.ID

	formatNew = format

	for key, val := range replacer {
		formatNew = strings.ReplaceAll(formatNew, key, val)
	}

	return formatNew
}

func sanitizeText(text string, regex *regexp.Regexp, maxLen int) string {
	cleaned := ""
	remaining := maxLen
	for _, char := range text {
		charStr := string(char)
		if regex.MatchString(charStr) {
			charStr = "_"
		}
		if utf8.RuneCountInString(cleaned)+utf8.RuneCountInString(charStr) > remaining {
			break
		}
		cleaned += charStr
	}
	return cleaned
}

func main() {
	var usr, nbr, single, output, proxy string
	var imgs, vidz, update, urlOnly, onlyrtw, onlymtw bool
	var retweet, all, printversion, nologo, login, useCookies bool
	size := "orig"
	jobsStr := "4"
	op := optionparser.NewOptionParser()
	op.Banner = "twmd: Apiless twitter media downloader\n\nUsage:"
	op.On("-u", "--user USERNAME", "User you want to download", &usr)
	op.On("-t", "--tweet TWEET_ID", "Single tweet to download", &single)
	op.On("-n", "--nbr NBR", "Number of tweets to download", &nbr)
	op.On("-i", "--img", "Download images only", &imgs)
	op.On("-v", "--video", "Download videos only", &vidz)
	op.On("-a", "--all", "Download images and videos", &all)
	op.On("-r", "--retweet", "Download retweet too", &retweet)
	op.On("-z", "--url", "Print media url without download it", &urlOnly)
	op.On("-R", "--retweet-only", "Download only retweet", &onlyrtw)
	op.On("-M", "--mediatweet-only", "Download only media tweet", &onlymtw)
	op.On("-s", "--size SIZE", "Choose size between small|normal|large (default large)", &size)
	op.On("-U", "--update", "Download missing tweet only", &update)
	op.On("-o", "--output DIR", "Output directory", &output)
	op.On("-f", "--file-format FORMAT", "Formatted name for the downloaded file, {DATE} {USERNAME} {NAME} {TITLE} {ID}", &format)
	op.On("-d", "--date-format FORMAT", "Apply custom date format. (https://go.dev/src/time/format.go)", &datefmt)
	op.On("-L", "--login", "Login (needed for NSFW tweets)", &login)
	op.On("-C", "--cookies", "Use cookies for authentication", &useCookies)
	op.On("-j", "--jobs N", "Number of parallel downloads (default 4)", &jobsStr)
	op.On("-p", "--proxy PROXY", "Use proxy (proto://ip:port)", &proxy)
	op.On("-V", "--version", "Print version and exit", &printversion)
	op.On("-B", "--no-banner", "Don't print banner", &nologo)
	op.Exemple("twmd -u Spraytrains -o ~/Downloads -a -r -n 300")
	op.Exemple("twmd -u Spraytrains -o ~/Downloads -R -U -n 300")
	op.Exemple("twmd --proxy socks5://127.0.0.1:9050 -t 156170319961391104")
	op.Exemple("twmd -t 156170319961391104")
	op.Exemple("twmd -t 156170319961391104 -f \"{DATE} {ID}\"")
	op.Exemple("twmd -t 156170319961391104 -f \"{DATE} {ID}\" -d \"2006-01-02_15-04-05\"")
	op.Parse()

	if printversion {
		fmt.Println("version:", version)
		os.Exit(1)
	}

	op.Logo("twmd", "elite", nologo)
	if usr == "" && single == "" {
		fmt.Println("You must specify an user (-u --user) or a tweet (-t --tweet)")
		op.Help()
		os.Exit(1)
	}
	if all {
		vidz = true
		imgs = true
	}
	if !vidz && !imgs && single == "" {
		fmt.Println("You must specify what to download. (-i --img) for images, (-v --video) for videos or (-a --all) for both")
		op.Help()
		os.Exit(1)
	}
	var re = regexp.MustCompile(`{ID}|{DATE}|{NAME}|{USERNAME}|{TITLE}`)
	if format != "" && !re.MatchString(format) {
		fmt.Println("You must specify a format (-f --format)")
		op.Help()
		os.Exit(1)
	}

	re = regexp.MustCompile("small|normal|large")
	if !re.MatchString(size) && size != "orig" {
		print("Error in size, setting up to normal\n")
		size = ""
	}
	if size == "large" {
		size = "orig"
	}

	jobs, err := strconv.Atoi(jobsStr)
	if err != nil || jobs < 1 {
		fmt.Println("--jobs must be a number of 1 or more")
		os.Exit(1)
	}
	client, err := newHTTPClient(proxy)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dl := newDownloader(client, jobs)
	dl.update = update
	dl.urlOnly = urlOnly

	scraper = twitterscraper.New()
	scraper.WithReplies(true)
	if proxy != "" {
		if err := scraper.SetProxy(proxy); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}

	if login || useCookies {
		Login(useCookies)
	}

	sel := selection{imgs: imgs, vidz: vidz, size: size}
	if format != "" {
		sel.prefix = getFormat
	}
	failedScrape := false

	if single != "" {
		if output == "" {
			output = "."
		}
		if !imgs && !vidz {
			sel.imgs, sel.vidz = true, true
		}
		tweet, err := scraper.GetTweet(single)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if tweet == nil {
			fmt.Println("Error retrieve tweet")
			os.Exit(1)
		}
		for _, m := range tweetMedia(tweet, sel, "", "", "") {
			dl.add(m.URL, filepath.Join(output, m.Dir, m.Name))
		}
	} else {
		if nbr == "" {
			nbr = "3000"
		}
		nbrs, err := strconv.Atoi(nbr)
		if err != nil || nbrs < 1 {
			fmt.Println("--nbr must be a number of 1 or more")
			os.Exit(1)
		}
		output = filepath.Join(output, usr)

		var tweets <-chan *twitterscraper.TweetResult
		if onlymtw {
			tweets = scraper.GetMediaTweets(context.Background(), usr, nbrs)
		} else {
			tweets = scraper.GetTweets(context.Background(), usr, nbrs)
		}
		for tweet := range tweets {
			if tweet.Error != nil {
				fmt.Println(tweet.Error)
				failedScrape = true
				break
			}
			items, err := userTweetMedia(&tweet.Tweet, sel, retweet, onlyrtw, scraper.GetTweet)
			if err != nil {
				fmt.Printf("Retweet %s: %v\n", tweet.ID, err)
				continue
			}
			for _, m := range items {
				dl.add(m.URL, filepath.Join(output, m.Dir, m.Name))
			}
		}
	}

	done, skipped, failed := dl.wait()
	if !urlOnly {
		fmt.Printf("Done: %d downloaded, %d skipped, %d failed.\n", done, skipped, failed)
	}
	if failed > 0 || failedScrape {
		os.Exit(1)
	}
}
