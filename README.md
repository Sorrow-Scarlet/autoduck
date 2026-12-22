autoduck is a recreational alternative to AutoDarkMode on windows.

> [!IMPORTANT]
> AI DISCLOSURE
>
> No direct AI code/message is commited.
> Unimaginable bugs, layout, colorset, lowlevel(reg operations) are finished by:
>
> 1. Ask AI with structured prompts and clear needs
> 2. Search raylib/go official/library official documents
> 3. Read corresponding function/type source code and review AI Code
> 4. Compile and meet expected behaviour

## Why

- Smaller
- Simpler
- Fun

## Feature

- [ ] Change DarkMode
- [ ] System Tray
- [ ] Scoop Manifest

## Compile

Dev:

```bash
go build -o ./bin/autoduck.exe build.go
```

Publish:

```bash
go build -ldflags="-s -w -H=windowsgui" -o ./bin/autoduck.exe build.go
```
