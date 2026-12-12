package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	URL "net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const userAgent = "Mozilla/5.0 (X11; Linux x86_64)"

// httpStatusError is a download that got a non-200 answer.
type httpStatusError struct{ status int }

func (e *httpStatusError) Error() string { return fmt.Sprintf("HTTP %d", e.status) }

// retryable reports whether trying again later might succeed.
func (e *httpStatusError) retryable() bool {
	return e.status == http.StatusTooManyRequests || e.status >= 500
}

// downloader fetches media files with a fixed number of parallel jobs.
// add is meant to be called from a single goroutine.
type downloader struct {
	client  *http.Client
	update  bool // skip files that already exist
	urlOnly bool // print URLs instead of downloading
	retries int
	backoff time.Duration

	sem  chan struct{}
	wg   sync.WaitGroup
	seen map[string]bool

	mu                    sync.Mutex
	done, skipped, failed int
}

func newDownloader(client *http.Client, jobs int) *downloader {
	if jobs < 1 {
		jobs = 1
	}
	return &downloader{
		client:  client,
		retries: 3,
		backoff: time.Second,
		sem:     make(chan struct{}, jobs),
		seen:    map[string]bool{},
	}
}

func newHTTPClient(proxy string) (*http.Client, error) {
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		MaxIdleConnsPerHost:   8,
	}
	if proxy != "" {
		u, err := URL.Parse(proxy)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("invalid proxy %q, expected proto://ip:port", proxy)
		}
		tr.Proxy = http.ProxyURL(u)
	}
	return &http.Client{Transport: tr}, nil
}

// add queues url to be saved at dest. It blocks while every job is busy.
func (d *downloader) add(url, dest string) {
	if d.seen[dest] {
		return
	}
	d.seen[dest] = true
	if d.urlOnly {
		fmt.Println(url)
		return
	}
	name := filepath.Base(dest)
	if d.update {
		if _, err := os.Stat(dest); err == nil {
			fmt.Println(name + ": already exists")
			d.count(&d.skipped)
			return
		}
	}
	d.wg.Add(1)
	d.sem <- struct{}{}
	go func() {
		defer d.wg.Done()
		defer func() { <-d.sem }()
		if err := d.fetchWithRetry(url, dest); err != nil {
			fmt.Printf("Failed %s: %v\n", name, err)
			d.count(&d.failed)
			return
		}
		fmt.Println("Downloaded " + name)
		d.count(&d.done)
	}()
}

func (d *downloader) count(n *int) {
	d.mu.Lock()
	*n++
	d.mu.Unlock()
}

// wait blocks until every queued download has finished.
func (d *downloader) wait() (done, skipped, failed int) {
	d.wg.Wait()
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.done, d.skipped, d.failed
}

func (d *downloader) fetchWithRetry(url, dest string) error {
	for attempt := 0; ; attempt++ {
		err := d.fetch(url, dest)
		if err == nil {
			return nil
		}
		var se *httpStatusError
		if (errors.As(err, &se) && !se.retryable()) || attempt >= d.retries {
			return err
		}
		time.Sleep(d.backoff << attempt)
	}
}

// fetch downloads url into dest+".part" and renames it to dest only once
// the whole body has arrived, so an interrupted run leaves no file that
// --update would mistake for a finished one.
func (d *downloader) fetch(url, dest string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &httpStatusError{resp.StatusCode}
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && resp.ContentLength >= 0 && n != resp.ContentLength {
		err = fmt.Errorf("got %d of %d bytes", n, resp.ContentLength)
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}
