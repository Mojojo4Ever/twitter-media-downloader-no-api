package main

import (
	"errors"
	"reflect"
	"testing"

	twitterscraper "github.com/jeffrey12cali/twitter-scraper"
)

func mediaTweet(id string) *twitterscraper.Tweet {
	return &twitterscraper.Tweet{
		ID:     id,
		Photos: []twitterscraper.Photo{{URL: "https://pbs.twimg.com/media/P" + id + ".jpg"}},
		Videos: []twitterscraper.Video{{URL: "https://video.twimg.com/V" + id + ".mp4?tag=12"}},
	}
}

func noFetch(t *testing.T) func(string) (*twitterscraper.Tweet, error) {
	return func(id string) (*twitterscraper.Tweet, error) {
		t.Fatalf("unexpected fetch of %s", id)
		return nil, nil
	}
}

var both = selection{imgs: true, vidz: true, size: "orig"}

func TestTweetMediaURLsAndNames(t *testing.T) {
	got := tweetMedia(mediaTweet("1"), both, "img", "video", "")
	want := []mediaItem{
		{URL: "https://video.twimg.com/V1.mp4", Dir: "video", Name: "V1.mp4"},
		{URL: "https://pbs.twimg.com/media/P1.jpg?name=orig", Dir: "img", Name: "P1.jpg"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestTweetMediaFilters(t *testing.T) {
	tw := mediaTweet("1")
	tw.Photos = append(tw.Photos, twitterscraper.Photo{URL: "https://pbs.twimg.com/ext_tw_video_thumb/x.jpg"})

	imgsOnly := tweetMedia(tw, selection{imgs: true}, "img", "video", "")
	if len(imgsOnly) != 1 || imgsOnly[0].Dir != "img" || imgsOnly[0].URL != "https://pbs.twimg.com/media/P1.jpg" {
		t.Fatalf("images only: %+v", imgsOnly)
	}
	vidsOnly := tweetMedia(tw, selection{vidz: true}, "img", "video", "")
	if len(vidsOnly) != 1 || vidsOnly[0].Dir != "video" {
		t.Fatalf("videos only: %+v", vidsOnly)
	}
}

func TestTweetMediaFormatPrefix(t *testing.T) {
	sel := both
	sel.prefix = func(tw *twitterscraper.Tweet) string { return "2024-01-01 " + tw.ID }
	got := tweetMedia(mediaTweet("7"), sel, "img", "video", "RE-")
	if got[0].Name != "RE-2024-01-01 7_V7.mp4" {
		t.Fatalf("name = %q", got[0].Name)
	}
}

func TestOwnTweet(t *testing.T) {
	items, err := userTweetMedia(mediaTweet("1"), both, false, false, noFetch(t))
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	items, _ = userTweetMedia(mediaTweet("1"), both, false, true, noFetch(t))
	if len(items) != 0 {
		t.Fatalf("--retweet-only kept an own tweet: %+v", items)
	}
}

// Retweet media used to be saved twice: once under its own name and once
// with an RE- prefix.
func TestRetweetMediaOnceWithPrefix(t *testing.T) {
	rt := mediaTweet("10")
	rt.IsRetweet = true
	rt.RetweetedStatus = mediaTweet("2")

	if items, _ := userTweetMedia(rt, both, false, false, noFetch(t)); len(items) != 0 {
		t.Fatalf("retweet kept without -r: %+v", items)
	}
	for _, onlyRT := range []bool{false, true} {
		items, err := userTweetMedia(rt, both, !onlyRT, onlyRT, noFetch(t))
		if err != nil {
			t.Fatal(err)
		}
		want := []mediaItem{
			{URL: "https://video.twimg.com/V2.mp4", Dir: "video", Name: "RE-V2.mp4"},
			{URL: "https://pbs.twimg.com/media/P2.jpg?name=orig", Dir: "img", Name: "RE-P2.jpg"},
		}
		if !reflect.DeepEqual(items, want) {
			t.Fatalf("got %+v\nwant %+v", items, want)
		}
	}
}

func TestRetweetFetchedWhenMissing(t *testing.T) {
	rt := &twitterscraper.Tweet{ID: "10", IsRetweet: true, RetweetedStatusID: "2"}
	var fetched string
	items, err := userTweetMedia(rt, both, true, false, func(id string) (*twitterscraper.Tweet, error) {
		fetched = id
		return mediaTweet("2"), nil
	})
	if err != nil || fetched != "2" || len(items) != 2 {
		t.Fatalf("fetched=%q items=%+v err=%v", fetched, items, err)
	}

	_, err = userTweetMedia(rt, both, true, false, func(string) (*twitterscraper.Tweet, error) {
		return nil, errors.New("boom")
	})
	if err == nil {
		t.Fatal("fetch error was swallowed")
	}
}

func TestGIFsSavedWithVideos(t *testing.T) {
	tw := &twitterscraper.Tweet{GIFs: []twitterscraper.GIF{{URL: "https://video.twimg.com/tweet_video/G1.mp4"}}}
	got := tweetMedia(tw, selection{vidz: true}, "img", "video", "")
	want := []mediaItem{{URL: "https://video.twimg.com/tweet_video/G1.mp4", Dir: "video", Name: "G1.mp4"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if got := tweetMedia(tw, selection{imgs: true}, "img", "video", ""); len(got) != 0 {
		t.Fatalf("GIF kept with images only: %+v", got)
	}
}
