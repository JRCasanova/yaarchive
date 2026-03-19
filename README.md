# yaarchive

[![Go Reference](https://pkg.go.dev/badge/github.com/JRCasanova/yaarchive.svg)](https://pkg.go.dev/github.com/JRCasanova/yaarchive)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

<img width="1024" height="1024" alt="yaarchive-mascot" src="https://github.com/user-attachments/assets/8a39ae03-ee48-40ff-8388-68c6e31699cd" />


`yaarchive` is a Go module for archive manipulation with an ergonomic, production-ready API. It stands for *Yet Another Archive*.

The module contains the package [`yazip`](./yazip), which wraps the standard library zip APIs with filtering, path transforms, security limits, overwrite controls, structured logging and early context cancelation.

## Installation

```bash
go get github.com/JRCasanova/yaarchive
```

## Quick Start

```go
package main

import (
	"context"
	"log"

	"github.com/JRCasanova/yaarchive/yazip"
)

func main() {
	if err := yazip.Extract(context.Background(), "file.zip"); err != nil {
		log.Fatal(err)
	}
}
```

## Usage Examples

### Extract to a custom directory (`WithDestination`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithDestination("/tmp/output"),
)
```

### Create a directory from archive name (`WithCreateDir`)

```go
err := yazip.Extract(ctx, "project.zip",
	yazip.WithDestination("/tmp/output"),
	yazip.WithCreateDir(), // extracts into /tmp/output/project
)
```

### Ignore files by exact path, prefix, and regex (`WithIgnore`, `WithIgnorePrefix`, `WithIgnoreRegex`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithIgnore("README.md"),
	yazip.WithIgnorePrefix("__MACOSX", "."),
	yazip.WithIgnoreRegex(`\.tmp$`),
)
```

### Extract only specific files (`WithOnly`, `WithOnlyRegex`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithOnly("config/app.yaml"),
	yazip.WithOnlyRegex(`\.go$`),
)
```

### Use a custom filter (`WithFilter`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithFilter(func(path string, info fs.FileInfo) bool {
		return info.Size() < 1<<20 // keep files smaller than 1 MiB
	}),
)
```

### Flatten directory structure (`WithFlatten`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithFlatten(),
)
```

### Overwrite behavior (`WithOverwrite`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithOverwrite(yazip.OverwriteIfNewer),
)
```

### Security limits (`WithMaxTotalSize`, `WithMaxFiles`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithMaxTotalSize(500*1024*1024),
	yazip.WithMaxFiles(10_000),
)
```

### Permission control (`WithPreservePermissions`, `WithMode`)

```go
err := yazip.Extract(ctx, "archive.zip",
	yazip.WithPreservePermissions(),
	yazip.WithMode(0o644),
)
```

### Custom logger (`WithLogger`)

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

err := yazip.Extract(ctx, "archive.zip",
	yazip.WithLogger(logger),
)
```

### Reader-based extraction (`ExtractReader`)

```go
// destination is required in reader mode
err := yazip.ExtractReader(ctx, readerAt, size,
	yazip.WithDestination("/tmp/output"),
)
```

## Option Reference

| Option | Description |
| --- | --- |
| `WithDestination(dir)` | Set extraction target directory. |
| `WithCreateDir()` | Create a directory named after the zip file in destination. |
| `WithIgnore(paths...)` | Skip exact relative paths. |
| `WithOnly(paths...)` | Extract only exact relative paths. |
| `WithIgnorePrefix(prefixes...)` | Skip entries whose last path component has a matching prefix. |
| `WithIgnoreRegex(patterns...)` | Skip entries matching any provided regex pattern. |
| `WithOnlyRegex(patterns...)` | Extract only entries matching at least one regex pattern. |
| `WithFilter(fn)` | Apply a custom per-entry predicate. |
| `WithFlatten()` | Flatten all files into destination root. |
| `WithOverwrite(mode)` | Set overwrite behavior (`Always`, `Never`, `IfNewer`). |
| `WithMaxTotalSize(n)` | Set max cumulative extracted bytes. |
| `WithMaxFiles(n)` | Set max number of processed archive entries. |
| `WithPreservePermissions()` | Preserve archive permission bits when available. |
| `WithMode(mode)` | Override permissions for all extracted files and created directories. |
| `WithLogger(logger)` | Use a custom `*slog.Logger`. |

## Security

- Zip-slip protection is always enabled and cannot be disabled.
- Any entry that resolves outside the destination directory fails extraction immediately.
- Zip-bomb safeguards are available through `WithMaxTotalSize` and `WithMaxFiles`.

## License

See [LICENSE](LICENSE).
