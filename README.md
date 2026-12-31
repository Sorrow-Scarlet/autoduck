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

- [x] Change DarkMode
- [x] System Tray
- [x] Scoop Manifest

## Installation

Release are only built by github action.

### Scoop (Recommended)

Run following commands

- `scoop bucket add autoduck https://github.com/Sorrow-Scarlet/autoduck`
- `scoop install autoduck`
- `autoduck.exe`

### Direct

- Go to release page
- Select newest stable
- Download the executable
- Place it in a whatever folder you like
- Run it

## Known Problems

- Raygui shape not quite compatible with custom layout box.(But it's working!)

## Compile

Dev:

```bash
go build -o ./bin/autoduck.exe ./cmd/autoduck
```

Publish:

```bash
go build -ldflags="-s -w -H=windowsgui" -o ./bin/autoduck.exe ./cmd/autoduck
```

## Additions

- Using ssh key for commit signature since 26.12.23, it is fun.

## License

SPDX-License-Identifier: LicenseRef-GPL3-OpenClaude-1.0

## Credits
