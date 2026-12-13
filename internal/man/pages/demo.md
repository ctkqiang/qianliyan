# DEMO

```
qianliyan demo [options]
```

Run the console with deterministic synthetic data. No network, no cache, no API
keys. Every record is marked `DEMO` in the inspector and the header carries a
`DEMO` flag, so screenshots cannot be mistaken for live intelligence.

When stdout is not a TTY, `demo` renders a single frame automatically, which is
what the tests and the README use.

## Options

Same as `globe`, plus:

```
  --seed <int>         synthetic data seed (default 1)
  --once               render one frame and exit
  --width/--height     frame size for --once
  --svg <path|auto>    write a vector snapshot
```

## What is synthetic

- 90 aircraft around real airport coordinates with plausible callsigns
- 24 satellites across LEO/MEO/GEO/HEO
- 12 earthquakes on the Ring of Fire
- 8 natural hazards and 8 severe weather alerts
- ports, cameras and airports are sampled; bases, conflicts and no-go zones are full

## Examples

```
qianliyan demo
qianliyan demo --mode flir
qianliyan demo --once --width 132 --height 40 --plain
qianliyan demo --once --svg /tmp/qianliyan-demo.svg --all
```

## Why it exists

Public feeds fail, rate-limit and go down. A console that cannot be demonstrated
offline is not operable. Demo mode also gives the renderer a stable input for
golden tests.
