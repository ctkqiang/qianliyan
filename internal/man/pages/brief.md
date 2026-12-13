# BRIEF

```
qianliyan brief [--offline|--demo] [--out <path|auto>] [--json] [--all]
```

Turn the current picture into a shareable intelligence brief. The Markdown
report includes the situation, the sensor stack with status and age, the target
lock, the severity-3+ wire and full source attribution. JSON is the same payload
with stable field names.

## Options

```
  --offline          use cached payloads only
  --demo             synthetic data, clearly labelled
  --out <path>       write to a file; "auto" lands in ~/.qianliyan/reports
  --json             emit the machine-readable payload
  --all              enable every layer
  --min-severity <n> wire cutoff (default 3)
```

## Examples

```
qianliyan brief
qianliyan brief --out auto
qianliyan brief --offline --out /tmp/sitrep.md
qianliyan brief --json | jq '.layers[] | {layer: .Def.ID, count: (.Entities|length)}'
```

## Structure

1. Situation (AO, link state, track count, derived DEFCON)
2. Sensor stack table
3. Target lock (if any)
4. Intelligence wire (top 40)
5. Sources & caveats

The derived DEFCON is a HUD device computed from open-source event severity. It
is not an official alert level and the report says so.
