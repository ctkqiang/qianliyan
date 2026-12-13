package functions

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const cacheUsage = `Usage: qianliyan cache <status|list|show|clear|path> [layer] [--json]

Inspect the layer cache at ~/.qianliyan/cache.

Actions:
  status            paths, entry count and total bytes
  list              cached layers, newest first
  show <layer>      envelope metadata and first 20 entities
  clear             delete all cached payloads
  path              print the cache directory

Examples:
  qianliyan cache status
  qianliyan cache list
  qianliyan cache show seismic
  qianliyan cache clear`

// Cache implements `qianliyan cache`.
func Cache(args []string) error {
	jsonOutput := false
	filtered := make([]string, 0, len(args))
	for _, argument := range args {
		switch argument {
		case "--json":
			jsonOutput = true
		case "-h", "--help":
			printUsage(cacheUsage)
			return nil
		default:
			filtered = append(filtered, argument)
		}
	}

	action := "status"
	if len(filtered) > 0 {
		action = filtered[0]
	}
	runtime := storage.Runtime()

	switch action {
	case "path":
		utilities.Println(runtime.Cache)
		return nil

	case "status":
		entries, err := storage.ListCache()
		if err != nil {
			return err
		}
		if jsonOutput {
			payload := map[string]any{
				"root": runtime.Root, "cache": runtime.Cache,
				"entries": len(entries), "bytes": storage.CacheBytes(),
			}
			encoded, _ := json.MarshalIndent(payload, "", "  ")
			utilities.Println(string(encoded))
			return nil
		}
		utilities.Heading("CACHE", runtime.Cache)
		utilities.KeyValues([]utilities.KeyValue{
			{Key: "Root", Value: runtime.Root},
			{Key: "Entries", Value: fmt.Sprintf("%d", len(entries))},
			{Key: "Size", Value: humanBytes(storage.CacheBytes())},
			{Key: "Policy", Value: "atomic writes · 0600 · labelled CACHED in the console"},
			{Key: "Reset", Value: "qianliyan cache clear"},
		})
		return nil

	case "list":
		entries, err := storage.ListCache()
		if err != nil {
			return err
		}
		if jsonOutput {
			encoded, _ := json.MarshalIndent(entries, "", "  ")
			utilities.Println(string(encoded))
			return nil
		}
		utilities.Heading("CACHED LAYERS", fmt.Sprintf("%d files · %s", len(entries), humanBytes(storage.CacheBytes())))
		rows := make([][]string, 0, len(entries))
		for _, entry := range entries {
			rows = append(rows, []string{
				entry.Layer, fmt.Sprintf("%d", entry.Count),
				entry.FetchedAt.UTC().Format("2006-01-02 15:04:05Z"),
				utilities.FormatAge(time.Since(entry.FetchedAt)), humanBytes(entry.Bytes),
			})
		}
		utilities.ColoredTable("", []string{"LAYER", "TRACKS", "FETCHED UTC", "AGE", "SIZE"},
			[]func(string) string{utilities.Bold, nil, utilities.Dim, utilities.Dim, utilities.Dim}, rows)
		if len(entries) == 0 {
			utilities.Println(utilities.Dim("  Cache is empty. Run `qianliyan layers` or open the console."))
		}
		return nil

	case "show":
		if len(filtered) < 2 {
			return fmt.Errorf("cache show needs a layer id")
		}
		layer := filtered[1]
		envelope, err := storage.ReadCache(model.LayerID(layer))
		if err != nil {
			return fmt.Errorf("read cache: %w", err)
		}
		utilities.Heading("CACHE ENVELOPE", layer)
		utilities.KeyValues([]utilities.KeyValue{
			{Key: "Layer", Value: string(envelope.Layer)},
			{Key: "Fetched", Value: envelope.FetchedAt.UTC().Format(time.RFC3339)},
			{Key: "Source", Value: envelope.Source},
			{Key: "Tracks", Value: fmt.Sprintf("%d", len(envelope.Entities))},
			{Key: "Version", Value: fmt.Sprintf("%d", envelope.Version)},
		})
		limit := len(envelope.Entities)
		if limit > 20 {
			limit = 20
		}
		rows := make([][]string, 0, limit)
		for _, entity := range envelope.Entities[:limit] {
			rows = append(rows, []string{
				entity.Label, fmt.Sprintf("%.3f", entity.Lat), fmt.Sprintf("%.3f", entity.Lon),
				fmt.Sprintf("%d", entity.SeverityRank()), string(entity.Kind),
			})
		}
		utilities.ColoredTable("", []string{"LABEL", "LAT", "LON", "SEV", "KIND"}, nil, rows)
		if len(envelope.Entities) > limit {
			utilities.Println(utilities.Dim(fmt.Sprintf("  … %d more", len(envelope.Entities)-limit)))
		}
		return nil

	case "clear":
		removed, err := storage.ClearCache()
		if err != nil {
			return err
		}
		if jsonOutput {
			utilities.Printf("{\"removed\":%d}\n", removed)
			return nil
		}
		if removed == 0 {
			utilities.Info("Cache already empty")
			return nil
		}
		utilities.Success("Removed %d cached payloads", removed)
		return nil

	default:
		return fmt.Errorf("unknown cache action %q (status|list|show|clear|path)", action)
	}
}
