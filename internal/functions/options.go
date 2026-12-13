package functions

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// Console flag helpers. The globe and demo commands share one parser because
// their option surface is identical apart from the forced demo source.

type consoleArgs struct {
	Options model.ConsoleOptions
	Once    bool
	Plain   bool
	ANSI    bool
	SVGPath string
	Help    bool
}

func parseConsoleArgs(args []string, forceDemo bool) (consoleArgs, error) {
	parsed := consoleArgs{}
	parsed.Options = model.ConsoleOptions{
		View:   model.DefaultView(),
		Mode:   model.ModeDefault,
		Width:  0,
		Height: 0,
		Seed:   1,
	}
	parsed.Options.Demo = forceDemo
	if forceDemo {
		parsed.Options.NoBoot = false
	}

	for index := 0; index < len(args); index++ {
		name, inline, hasInline := splitFlag(args[index])
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			index++
			return args[index], nil
		}

		switch name {
		case "-h", "--help":
			parsed.Help = true
		case "--lat":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			latitude, err := strconv.ParseFloat(raw, 64)
			if err != nil || latitude < -90 || latitude > 90 {
				return parsed, fmt.Errorf("--lat must be between -90 and 90")
			}
			parsed.Options.View.Lat = latitude
		case "--lon":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			longitude, err := strconv.ParseFloat(raw, 64)
			if err != nil || longitude < -180 || longitude > 180 {
				return parsed, fmt.Errorf("--lon must be between -180 and 180")
			}
			parsed.Options.View.Lon = longitude
		case "--zoom":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			zoom, err := strconv.ParseFloat(raw, 64)
			if err != nil || zoom < 0.7 || zoom > 4 {
				return parsed, fmt.Errorf("--zoom must be between 0.7 and 4")
			}
			parsed.Options.View.Zoom = zoom
		case "--mode", "--theme":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			mode, err := parseDisplayMode(raw)
			if err != nil {
				return parsed, err
			}
			parsed.Options.Mode = mode
		case "--layers":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			layers, err := parseLayerSpec(raw)
			if err != nil {
				return parsed, err
			}
			parsed.Options.Layers = layers
		case "--all":
			parsed.Options.Layers = allLayerIDs()
		case "--offline":
			parsed.Options.Offline = true
		case "--demo":
			parsed.Options.Demo = true
			parsed.Options.Offline = true
		case "--live":
			parsed.Options.Demo = false
			parsed.Options.Offline = false
		case "--no-boot":
			parsed.Options.NoBoot = true
		case "--boot":
			parsed.Options.NoBoot = false
		case "--once":
			parsed.Once = true
			parsed.Options.Once = true
		case "--plain":
			parsed.Plain = true
		case "--ansi":
			parsed.ANSI = true
		case "--svg":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			parsed.SVGPath = raw
		case "--width":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			width, err := strconv.Atoi(raw)
			if err != nil || width < 24 || width > 400 {
				return parsed, fmt.Errorf("--width must be between 24 and 400")
			}
			parsed.Options.Width = width
		case "--height":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			height, err := strconv.Atoi(raw)
			if err != nil || height < 10 || height > 160 {
				return parsed, fmt.Errorf("--height must be between 10 and 160")
			}
			parsed.Options.Height = height
		case "--duration":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			seconds, err := strconv.Atoi(raw)
			if err != nil || seconds < 1 {
				return parsed, fmt.Errorf("--duration must be a positive number of seconds")
			}
			parsed.Options.Duration = time.Duration(seconds) * time.Second
		case "--refresh":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			seconds, err := strconv.Atoi(raw)
			if err != nil || seconds < 5 {
				return parsed, fmt.Errorf("--refresh must be at least 5 seconds")
			}
			parsed.Options.Refresh = time.Duration(seconds) * time.Second
		case "--seed":
			raw, err := value()
			if err != nil {
				return parsed, err
			}
			seed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return parsed, fmt.Errorf("--seed must be an integer")
			}
			parsed.Options.Seed = seed
		case "--bell":
			parsed.Options.Bell = true
		case "--rotate":
			parsed.Options.View.AutoRotate = true
		case "--no-rotate":
			parsed.Options.View.AutoRotate = false
		case "--verbose":
			// handled globally by the app; accepted here for symmetry
		default:
			if strings.HasPrefix(name, "-") {
				return parsed, fmt.Errorf("unknown option %s", name)
			}
			return parsed, fmt.Errorf("unexpected argument %q", args[index])
		}
	}

	if parsed.Options.Demo {
		parsed.Options.Offline = true
	}
	if parsed.Options.Mode == "" {
		parsed.Options.Mode = model.ModeDefault
	}
	return parsed, nil
}

// splitFlag supports both "--flag value" and "--flag=value".
func splitFlag(arg string) (name, value string, inline bool) {
	if index := strings.Index(arg, "="); index > 0 && strings.HasPrefix(arg, "-") {
		return arg[:index], arg[index+1:], true
	}
	return arg, "", false
}

func parseLayerSpec(spec string) ([]model.LayerID, error) {
	fields := strings.FieldsFunc(spec, func(char rune) bool {
		return char == ',' || char == ' '
	})
	if len(fields) == 0 {
		return nil, fmt.Errorf("--layers needs at least one layer")
	}
	layers := make([]model.LayerID, 0, len(fields))
	for _, field := range fields {
		def, ok := matchLayer(field)
		if !ok {
			return nil, fmt.Errorf("unknown layer %q (see `qianliyan layers --help`)", field)
		}
		layers = append(layers, def.ID)
	}
	return layers, nil
}

func matchLayer(query string) (model.LayerDef, bool) {
	normalized := strings.ToLower(strings.TrimSpace(query))
	for _, def := range model.DefaultLayers() {
		candidates := []string{
			strings.ToLower(string(def.ID)),
			strings.ToLower(def.Short),
			strings.ToLower(def.Label),
			strings.ReplaceAll(strings.ToLower(def.Label), " ", ""),
		}
		for _, candidate := range candidates {
			if candidate == normalized {
				return def, true
			}
		}
	}
	return model.LayerDef{}, false
}

func allLayerIDs() []model.LayerID {
	defs := model.DefaultLayers()
	layers := make([]model.LayerID, 0, len(defs))
	for _, def := range defs {
		layers = append(layers, def.ID)
	}
	return layers
}

func parseDisplayMode(raw string) (model.DisplayMode, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "DEFAULT", "COMBAT", "NORMAL":
		return model.ModeDefault, nil
	case "NVG":
		return model.ModeNVG, nil
	case "FLIR":
		return model.ModeFLIR, nil
	case "CRT":
		return model.ModeCRT, nil
	case "GOD":
		return model.ModeGOD, nil
	case "SURV", "SURVEILLANCE":
		return model.ModeSurv, nil
	}
	return "", fmt.Errorf("unknown shader %q (combat, nvg, flir, crt, god, surv)", raw)
}
