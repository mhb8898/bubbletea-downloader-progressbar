# dlprogress

[![Go Reference](https://pkg.go.dev/badge/github.com/mhb8898/bubbletea-downloader-progressbar.svg)](https://pkg.go.dev/github.com/mhb8898/bubbletea-downloader-progressbar)
[![Go Report Card](https://goreportcard.com/badge/github.com/mhb8898/bubbletea-downloader-progressbar)](https://goreportcard.com/report/github.com/mhb8898/bubbletea-downloader-progressbar)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A reusable [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI for visualising **concurrent / multi-connection file downloads** in the terminal.

This package is **not a downloader**. It's a drop-in progress UI: you drive it
from your own download goroutines by sending typed messages, and it renders
nicely. Bring your own HTTP / S3 / torrent client.

## Demos

### Per-worker bars (`BarModeWorkers`, default)

One overall bar per file, plus a row of mini bars showing every worker / chunk.

![workers demo](demos/workers.gif)

▶ Watch on asciinema: <https://asciinema.org/a/1WWcnJAb0lmG4tGw>

### Unified IDM-style bar (`BarModeUnified`)

A single bar represents the whole file's byte range; each worker fills its
own slice in place, with red dividers at chunk boundaries — like Internet
Download Manager's "start positions and download progress by connections" bar.

![unified demo](demos/unified.gif)

▶ Watch on asciinema: <https://asciinema.org/a/cIekJCySAVdM20Ei>

## Features

- 🧵 Designed for **N concurrent workers per file** (e.g. 16 HTTP range requests).
- 📊 Two visualisations: per-worker mini bars **or** IDM-style unified bar.
- ⚡ Moving-average **speed** and **ETA** per file.
- 📦 Multiple files tracked simultaneously, each with its own worker count.
- 🎨 Fully customisable [lipgloss](https://github.com/charmbracelet/lipgloss) styles.
- 🪶 No goroutines started by the library; you control concurrency.
- 🧪 Safe to call `Send` from any goroutine (Bubble Tea handles that).

## Install

```bash
go get github.com/mhb8898/bubbletea-downloader-progressbar
```

Requires Go 1.21+.

## Quick start

```go
package main

import (
    "fmt"
    "os"

    tea "github.com/charmbracelet/bubbletea"
    dl "github.com/mhb8898/bubbletea-downloader-progressbar"
)

func main() {
    m := dl.New(dl.WithWidth(100))
    p := tea.NewProgram(m)

    go func() {
        // 1. Register the file once, declaring how many concurrent
        //    workers will report progress for it.
        p.Send(dl.AddFileMsg{
            ID:      "f1",
            Name:    "ubuntu.iso",
            Size:    4_700_000_000,
            Workers: 16,
        })

        // 2. From each of your 16 download goroutines, push cumulative
        //    bytes downloaded by that worker.
        //
        //    p.Send(dl.ChunkProgressMsg{
        //        FileID:     "f1",
        //        WorkerID:   w,            // 0..Workers-1
        //        Downloaded: cumBytes,     // monotonic, not a delta
        //        ChunkTotal: chunkSize,    // optional but recommended
        //    })

        // 3. Finalise.
        p.Send(dl.FileDoneMsg{FileID: "f1"})
    }()

    if _, err := p.Run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

## Bar modes

```go
// Default — overall bar + per-worker mini bars.
m := dl.New(dl.WithBarMode(dl.BarModeWorkers))

// IDM-style — one bar, chunks fill their byte ranges in place.
m := dl.New(dl.WithBarMode(dl.BarModeUnified))
```

For non-uniform chunk layouts (e.g. resumed downloads where workers don't
start at evenly-spaced offsets), pass `Chunks` to `AddFileMsg`:

```go
p.Send(dl.AddFileMsg{
    ID: "f1", Name: "ubuntu.iso", Size: size, Workers: 4,
    Chunks: []dl.ChunkRange{
        {Offset: 0,           Size: 1_000_000_000},
        {Offset: 1_000_000_000, Size: 1_500_000_000},
        {Offset: 2_500_000_000, Size:   900_000_000},
        {Offset: 3_400_000_000, Size: 1_300_000_000},
    },
})
```

If `Chunks` is omitted, the library assumes an even contiguous split of
`Size` across `Workers`.

## Messages

The complete public API surface:

| Message              | Purpose                                                    |
| -------------------- | ---------------------------------------------------------- |
| `AddFileMsg`         | Register a new file (one call per file, before progress).  |
| `ChunkProgressMsg`   | Cumulative bytes for one `(FileID, WorkerID)`.             |
| `FileDoneMsg`        | Mark a file complete — final speed/duration is captured.   |
| `FileErrorMsg`       | Mark a file as failed; the error text is rendered.         |
| `RemoveFileMsg`      | Drop a file from the view.                                 |
| `QuitMsg`            | Convenience: request a graceful `tea.Quit`.                |

All updates are sent via `tea.Program.Send`, which is safe to call from any
goroutine. `Downloaded` is **cumulative** (the total bytes that worker has
fetched so far), not a delta — the library ignores any decrease.

## Options

```go
m := dl.New(
    dl.WithWidth(120),                // total render width in cells
    dl.WithBarMode(dl.BarModeUnified),// IDM-style single bar
    dl.WithShowWorkers(true),         // mini bars below main bar (workers mode)
    dl.WithWorkerBarWidth(8),         // width of each worker mini bar
    dl.WithRefreshRate(100*time.Millisecond),
    dl.WithStyles(dl.DefaultStyles()),// override lipgloss styles
)
```

## Examples

Two runnable demos live in [`examples/`](./examples):

```bash
go run ./examples/concurrent  # workers mode, 3 files × 16/8/12 workers
go run ./examples/unified     # IDM-style unified bar
```

## How the speed/ETA are computed

The library keeps a rolling ~3-second sample window per file of
`(timestamp, totalBytes)` snapshots and reports the slope between the
oldest and newest sample. ETA is `remaining / speed`. When the speed
window is empty (very start) the speed displays as `-- B/s`.

## License

[MIT](LICENSE) © Mahdi Bahreini
