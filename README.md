autoduck is a recreational alternative to AutoDarkMode on windows.

## Why

- Smaller
- Simpler

## Feature

- [ ] Change DarkMode
- [ ] System Tray
- [ ] Scoop Manifest

## Compile

```bash
go build -ldflags="-s -w -H=windowsgui" -o ./bin/audoduck.exe build.go
```
