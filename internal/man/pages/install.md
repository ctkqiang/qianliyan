# INSTALL

## Requirements

- Go 1.22 or newer (1.27 is what this repository is developed against)
- A UTF-8 terminal with truecolor (iTerm2, Windows Terminal, kitty, alacritty,
  WezTerm, GNOME Terminal, Termux)
- No API keys, no database, no root

## go install

```
go install github.com/ctkqiang/qianliyan@latest
qianliyan version
```

The binary lands in `$(go env GOPATH)/bin`.

## From source

```
git clone https://github.com/ctkqiang/qianliyan
cd qianliyan
make build            # build/qianliyan
make install          # installs into GOPATH/bin
make demo             # one demo frame, no network
```

## Termux / Android

```
pkg update && pkg install golang coreutils
go install github.com/ctkqiang/qianliyan@latest
qianliyan globe
```

The TUI works over SSH and inside Termux; raw mode uses `stty` from the
`coreutils` package. Set `QIANLIYAN_HOME=~/storage/shared/qianliyan` after
`termux-setup-storage` to keep caches and reports on shared storage.

## Windows

The binary is pure Go. Windows Terminal is required for truecolor and alternate
screen support. Run from PowerShell:

```
go install github.com/ctkqiang/qianliyan@latest
qianliyan demo
```

Raw mode uses `SetConsoleMode`; the console is restored on exit.

## Platform matrix

`darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `linux/arm`,
`windows/amd64`, `windows/arm64`, `freebsd/amd64`, `android/arm64`.

## Runtime directory

```
~/.qianliyan/
  cache/        layer payloads (JSON, atomic writes)
  snapshots/    SVG frames
  reports/      Markdown briefs
  logs/         session flight recorders
```

`QIANLIYAN_HOME` overrides the root. `NO_COLOR` disables colour for CLI output.
`QIANLIYAN_VERBOSE=1` enables explanatory notes.

## Verification

```
make check            # gofmt + vet + tests
make demo             # offline single frame
qianliyan layers --demo --all
```

## Uninstall

Delete the binary and `~/.qianliyan`. There are no registry entries, services or
scheduled tasks.
