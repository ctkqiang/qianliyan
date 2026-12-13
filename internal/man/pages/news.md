# NEWS

```
qianliyan news [--limit n] [--source name] [--category name] [--urls]
                [--offline] [--demo] [--json]
```

Read the world news wire. QIANLIYAN pulls public RSS/Atom feeds concurrently
from BBC World, Al Jazeera, NPR World, UN News, DW World and ReliefWeb, cleans
the titles, classifies them and caches the result.

Headlines are **text intelligence, not map markers**. An article dateline is not
a precise coordinate, and the console does not invent one. Use the globe layers
for geospatial tracks and the news wire for context.

## Options

| Option | Effect |
| --- | --- |
| `--limit <1-100>` | number of headlines (default 20) |
| `--source <text>` | filter by source name substring |
| `--category <name>` | CONFLICT, DISASTER, CYBER, POLITICAL, ECONOMY, HUMANITARIAN, WORLD |
| `--urls` | add the article URL column |
| `--offline` | use the cached headline envelope |
| `--demo` | synthetic demo wire, no network |
| `--json` | fetch time, cache state, source count and items |

## Sources

| Source | Feed |
| --- | --- |
| BBC World | `feeds.bbci.co.uk/news/world/rss.xml` |
| Al Jazeera | `www.aljazeera.com/xml/rss/all.xml` |
| NPR World | `feeds.npr.org/1004/rss.xml` |
| UN News | `news.un.org/feed/subscribe/en/news/all/rss.xml` |
| DW World | `rss.dw.com/rdf/rss-en-world` |
| ReliefWeb | `reliefweb.int/updates/rss.xml` |

Each publisher retains its rights. QIANLIYAN stores headline text and a link;
it does not mirror article bodies. Press `O`/Enter in the TUI to open a headline
in the system browser.

## Classification

Categories are derived from title/summary keywords and severity is a display
hint (1–3). They are not a substitute for editorial judgement.

## Examples

```
qianliyan news
qianliyan news --limit 10 --category CONFLICT
qianliyan news --offline --urls
qianliyan news --demo --json
```

## Cache

Live results are written to `~/.qianliyan/headlines.json` with an atomic write.
If every source fails, the last envelope is shown and marked `CACHED`; if there
is no cache, the command exits with an error.
