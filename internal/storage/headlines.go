package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
)

// Headline cache. Kept outside cache/ so `cache list` only reports the layer
// payloads and never confuses a news envelope with a map feed.
const HeadlineCacheVersion = 1

type HeadlineEnvelope struct {
	Version   int              `json:"version"`
	FetchedAt time.Time        `json:"fetched_at"`
	Items     []model.Headline `json:"items"`
}

func HeadlinePath() string {
	return filepath.Join(Runtime().Root, "headlines.json")
}

func ReadHeadlines() (HeadlineEnvelope, error) {
	raw, err := os.ReadFile(HeadlinePath())
	if err != nil {
		return HeadlineEnvelope{}, err
	}
	var envelope HeadlineEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return HeadlineEnvelope{}, fmt.Errorf("corrupt headlines cache: %w", err)
	}
	if envelope.Version != HeadlineCacheVersion {
		return HeadlineEnvelope{}, fmt.Errorf("headlines cache version %d, want %d", envelope.Version, HeadlineCacheVersion)
	}
	return envelope, nil
}

func WriteHeadlines(envelope HeadlineEnvelope) error {
	envelope.Version = HeadlineCacheVersion
	if _, err := EnsureRuntimeDirs(); err != nil {
		return err
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	path := HeadlinePath()
	temp, err := os.CreateTemp(filepath.Dir(path), "headlines-*.tmp")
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
