package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
)

// Layer cache.
//
// Live feeds are rate-limited and sometimes unreachable. A cached payload keeps
// the globe populated (clearly labelled CACHED) instead of going black, and it
// lets `--offline` demos work on a plane. The envelope carries the fetch time
// and source so stale data is never mistaken for live data.

const CacheVersion = 2

// CacheEnvelope is the on-disk schema. Bump CacheVersion on incompatible
// changes; older files are ignored rather than half-parsed.
type CacheEnvelope struct {
	Version   int            `json:"version"`
	Layer     model.LayerID  `json:"layer"`
	FetchedAt time.Time      `json:"fetched_at"`
	Source    string         `json:"source"`
	Entities  []model.Entity `json:"entities"`
}

// CacheEntry summarises one cached layer for `cache list`.
type CacheEntry struct {
	Layer     string    `json:"layer"`
	FetchedAt time.Time `json:"fetched_at"`
	Count     int       `json:"count"`
	Bytes     int64     `json:"bytes"`
	Path      string    `json:"path"`
}

// ReadCache loads a layer envelope. A missing file returns os.ErrNotExist so
// callers can distinguish "never fetched" from "corrupt cache".
func ReadCache(layer model.LayerID) (CacheEnvelope, error) {
	path := CachePath(string(layer))
	raw, err := os.ReadFile(path)
	if err != nil {
		return CacheEnvelope{}, err
	}
	var envelope CacheEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return CacheEnvelope{}, fmt.Errorf("corrupt cache %s: %w", path, err)
	}
	if envelope.Version != CacheVersion {
		return CacheEnvelope{}, fmt.Errorf("cache %s has version %d, want %d", path, envelope.Version, CacheVersion)
	}
	return envelope, nil
}

// WriteCache persists a payload atomically: temp file in the same directory,
// fsync, rename. A crash mid-write cannot leave a truncated JSON document that
// breaks the next launch.
func WriteCache(envelope CacheEnvelope) error {
	envelope.Version = CacheVersion
	if _, err := EnsureRuntimeDirs(); err != nil {
		return err
	}

	encoded, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	path := CachePath(string(envelope.Layer))
	temp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(constants.FILE_PERMISSION); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(encoded); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

// IsFresh reports whether the envelope is younger than ttl.
func IsFresh(envelope CacheEnvelope, ttl time.Duration) bool {
	if ttl <= 0 {
		return false
	}
	return time.Since(envelope.FetchedAt) <= ttl
}

// ListCache enumerates cached layers newest first.
func ListCache() ([]CacheEntry, error) {
	runtime := Runtime()
	entries, err := os.ReadDir(runtime.Cache)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	list := make([]CacheEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(runtime.Cache, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var envelope CacheEnvelope
		if json.Unmarshal(raw, &envelope) != nil {
			continue
		}
		list = append(list, CacheEntry{
			Layer:     strings.TrimSuffix(entry.Name(), ".json"),
			FetchedAt: envelope.FetchedAt,
			Count:     len(envelope.Entities),
			Bytes:     info.Size(),
			Path:      path,
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].FetchedAt.After(list[j].FetchedAt) })
	return list, nil
}

// ClearCache removes every cached layer and returns the number deleted.
func ClearCache() (int, error) {
	runtime := Runtime()
	entries, err := os.ReadDir(runtime.Cache)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	removed := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if err := os.Remove(filepath.Join(runtime.Cache, entry.Name())); err == nil {
			removed++
		}
	}
	return removed, nil
}

// CacheBytes returns the total size of cached payloads.
func CacheBytes() int64 {
	entries, err := ListCache()
	if err != nil {
		return 0
	}
	var total int64
	for _, entry := range entries {
		total += entry.Bytes
	}
	return total
}
