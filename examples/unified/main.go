// Example: IDM-style unified progress bar. One bar per file shows every
// worker filling its own slice of the file's byte range in place, with
// red separators at chunk boundaries.
//
// Run:  go run ./examples/unified
package main

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	dl "github.com/mhb8898/bubbletea-downloader-progressbar"
)

type fileSpec struct {
	id      string
	name    string
	size    int64
	workers int
}

func main() {
	files := []fileSpec{
		{id: "f1", name: "ubuntu-22.04.4-desktop-amd64.iso", size: 4_700_000_000, workers: 16},
		{id: "f2", name: "debian-12.5.0-amd64-netinst.iso", size: 650_000_000, workers: 8},
		{id: "f3", name: "archlinux-2024.05.01-x86_64.iso", size: 900_000_000, workers: 12},
	}

	m := dl.New(
		dl.WithWidth(110),
		dl.WithBarMode(dl.BarModeUnified),
	)
	p := tea.NewProgram(m)

	go runDownloads(p, files)

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runDownloads(p *tea.Program, files []fileSpec) {
	var wg sync.WaitGroup
	for _, f := range files {
		f := f
		// Build an explicit even chunk layout so we can demo the API.
		chunks := evenChunks(f.size, f.workers)
		p.Send(dl.AddFileMsg{
			ID:      f.id,
			Name:    f.name,
			Size:    f.size,
			Workers: f.workers,
			Chunks:  chunks,
		})

		for w := 0; w < f.workers; w++ {
			wg.Add(1)
			go func(fileID string, workerID int, total int64) {
				defer wg.Done()
				simulateWorker(p, fileID, workerID, total)
			}(f.id, w, chunks[w].Size)
		}
	}
	wg.Wait()
	for _, f := range files {
		p.Send(dl.FileDoneMsg{FileID: f.id})
	}
	time.Sleep(1500 * time.Millisecond)
	p.Send(dl.QuitMsg{})
}

func evenChunks(size int64, n int) []dl.ChunkRange {
	out := make([]dl.ChunkRange, n)
	base := size / int64(n)
	var off int64
	for i := 0; i < n; i++ {
		sz := base
		if i == n-1 {
			sz = size - off
		}
		out[i] = dl.ChunkRange{Offset: off, Size: sz}
		off += sz
	}
	return out
}

func simulateWorker(p *tea.Program, fileID string, workerID int, total int64) {
	speedFactor := 0.6 + rand.Float64()*0.8
	avgPiece := float64(total) / 130.0
	var downloaded int64
	for downloaded < total {
		piece := int64(avgPiece * (0.5 + rand.Float64()) * speedFactor)
		if piece < 1024 {
			piece = 1024
		}
		if downloaded+piece > total {
			piece = total - downloaded
		}
		downloaded += piece
		p.Send(dl.ChunkProgressMsg{
			FileID:     fileID,
			WorkerID:   workerID,
			Downloaded: downloaded,
			ChunkTotal: total,
		})
		time.Sleep(time.Duration(40+rand.Intn(60)) * time.Millisecond)
	}
}
