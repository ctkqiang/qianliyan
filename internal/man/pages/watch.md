# WATCH

```
qianliyan watch [--interval <sec>] [--min-severity <1-5>] [--once] [--json]
```

Headless signal watch for servers, cron and wall displays. It refreshes the
enabled layers, derives the intelligence wire and prints only new signals at or
above the severity cutoff. No alternate screen, no TTY required.

## Options

```
  --interval <sec>        refresh cadence (default 120, minimum 30)
  --min-severity <1-5>    alert cutoff (default 3)
  --once                  run one sweep and exit
  --json                  one JSON object per signal (JSON Lines)
  --offline               cached data only
  --demo                  synthetic data (for testing the watcher)
  --bell                  terminal bell per new signal
```

## Output format

```
2026-12-13T00:40:12Z  SEIS  S5  M6.2 — 120 km SSW of ...
2026-12-13T00:41:03Z  CNF   S3  Ukraine War — Russia vs Ukraine
```

With `--json`, each line is a `model.Signal` object with `time`, `layer`,
`entity_id`, `code`, `text` and `severity`.

## Deduplication

A signal is printed once per entity ID for the lifetime of the process. When the
same entity updates (a quake is revised, an alert escalates), the newer severity
is printed again only if it increases.

## Examples

```
qianliyan watch --once --min-severity 4
qianliyan watch --interval 300 --json | tee -a signals.jsonl
qianliyan watch --demo --once --min-severity 1
```

## Exit codes

0 clean exit · 1 runtime error · 130 interrupted.
