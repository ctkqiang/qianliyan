# GLOBE

```
qianliyan globe [options]
```

Launch the interactive command deck: alternate screen, orthographic globe, sensor
rail, target inspector and intelligence wire. Requires a TTY. For a single frame
inside a pipe or CI, use `--once`; for synthetic data, use `qianliyan demo`.

## Options

```
  --lat <deg>          camera latitude           (default 24)
  --lon <deg>          camera longitude          (default 45)
  --zoom <0.7-4>       globe magnification        (default 0.95)
  --mode <name>        combat|nvg|flir|crt|god|surv
  --layers <list>      enable only these layers (comma separated)
  --all                enable every layer
  --offline            cache only; no network
  --demo               synthetic data; no network
  --no-boot            skip the acquisition sequence
  --duration <sec>     auto-quit after N seconds
  --bell               ring on new severity-5 events
  --once               render one frame and exit
  --width/--height     frame size for --once
  --plain / --ansi     force plain text or colours
  --svg <path|auto>    write a vector snapshot
```

## Keys

See `qianliyan man keys`. The fastest path: arrows slew, `+/-` zoom, `V` changes
shader, `T` locks the next target, `N` opens the world news wire, `/` opens the
command palette, `?` opens the manual inside the console.

## Notes

- The globe is orthographic and rendered per terminal cell. Zoom > 1 grows the
  sphere past the viewport, which is why the disc silhouette disappears in a
  close-up.
- Aircraft refresh every 15 minutes by default because OpenSky's anonymous quota
  is 400 credits/day. Press `R` when you need a fresh sweep.
- Satellite element sets are cached for six hours; positions are repropagated
  every 30 seconds locally.
- `--offline` still shows cached layers, labelled CACHED.
- The hemisphere view is strategic: civil aircraft and static infrastructure are
  sampled or hidden until you zoom in. The footer shows `PLOT n/total` so the
  difference between tracks held and tracks drawn is always visible.

## Examples

```
qianliyan globe
qianliyan globe --mode nvg --layers aircraft,satellites,seismic
qianliyan globe --lat 50.45 --lon 30.52 --zoom 1.6
qianliyan globe --once --width 140 --height 42 --plain
qianliyan globe --once --svg assets/console.svg --all --demo
```

## Exit codes

0 clean quit · 1 runtime error · 130 interrupted (Ctrl-C).
