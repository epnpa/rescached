package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	userAgent   = "rescached/0.1"
	maxBodySize = 4 << 20
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "rescached:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("rescached", flag.ContinueOnError)
	flags.SetOutput(out)
	dir := flags.String("dir", "cache", "directory holding the cached JSON files")
	ttl := flags.Duration("ttl", 10*time.Minute, "how long a response stays fresh")
	target := flags.String("url", "", "fetch this URL and cache the body")
	list := flags.Bool("list", false, "print stored keys, expiry and URL")
	if err := flags.Parse(args); err != nil {
		return err
	}

	cache := NewCache(*ttl)
	restored, err := LoadDir(*dir, time.Now())
	if err != nil {
		return err
	}
	for _, entry := range restored {
		cache.Restore(entry)
	}
	evicted := cache.Evict()

	if *target != "" {
		entry, err := fetch(*target)
		if err != nil {
			return err
		}
		cache.Put(entry.Key, entry.URL, entry.Status, entry.Body)
		fmt.Fprintf(out, "cached %s (%d bytes)\n", entry.URL, len(entry.Body))
	}

	if *list {
		for _, entry := range cache.Snapshot() {
			fmt.Fprintf(out, "%s  %s  %s\n", shortKey(entry.Key), entry.ExpiresAt.Format(time.RFC3339), entry.URL)
		}
	}

	written, err := SaveDir(*dir, cache.Snapshot())
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "entries=%d evicted=%d written=%d dir=%s\n", cache.Len(), evicted, written, *dir)
	return nil
}

func fetch(rawURL string) (*Entry, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, err
	}
	return &Entry{
		Key:    KeyFor(req.Method, rawURL),
		URL:    rawURL,
		Status: resp.StatusCode,
		Body:   body,
	}, nil
}

func shortKey(key string) string {
	if len(key) <= 12 {
		return key
	}
	return key[:12]
}
