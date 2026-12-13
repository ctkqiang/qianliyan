# CACHE

```
qianliyan cache <status|list|show|clear|path> [layer]
```

Inspect the layer cache under `~/.qianliyan/cache`. Cache files are JSON
envelopes: version, layer, fetch time, source and entities. Writes are atomic
(temp file + fsync + rename), so an interrupted fetch cannot corrupt the file.

## Actions

| Action | Purpose |
| --- | --- |
| status | root, cache path, entry count, total bytes |
| list | table of cached layers, newest first |
| show <layer> | envelope metadata + first 20 entities |
| clear | delete every cached JSON file |
| path | print the cache directory (script friendly) |

## Examples

```
qianliyan cache status
qianliyan cache list
qianliyan cache show seismic
qianliyan cache clear
```

## Environment

`QIANLIYAN_HOME` relocates the entire runtime tree, including the cache. This is
used by tests and by Termux users who want data on shared storage.

## Notes

- A missing cache is not an error; `cache list` prints an empty state.
- Cache files are mode 0600; they can contain precise event coordinates but no
  credentials (the tool has no credentials to store).
- Clearing the cache only affects offline resilience, never the live feeds.
