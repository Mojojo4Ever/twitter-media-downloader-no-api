package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
	"github.com/mmpx12/optionparser"
)

const version = "1.16.0"

func main() {
	var usr, nbr, single, output, proxy string
	var imgs, vidz, update, urlOnly, onlyrtw, onlymtw bool
	var retweet, all, printversion, nologo, login, useCookies bool
	size := "large"
	jobsStr := "4"
	format := ""
	datefmt := "2006-01-02"
	op := optionparser.NewOptionParser()
	op.Banner = "twmd: Apiless twitter media downloader\n\nUsage:"
	op.On("-u", "--user USERNAME", "User you want to download", &usr)
	op.On("-t", "--tweet TWEET_ID", "Single tweet to download", &single)
	op.On("-n", "--nbr NBR", "Number of tweets to download", &nbr)
	op.On("-i", "--img", "Download images only", &imgs)
	op.On("-v", "--video", "Download videos only (GIFs included)", &vidz)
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
		os.Exit(0)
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
	if format != "" && !formatFields.MatchString(format) {
		fmt.Println("--file-format must use at least one of {DATE} {USERNAME} {NAME} {TITLE} {ID}")
		op.Help()
		os.Exit(1)
	}
	photoSz, ok := photoSize(size)
	if !ok {
		fmt.Println("--size must be small, normal or large")
		os.Exit(1)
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

	scraper := twitterscraper.New()
	scraper.WithReplies(true)
	if proxy != "" {
		if err := scraper.SetProxy(proxy); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}

	if login || useCookies {
		if err := Login(scraper, useCookies, bufio.NewReader(os.Stdin)); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}

	sel := selection{imgs: imgs, vidz: vidz, size: photoSz}
	if format != "" {
		sel.prefix = func(t *twitterscraper.Tweet) string {
			return formatPrefix(format, datefmt, t)
		}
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
