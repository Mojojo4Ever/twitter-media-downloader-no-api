package main

import (
	"path"
	"strings"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
)

// mediaItem is one file to download.
type mediaItem struct {
	URL  string
	Dir  string // subfolder under the output folder, "" for none
	Name string // file name
}

// selection says which media to take from a tweet and how to name it.
type selection struct {
	imgs, vidz bool
	size       string                             // "orig", "small" or "" for the default
	prefix     func(*twitterscraper.Tweet) string // --file-format prefix, may be nil
}

func photoURL(raw, size string) string {
	if size == "orig" || size == "small" {
		return raw + "?name=" + size
	}
	return raw
}

func videoURL(raw string) string {
	return strings.Split(raw, "?")[0]
}

// fileNameFromURL is the last path segment, without the query string.
func fileNameFromURL(u string) string {
	return path.Base(strings.Split(u, "?")[0])
}

// tweetMedia lists the media of t. Images go to imgDir and videos to
// vidDir, and every file name starts with namePrefix.
func tweetMedia(t *twitterscraper.Tweet, sel selection, imgDir, vidDir, namePrefix string) []mediaItem {
	format := ""
	if sel.prefix != nil {
		if p := sel.prefix(t); p != "" {
			format = p + "_"
		}
	}
	var items []mediaItem
	add := func(u, dir string) {
		items = append(items, mediaItem{URL: u, Dir: dir, Name: namePrefix + format + fileNameFromURL(u)})
	}
	if sel.vidz {
		for _, v := range t.Videos {
			if v.URL != "" {
				add(videoURL(v.URL), vidDir)
			}
		}
		// GIFs are served as mp4 files, so they go with the videos.
		for _, g := range t.GIFs {
			if g.URL != "" {
				add(videoURL(g.URL), vidDir)
			}
		}
	}
	if sel.imgs {
		for _, p := range t.Photos {
			if p.URL != "" && !strings.Contains(p.URL, "video_thumb/") {
				add(photoURL(p.URL, sel.size), imgDir)
			}
		}
	}
	return items
}

// userTweetMedia lists what to download from one tweet of a user's
// timeline. A retweet's media is taken from the original tweet, once,
// and saved with an "RE-" prefix. fetch is used only when the timeline
// did not include the original tweet.
func userTweetMedia(t *twitterscraper.Tweet, sel selection, retweets, onlyRetweets bool,
	fetch func(id string) (*twitterscraper.Tweet, error)) ([]mediaItem, error) {
	if !t.IsRetweet {
		if onlyRetweets {
			return nil, nil
		}
		return tweetMedia(t, sel, "img", "video", ""), nil
	}
	if !retweets && !onlyRetweets {
		return nil, nil
	}
	src := t.RetweetedStatus
	if src == nil {
		id := t.RetweetedStatusID
		if id == "" {
			id = t.ID
		}
		var err error
		if src, err = fetch(id); err != nil {
			return nil, err
		}
		if src == nil {
			return nil, nil
		}
	}
	return tweetMedia(src, sel, "img", "video", "RE-"), nil
}
