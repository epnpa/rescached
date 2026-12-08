package main

import (
	"path/filepath"
	"testing"
	"time"
)

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func TestKeyForIsStable(t *testing.T) {
	first := KeyFor("GET", "http://127.0.0.1:8080/zen")
	second := KeyFor("GET", "http://127.0.0.1:8080/zen")
	if first != second {
		t.Fatalf("key changed between calls: %s != %s", first, second)
	}
	if KeyFor("POST", "http://127.0.0.1:8080/zen") == first {
		t.Fatal("method should take part in the key")
	}
	if len(first) != 64 {
		t.Fatalf("expected a 64 char hex key, got %d", len(first))
	}
}

func TestGetRespectsTTL(t *testing.T) {
	base := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	cache := NewCache(time.Minute)
	cache.now = fixedClock(base)
	cache.Put("k1", "http://127.0.0.1:8080/a", 200, []byte(`{"ok":true}`))

	if _, err := cache.Get("k1"); err != nil {
		t.Fatalf("entry should be fresh: %v", err)
	}
	cache.now = fixedClock(base.Add(61 * time.Second))
	if _, err := cache.Get("k1"); err != ErrExpired {
		t.Fatalf("expected ErrExpired, got %v", err)
	}
	if _, err := cache.Get("nope"); err != ErrMiss {
		t.Fatalf("expected ErrMiss, got %v", err)
	}
}

func TestEvictDropsStaleEntries(t *testing.T) {
	base := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	cache := NewCache(time.Minute)
	cache.now = fixedClock(base)
	cache.Put("old", "http://127.0.0.1:8080/old", 200, []byte(`{}`))
	cache.now = fixedClock(base.Add(90 * time.Second))
	cache.Put("new", "http://127.0.0.1:8080/new", 200, []byte(`{}`))

	if dropped := cache.Evict(); dropped != 1 {
		t.Fatalf("expected 1 eviction, got %d", dropped)
	}
	if cache.Len() != 1 {
		t.Fatalf("expected 1 entry left, got %d", cache.Len())
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	cache := NewCache(time.Hour)
	cache.now = fixedClock(base)
	cache.Put("abc123", "http://127.0.0.1:8080/zen", 200, []byte(`{"zen":"keep it small"}`))

	written, err := SaveDir(dir, cache.Snapshot())
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}
	if written != 1 {
		t.Fatalf("expected 1 file, got %d", written)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "abc123.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected abc123.json on disk, got %v (err %v)", matches, err)
	}

	loaded, err := LoadDir(dir, base.Add(time.Minute))
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(loaded) != 1 || string(loaded[0].Body) != `{"zen":"keep it small"}` {
		t.Fatalf("unexpected load result: %+v", loaded)
	}
}

func TestLoadSkipsExpired(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	cache := NewCache(time.Minute)
	cache.now = fixedClock(base)
	cache.Put("gone", "http://127.0.0.1:8080/gone", 200, []byte(`{}`))
	if _, err := SaveDir(dir, cache.Snapshot()); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	loaded, err := LoadDir(dir, base.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(loaded) != 0 {
		t.Fatalf("expired entry should be skipped, got %d", len(loaded))
	}
}
