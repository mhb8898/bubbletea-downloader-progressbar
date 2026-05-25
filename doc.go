// Package dlprogress provides a reusable Bubble Tea TUI for visualising
// concurrent file downloads. It is NOT a downloader: you drive it by
// sending messages (AddFileMsg, ChunkProgressMsg, FileDoneMsg, …) from
// your own download goroutines, and it renders the progress.
//
// # Quick start
//
//	m := dlprogress.New(dlprogress.WithWidth(100))
//	p := tea.NewProgram(m)
//
//	go func() {
//	    p.Send(dlprogress.AddFileMsg{
//	        ID:      "f1",
//	        Name:    "ubuntu.iso",
//	        Size:    size,
//	        Workers: 16,
//	    })
//	    // From each of your 16 download goroutines:
//	    p.Send(dlprogress.ChunkProgressMsg{
//	        FileID:     "f1",
//	        WorkerID:   w,
//	        Downloaded: cumulativeBytes,
//	        ChunkTotal: chunkSize,
//	    })
//	    p.Send(dlprogress.FileDoneMsg{FileID: "f1"})
//	}()
//
//	if _, err := p.Run(); err != nil { /* … */ }
//
// # Bar modes
//
// Two visualisations are available:
//
//   - [BarModeWorkers] (default): one continuous overall bar plus a row
//     of small per-worker chunk bars.
//   - [BarModeUnified]: a single IDM-style bar where each worker fills
//     its own slice of the file's byte range in place, with red
//     boundary markers at chunk starts. Requires a known Size.
//
// Select with [WithBarMode].
//
// # Concurrency
//
// All updates flow through tea.Program.Send, which is safe to call from
// any goroutine. Downloaded values are cumulative; the library ignores
// decreases.
package dlprogress
