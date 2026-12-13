# THEME

```
qianliyan theme [name] [--preview] [--once]
```

The console ships six visual shaders:

| Mode | Character |
| --- | --- |
| combat | tactical teal, the default |
| nvg | green phosphor night vision with scanlines |
| flir | white-hot infrared with orange highlights |
| crt | amber phosphor with a radar sweep |
| god | magenta/cyan overdrive |
| surv | cool surveillance blue |

Without a name, `theme` prints the palette table with ANSI swatches. With a
name, it renders a demo frame in that shader so you can judge contrast before
committing.

## Examples

```
qianliyan theme
qianliyan theme nvg
qianliyan theme flir --preview --width 120 --height 36
qianliyan globe --mode crt
```

## Notes

- Themes are pure presentation. Feed data, severity and positions do not change.
- In NVG, FLIR and CRT, sensor identity is carried by glyph and rail rather than
  hue, because monochrome is the point.
- The SVG snapshot uses the same palette, so exported frames match the console.
