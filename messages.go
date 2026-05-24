package dlprogress

import "time"

// ChunkRange describes one worker's slice of the file: where it starts
// (Offset, bytes from the file start) and how big it is (Size, bytes).
type ChunkRange struct {
	Offset int64
	Size   int64
}

// AddFileMsg registers a new file for tracking. Send once per file before
// any ChunkProgressMsg for that file.
//
// If Chunks is nil/empty, the library assumes an even split of Size across
// Workers contiguous chunks. Provide Chunks for non-uniform layouts (e.g.
// resumed downloads). When set, len(Chunks) must equal Workers.
type AddFileMsg struct {
	ID      string       // unique identifier
	Name    string       // display name (e.g. filename)
	Size    int64        // total bytes, 0 if unknown
	Workers int          // number of concurrent workers/chunks (>=1)
	Chunks  []ChunkRange // optional explicit chunk layout
}

// ChunkProgressMsg reports progress from one worker/chunk of a file.
// Downloaded is the cumulative bytes that worker has fetched so far
// (not a delta). ChunkTotal is the size of that worker's chunk if known.
type ChunkProgressMsg struct {
	FileID     string
	WorkerID   int
	Downloaded int64
	ChunkTotal int64
}

// FileDoneMsg marks a file as completed.
type FileDoneMsg struct {
	FileID string
}

// FileErrorMsg marks a file as failed. The TUI will display Err.
type FileErrorMsg struct {
	FileID string
	Err    error
}

// RemoveFileMsg drops a file from the view.
type RemoveFileMsg struct {
	FileID string
}

// QuitMsg requests a graceful quit. Optional helper.
type QuitMsg struct{}

// internal tick used for animation / ETA refresh.
type tickMsg time.Time
