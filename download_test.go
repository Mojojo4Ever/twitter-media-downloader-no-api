package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func testDownloader(t *testing.T) *downloader {
	t.Helper()
	c, err := newHTTPClient("")
	if err != nil {
		t.Fatal(err)
	}
	d := newDownloader(c, 2)
	d.backoff = time.Millisecond
	return d
}

func TestDownloadWritesFileWithoutPart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "img", "a.jpg")

	d := testDownloader(t)
	d.add(srv.URL+"/a.jpg", dest)
	done, skipped, failed := d.wait()

	if done != 1 || skipped != 0 || failed != 0 {
		t.Fatalf("got done=%d skipped=%d failed=%d", done, skipped, failed)
	}
	if b, err := os.ReadFile(dest); err != nil || string(b) != "hello" {
		t.Fatalf("file = %q, %v", b, err)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatal(".part file left behind")
	}
}

func TestDownloadRetriesServerErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "a.mp4")

	d := testDownloader(t)
	d.add(srv.URL, dest)
	if done, _, _ := d.wait(); done != 1 {
		t.Fatalf("done = %d, want 1", done)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
}

func TestDownloadDoesNotRetryNotFound(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "a.jpg")

	d := testDownloader(t)
	d.add(srv.URL, dest)
	if _, _, failed := d.wait(); failed != 1 {
		t.Fatalf("failed = %d, want 1", failed)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("file created for a failed download")
	}
}

func TestDownloadTruncatedBodyLeavesNoFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(100))
		w.Write([]byte("short"))
	}))
	defer srv.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "a.mp4")

	d := testDownloader(t)
	d.retries = 0
	d.add(srv.URL, dest)
	if _, _, failed := d.wait(); failed != 1 {
		t.Fatalf("failed = %d, want 1", failed)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("left files behind: %v", entries)
	}
}

func TestUpdateSkipsExistingWithoutRequest(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Write([]byte("new"))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "a.jpg")
	os.WriteFile(dest, []byte("old"), 0o644)

	d := testDownloader(t)
	d.update = true
	d.add(srv.URL, dest)
	if _, skipped, _ := d.wait(); skipped != 1 {
		t.Fatalf("skipped = %d, want 1", skipped)
	}
	if calls != 0 {
		t.Fatalf("made %d requests for an existing file", calls)
	}
}

func TestSameDestinationQueuedOnce(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Write([]byte("x"))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "a.jpg")

	d := testDownloader(t)
	d.add(srv.URL, dest)
	d.add(srv.URL, dest)
	d.wait()
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestInvalidProxyRejected(t *testing.T) {
	if _, err := newHTTPClient("not a proxy"); err == nil {
		t.Fatal("expected an error")
	}
}
