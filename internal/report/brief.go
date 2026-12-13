// Package report builds the operator brief in Markdown or JSON. It is shared by
// `qianliyan brief` and the TUI's E key, so both exports have identical
// structure and attribution.
package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Brief is the export payload.
type Brief struct {
	Generated time.Time          `json:"generated"`
	Version   string             `json:"version"`
	View      model.View         `json:"view"`
	Mode      model.DisplayMode  `json:"mode"`
	Offline   bool               `json:"offline"`
	Demo      bool               `json:"demo"`
	Layers    []model.LayerState `json:"layers"`
	Signals   []model.Signal     `json:"signals"`
	Headlines []model.Headline   `json:"headlines,omitempty"`
	Selected  *model.Entity      `json:"selected,omitempty"`
}

// Markdown renders the human-readable brief.
func Markdown(brief Brief) string {
	var builder strings.Builder
	builder.WriteString("# QIANLIYAN // 千里眼 — ISR Brief\n\n")
	builder.WriteString(fmt.Sprintf("_Generated %s UTC · %s · shader %s_\n\n",
		brief.Generated.UTC().Format("2006-01-02 15:04:05"),
		constants.VersionLabel(), brief.Mode))

	tracks, active, total := 0, 0, 0
	for _, layer := range brief.Layers {
		if !layer.Enabled {
			continue
		}
		total++
		tracks += layer.Count()
		if layer.Healthy() {
			active++
		}
	}
	defcon := defcon(brief.Layers)

	builder.WriteString("## Situation\n\n")
	builder.WriteString(fmt.Sprintf("- **Area of interest:** %.2f°, %.2f° (zoom %.2f)\n", brief.View.Lat, brief.View.Lon, brief.View.Zoom))
	builder.WriteString(fmt.Sprintf("- **Sensor link:** %d/%d enabled layers healthy\n", active, total))
	builder.WriteString(fmt.Sprintf("- **Tracks on globe:** %s\n", utilities.HumanInt(tracks)))
	builder.WriteString(fmt.Sprintf("- **DEFCON (derived):** %d — computed from open-source event severity, not an official alert level\n", defcon))
	if brief.Demo {
		builder.WriteString("- **DATA MODE:** DEMO — synthetic records, not live intelligence\n")
	} else if brief.Offline {
		builder.WriteString("- **DATA MODE:** OFFLINE — cache only\n")
	}
	builder.WriteString("\n")

	builder.WriteString("## Sensor stack\n\n")
	builder.WriteString("| Layer | Status | Tracks | Source | Age |\n")
	builder.WriteString("| --- | --- | ---: | --- | --- |\n")
	for _, layer := range brief.Layers {
		age := "—"
		if !layer.LastSuccess.IsZero() {
			age = utilities.FormatAge(time.Since(layer.LastSuccess))
		}
		status := string(layer.Status)
		if !layer.Enabled {
			status = "STANDBY"
		}
		builder.WriteString(fmt.Sprintf("| %s | %s | %d | %s | %s |\n",
			escapeMarkdown(layer.Def.Label), status, layer.Count(),
			escapeMarkdown(compactSource(layer)), age))
	}
	builder.WriteString("\n")

	if brief.Selected != nil {
		entity := brief.Selected
		builder.WriteString("## Target lock\n\n")
		builder.WriteString(fmt.Sprintf("**%s** — %s\n\n", escapeMarkdown(entity.Label), escapeMarkdown(string(entity.Kind))))
		builder.WriteString(fmt.Sprintf("- Position: %.4f, %.4f\n", entity.Lat, entity.Lon))
		if entity.Altitude > 0 {
			builder.WriteString(fmt.Sprintf("- Altitude: %.0f m\n", entity.Altitude))
		}
		if entity.Speed > 0 {
			builder.WriteString(fmt.Sprintf("- Speed: %.0f kt · heading %.0f°\n", entity.Speed, entity.Heading))
		}
		if entity.Magnitude > 0 {
			builder.WriteString(fmt.Sprintf("- Magnitude: %.1f\n", entity.Magnitude))
		}
		if entity.Detail != "" {
			builder.WriteString(fmt.Sprintf("- Detail: %s\n", escapeMarkdown(entity.Detail)))
		}
		if entity.URL != "" {
			builder.WriteString(fmt.Sprintf("- Source: %s\n", entity.URL))
		}
		keys := make([]string, 0, len(entity.Meta))
		for key := range entity.Meta {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			builder.WriteString(fmt.Sprintf("- %s: %s\n", key, escapeMarkdown(entity.Meta[key])))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("## Intelligence wire\n\n")
	if len(brief.Signals) == 0 {
		builder.WriteString("_No active severity 3+ signals._\n\n")
	} else {
		builder.WriteString("| Time (UTC) | Layer | Sev | Signal |\n")
		builder.WriteString("| --- | --- | ---: | --- |\n")
		limit := len(brief.Signals)
		if limit > 40 {
			limit = 40
		}
		for _, signal := range brief.Signals[:limit] {
			builder.WriteString(fmt.Sprintf("| %s | %s | %d | %s |\n",
				signal.Time.UTC().Format("15:04"), signal.Code, signal.Severity,
				escapeMarkdown(signal.Text)))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("## World news wire\n\n")
	if len(brief.Headlines) == 0 {
		builder.WriteString("_No headlines in the current envelope._\n\n")
	} else {
		builder.WriteString("| Time (UTC) | Source | Category | Headline |\n")
		builder.WriteString("| --- | --- | --- | --- |\n")
		limit := len(brief.Headlines)
		if limit > 12 {
			limit = 12
		}
		for _, headline := range brief.Headlines[:limit] {
			builder.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
				utilities.FormatHeadlineTime(headline.Published), escapeMarkdown(headline.Source),
				escapeMarkdown(headline.Category), escapeMarkdown(headline.Title)))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("## Sources & caveats\n\n")
	for _, def := range model.DefaultLayers() {
		url := def.SourceURL
		if url == "" {
			url = "embedded catalog"
		}
		builder.WriteString(fmt.Sprintf("- **%s** — %s · %s\n", def.Label, def.Source, url))
	}
	builder.WriteString("\n")
	builder.WriteString("> Public open-source data only. Positions are display-grade, not targeting-grade. ")
	builder.WriteString("Live layers fall back to the last cached payload when a source is unavailable and are labelled CACHED/OFFLINE.\n")
	return builder.String()
}

// JSON renders the machine-readable brief.
func JSON(brief Brief) ([]byte, error) {
	return json.MarshalIndent(brief, "", "  ")
}

// Write saves the Markdown brief. Path empty or "auto" lands in reports/.
func Write(path string, brief Brief) (string, error) {
	if _, err := storage.EnsureRuntimeDirs(); err != nil {
		return "", err
	}
	resolved, _ := storage.ReportPath(path)
	if directory := filepath.Dir(resolved); directory != "" {
		if err := os.MkdirAll(directory, constants.DIR_PERMISSION); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(resolved, []byte(Markdown(brief)), constants.FILE_PERMISSION); err != nil {
		return "", err
	}
	return resolved, nil
}

func compactSource(layer model.LayerState) string {
	source := layer.Source
	if source == "" {
		source = layer.Def.Source
	}
	if source == "" {
		return "embedded"
	}
	return source
}

func defcon(layers []model.LayerState) int {
	critical := 0
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			if entity.SeverityRank() >= 5 {
				critical++
			}
		}
	}
	switch {
	case critical >= 12:
		return 1
	case critical >= 6:
		return 2
	case critical >= 3:
		return 3
	case critical >= 1:
		return 4
	default:
		return 5
	}
}

func escapeMarkdown(text string) string {
	text = strings.ReplaceAll(text, "|", "\\|")
	text = strings.ReplaceAll(text, "\n", " ")
	return text
}
