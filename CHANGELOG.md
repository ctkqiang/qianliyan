# Changelog

All notable changes to QIANLIYAN are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
semantic versioning.

## [0.2.0] — 2026-12-14

### Added

- World news wire: BBC World, Al Jazeera, NPR World, UN News, DW World and
  ReliefWeb RSS/Atom ingestion with keyword classification, source diversity,
  atomic cache and offline fallback.
- `qianliyan news` with filters, URLs, demo mode and JSON output.
- TUI `N` news overlay, rotating footer newswire and article opening.
- News headlines in Markdown/JSON briefs.
- RSS/RDF/Atom parser, classification, diversity and cache tests.
- GitHub/GitLab CI/CD hardening and release provenance.

## [0.1.0] — 2026-12-13

Initial release: a terminal-native geospatial ISR console.

### Added

- Orthographic truecolor globe sampled per terminal cell from an embedded 0.5°
  land mask, with terminator shading, coastline pass, atmosphere ring,
  graticule and deterministic stars.
- Eleven fused layers: aircraft, satellites, seismic, hazards, weather,
  conflicts, military bases, ports, CCTV, airports and no-go zones.
- Live sources: OpenSky with regional adsb.lol fallback, CelesTrak TLE with
  analytic J2 propagation, USGS, NASA EONET, NOAA/NWS CAP.
- Six shader palettes: combat, NVG, FLIR, CRT, GOD and surveillance.
- Interactive console: sensor rail, target lock and reticle, follow mode,
  intelligence wire, command palette, boot/acquisition sequence, help overlay,
  responsive layout down to 24×10.
- Per-layer cache with visible CACHED/OFFLINE states and atomic writes.
- One-shot frame rendering (`--once`), SVG snapshots, Markdown/JSON briefs and
  a headless JSONL watch mode.
- Embedded manual pages, CLI smoke tests, cross-platform CI and tagged release
  workflow.
- Deterministic demo mode with synthetic tracks, labelled DEMO everywhere.

### Notes

- Satellite propagation uses an analytic J2 secular model, not full SGP4.
- Coordinates are display-grade; this is not a targeting system.
