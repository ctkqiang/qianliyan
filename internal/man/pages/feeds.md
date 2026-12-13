# FEEDS

```
qianliyan feeds [--json] [--offline] [--timeout <sec>] [--verbose]
```

Probe each source with a full request, measure latency, parse the payload and
report the result. Unlike `layers`, the output is ordered by health: failures and
degraded feeds come first.

## Columns

```
LAYER       STATUS     HTTP-ish result      LATENCY   CACHE   SOURCE
```

- `STATUS` is ACTIVE / CACHED / OFFLINE.
- `LATENCY` is wall-clock time for the fetch, including DNS and TLS.
- `CACHE` is the age of the last good payload on disk, if any.

## Examples

```
qianliyan feeds
qianliyan feeds --json | jq '.[] | select(.status != "ACTIVE")'
qianliyan feeds --offline
```

## Source behaviour

| Source | Known failure mode | Mitigation |
| --- | --- | --- |
| OpenSky | anonymous 400 credits/day | 15-minute refresh + adsb.lol fallback |
| adsb.lol | 250 NM radius cap | 16 regional sweeps |
| CelesTrak | HTTPS blocked on some networks | HTTP fallback, 6h TLE cache |
| NWS | CAP alerts often lack geometry | only mapped alerts are plotted |
| EONET | polygons and points mixed | both unwrapped to a marker |
| USGS | none typically | cache fallback |

A failed probe is not fatal: the layer falls back to the last cached payload and
the command still exits 0. Use `--json` and inspect `status` for automation.
