# refresh

Meet refresh — the tiny CLI that reminds you to breathe. It draws a calm, expanding-and-contracting ring in your terminal: inhale for four, exhale for eight. Because sometimes the most productive command is “inhale”.

- Minimal, single-binary CLI
- Smooth ASCII ring animation (expand → contract)
- Sensible defaults (3 minutes; 4–8 breathing)
- Works anywhere with an ANSI-capable terminal

## Installation

### Option A: go install (recommended)
If the repository is hosted (e.g., on GitHub) and you have Go 1.21+:

```
go install github.com/yourorg/refresh-cli/cmd/refresh@latest
```

Notes:
- Replace `github.com/yourorg/refresh-cli` with your actual module path.
- The module path must match the `module` directive in `go.mod`.

### Option B: build from source
```
git clone <REPO_URL>
cd refresh-cli
make build
```

Output: `bin/refresh`  
Add it to your `PATH` or move it somewhere on your `PATH`.

## Usage

First things first:
```
refresh --help
```

### Guided breathing
```
refresh breath                 # default 3 minutes (180 seconds)
refresh breath 60              # 60 seconds via positional arg
refresh breath --seconds 120   # 120 seconds via flag
refresh breath --seconds 180 --cycles 3  # explicit cycle count
```

Behavior:
- Default total time: 180s (3 minutes).
- One cycle = inhale 4s (expand) + exhale 8s (shrink) = 12s.
- If `--seconds` is less than one full cycle, timing scales proportionally while keeping the 4:8 ratio.
- The animation uses a wide ring with left padding (height 13, width 89, left pad 12; fixed).

Other commands:
```
refresh version
refresh init -f refresh.yaml
refresh run -config refresh.yaml
```

## Requirements / Compatibility
- Go 1.21+ (for building)
- ANSI-capable terminal
  - macOS Terminal, iTerm2, Windows Terminal, and common Linux terminals

## Development

### Tests
```
make test
```

### Version embedding
`make build` injects `Version`/`Commit`/`Date` via `-ldflags`.  
If `git` isn’t available, `Commit=nogit` is used.

## Project Layout
```
.
├── cmd/refresh/main.go         # entry point
├── internal/cli/root.go        # commands (help/version/init/run/breath)
├── internal/cli/breath.go      # breathing animation (breath subcommand)
├── internal/version/version.go # version info
├── go.mod
├── Makefile
└── README.md
```

## License
Add the one that applies to your project (e.g., MIT).
