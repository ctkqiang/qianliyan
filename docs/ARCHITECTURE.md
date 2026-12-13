# Architecture

QIANLIYAN follows PwnCamera's structure because that structure has already
proved it can carry a large, single-binary terminal tool: a thin entry point, a
command registry, one file per command, shared output primitives, embedded
knowledge, and tests that exercise the real binary.

## Package map

| PwnCamera | QIANLIYAN | Responsibility |
| --- | --- | --- |
| `main.go`, `cmd/pwncamera` | `main.go`, `cmd/qianliyan` | one-line entry points into `internal/app` |
| `internal/app` | `internal/app` | command registry, global flags, banner policy |
| `internal/functions` | `internal/functions` | one file per CLI command (`globe.go`, `layers.go`, …) |
| `internal/constants` | `internal/constants` | identity, colours, directories, defaults |
| `internal/model` | `internal/model` | entities, layers, view state, options |
| `internal/network/onvif`, `rtsp` | `internal/network/feeds` | protocol/API clients and parsers |
| `internal/storage` | `internal/storage` | runtime paths, cache, catalogs, flight log |
| `internal/data` | `internal/data` | embedded knowledge (mask + catalogs) |
| `internal/man` | `internal/man` | embedded manual pages |
| `internal/utilities` | `internal/utilities` | colour, layout, tables, logging, terminal |
| `internal/version` | `internal/version` | build provenance |
| `tests/` | `tests/` | integration tests + CLI smoke |
| `makefile`, `.github/workflows` | same | build/check/release conventions |

Three packages are new because a TUI has concerns a camera CLI does not:

| Package | Why |
| --- | --- |
| `internal/tui` | alternate screen, raw input, canvas, globe, HUD, themes |
| `internal/geo` | orthographic projection, great-circle math, TLE/J2 propagation |
| `internal/pipeline` | shared layer state machine so the TUI and CLI agree on ACTIVE/CACHED/OFFLINE |
| `internal/report` | shared Markdown/JSON brief for the TUI and `brief` |

## Request / render flow

```text
feeds.Fetcher ──► feeds.Sync ──► pipeline.Apply ──► []model.LayerState
                                                    │
                     ┌──────────────────────────────┼─────────────────────┐
                     ▼                              ▼                     ▼
              tui.RenderFrame                  report.Brief          feeds.BuildWire
              (pure function)                  (Markdown/JSON)       (severity-ranked)
                     │
        ┌────────────┴────────────┐
        ▼                         ▼
  tui.Screen (live)         Canvas.SVG (--once / S key)
```

`RenderFrame` takes a `tui.FrameState` and returns a `Canvas`; it reads no clock,
no filesystem and no network. That is why the same renderer produces the live
deck, the one-shot `--once` frame, the SVG screenshot and the golden tests.

## Design decisions

- **Standard library only.** A terminal tool should not need a module cache to
  run. The alternative — Bubble Tea — was rejected because it would add a
  dependency tree for a fairly small raw-mode + canvas layer.
- **Canvas, not fmt.Print.** Every panel writes to a shared cell buffer with
  clipping. Rendering is a pure function; the screen writer diffs rows and only
  emits changed lines. This is what keeps a 10 FPS globe cheap over SSH.
- **Cell grid, not image protocols.** Truecolor half-block/sixel assumptions
  break in tmux, screen, Termux and Windows Terminal. A per-cell orthographic
  sample works everywhere a UTF-8 terminal exists.
- **Cache with visible provenance.** A stale payload is never shown as live.
  `CACHED`/`OFFLINE` are first-class states in the model, not a toast.
- **Embedded reference data.** A copied binary must work with no network and no
  data directory. 32 KB of land mask plus 200 KB of catalogs is a good trade.
- **Two entry points, one implementation.** Root `main.go` and
  `cmd/qianliyan/main.go` both call `internal/app.Run`, so
  `go install …/qianliyan@latest` and `go install ./cmd/qianliyan` cannot drift.

## State ownership

- `internal/tui.App` owns the event loop, layer selection, target lock and feed
  scheduler. Feed goroutines only send `model.FeedResult` on a channel; they
  never touch the UI.
- `internal/pipeline` owns status transitions and cache fallback semantics.
- `internal/storage` owns file paths and atomic writes.
- `internal/geo` and `internal/data` are pure and testable without a TTY.

## Testing strategy

- Pure math (projection, TLE) and pure renderer tests do not need a terminal.
- The CLI smoke script builds the real binary and asserts user-visible strings,
  exit codes and JSON shape.
- The PTY test used during development launches the actual alternate screen and
  sends keys; it verified enter/leave, cursor restore, snapshot and brief export.
- CI runs the renderer at 24×10 through 200×60 so narrow-terminal regressions
  are caught before a screenshot is generated.
