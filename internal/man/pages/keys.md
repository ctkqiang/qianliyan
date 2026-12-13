# KEYS

Complete keyboard map for `qianliyan globe` and `qianliyan demo`.

## Global

| Key | Action |
| --- | --- |
| `Q` / `Ctrl-C` | abort console |
| `?` / `F1` | operator manual overlay |
| `TAB` | cycle focus: globe → sensors → wire |
| `SHIFT-TAB` | cycle focus backwards |
| `ESC` | close overlay / release target / return to globe |
| `/` or `:` | command palette |
| `G` | command palette prefilled with `goto ` |
| `B` | replay boot sequence |
| `N` | world news wire overlay |

## Globe

| Key | Action |
| --- | --- |
| `↑ ↓ ← →` | slew 2° (SHIFT for 0.5°) |
| `+` / `-` | zoom in/out (0.7 – 4.0) |
| `SPACE` | toggle auto-orbit |
| `0` | reset view to 0N 20E |
| `V` | cycle shader |
| `1` … `9` | toggle sensor layer by index |
| `T` / `SHIFT-T` | lock next / previous target |
| `ENTER` | lock next target |
| `F` | follow locked target |
| `C` | centre on locked target or hottest signal |
| `R` / `SHIFT-R` | sync selected layer / all live layers |
| `P` | pause feed refreshes |
| `S` | write an SVG snapshot |
| `E` | export a Markdown brief |
| `O` | open the target's source URL in a browser |

## Sensor rail (TAB until focus)

| Key | Action |
| --- | --- |
| `↑ ↓` | move selection |
| `SPACE` | enable/disable layer |
| `ENTER` | lock the layer's highest-severity track |
| `R` | sync the selected layer |

## Wire

| Key | Action |
| --- | --- |
| `↑ ↓` | move through signals |
| `PGUP` / `PGDN` | page |
| `ENTER` | lock the signal's entity on the globe |
| `C` | centre on the signal |

## News wire

| Key | Action |
| --- | --- |
| `N` | open / close the wire |
| `↑ ↓` | move through headlines |
| `PGUP` / `PGDN` | page |
| `ENTER` / `O` | open the article in a browser |
| `R` | refresh headlines |
| `ESC` | close |

## Command palette

| Command | Effect |
| --- | --- |
| `goto 51.5 -0.12` | move the camera |
| `zoom 2.4` | set magnification |
| `layer aircraft off` | toggle a layer |
| `mode nvg` | change shader |
| `target <query>` | lock by label or ID |
| `follow on/off` | follow the locked target |
| `refresh all` | sync live layers |
| `snapshot`, `export` | write SVG / Markdown |
| `open` | open the target URL |
| `news` | open the world news wire |
| `pause`, `resume` | freeze feed refreshes |
| `help`, `quit` | overlays / exit |

## Terminal notes

Raw mode is applied with POSIX `stty` (or Windows console modes). The alternate
screen is restored on quit, error and signal. If the process is killed with
`SIGKILL`, run `stty sane` to recover the shell.
