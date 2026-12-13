# LAYERS

```
qianliyan layers [--offline|--demo] [--all] [--json] [--verbose]
```

Fetch every enabled layer once and print the sensor catalogue: status, track
count, source, age and latency. This is the fastest way to answer "is the feed
alive?" without opening the interactive console.

## Status vocabulary

| Status | Meaning |
| --- | --- |
| ACTIVE | Live response parsed successfully |
| CACHED | Live fetch failed, last good payload is shown |
| OFFLINE | No live data and no cache |
| STANDBY | Layer disabled or not yet fetched |
| ACQUIRING | Fetch in flight (interactive only) |

## Layer reference

| ID | Label | Source | Live |
| --- | --- | --- | --- |
| aircraft | AIRCRAFT | OpenSky / adsb.lol | yes |
| satellites | SATELLITES | CelesTrak TLE | yes |
| seismic | SEISMIC | USGS M2.5+ day | yes |
| hazards | HAZARDS | NASA EONET | yes |
| weather | WX ALERTS | NOAA/NWS CAP | yes |
| conflicts | CONFLICT | embedded OSINT | no |
| bases | MIL BASES | embedded OSINT | no |
| ports | PORTS | NGA WPI subset | no |
| cctv | CCTV | public camera manifest | no |
| airports | AIRPORTS | OurAirports | no |
| nogozones | NO-GO ZONES | embedded OSINT | no |

## Examples

```
qianliyan layers
qianliyan layers --offline
qianliyan layers --demo --all --json
qianliyan layers --verbose
```

## Notes

The command writes successful live payloads to `~/.qianliyan/cache/<layer>.json`
so the console can survive an outage. Cached data is never presented as live.
