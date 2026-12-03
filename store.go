package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SaveDir writes every entry to <dir>/<key>.json and returns the file count.
func SaveDir(dir string, entries []Entry) (int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	written := 0
	for _, entry := range entries {
		if entry.Key == "" {
			continue
		}
		data, err := json.MarshalIndent(entry, "", "  ")
		if err != nil {
			return written, err
		}
		path := filepath.Join(dir, entry.Key+".json")
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}

// LoadDir reads *.json entries from dir and skips the ones already expired.
func LoadDir(dir string, now time.Time) ([]Entry, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	loaded := make([]Entry, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return loaded, err
		}
		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			continue
		}
		if entry.Key == "" || !now.Before(entry.ExpiresAt) {
			continue
		}
		if !strings.HasSuffix(path, entry.Key+".json") {
			continue
		}
		loaded = append(loaded, entry)
	}
	return loaded, nil
}
