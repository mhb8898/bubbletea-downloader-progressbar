// Example: simulate 3 concurrent file downloads, each split into 16
// worker goroutines, and visualise them with dlprogress.
//
// Run:  go run ./examples/concurrent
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

	m := dl.New(dl.WithWidth(110), dl.WithWorkerBarWidth(8))
	p := tea.NewProgram(m)

	go runDownloads(p, files)

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runDownloads simulates concurrent chunked downloads and feeds the TUI.
func runDownloads(p *tea.Program, files []fileSpec) {
	var wg sync.WaitGroup
	for _, f := range files {
		f := f
		// register the file with the TUI
		p.Send(dl.AddFileMsg{ID: f.id, Name: f.name, Size: f.size, Workers: f.workers})

		// compute per-worker chunk size (last chunk gets the remainder)
		base := f.size / int64(f.workers)
		for w := 0; w < f.workers; w++ {
			chunkTotal := base
			if w == f.workers-1 {
				chunkTotal = f.size - base*int64(f.workers-1)
			}
			wg.Add(1)
			go func(fileID string, workerID int, total int64) {
				defer wg.Done()
				simulateWorker(p, fileID, workerID, total)
			}(f.id, w, chunkTotal)
		}
	}

	wg.Wait()
	for _, f := range files {
		p.Send(dl.FileDoneMsg{FileID: f.id})
	}

	// let the user admire the completed state for a moment, then quit
	time.Sleep(2 * time.Second)
	p.Send(dl.QuitMsg{})
}

// simulateWorker pretends to download `total` bytes in random-sized pieces.
func simulateWorker(p *tea.Program, fileID string, workerID int, total int64) {
	// give each worker a slightly different speed for realism
	speedFactor := 0.5 + rand.Float64()*1.5
	var downloaded int64
	for downloaded < total {
		// 100–800 KiB chunk per tick, scaled by speedFactor
		piece := int64((100 + rand.Intn(700)) * 1024)
		piece = int64(float64(piece) * speedFactor)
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
		// 30–120ms between updates
		time.Sleep(time.Duration(30+rand.Intn(90)) * time.Millisecond)
	}
}
