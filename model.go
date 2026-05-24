// Package dlprogress provides a reusable Bubble Tea TUI for visualising
// concurrent file downloads. It is NOT a downloader: you drive it by
// sending messages (AddFileMsg, ChunkProgressMsg, FileDoneMsg, etc.)
// from your own download goroutines, and it renders the progress.
//
// Typical usage:
//
//	m := dlprogress.New(dlprogress.WithWidth(100))
//	p := tea.NewProgram(m)
//
//	// in your downloader goroutines:
//	p.Send(dlprogress.AddFileMsg{ID: "f1", Name: "ubuntu.iso", Size: size, Workers: 16})
//	p.Send(dlprogress.ChunkProgressMsg{FileID: "f1", WorkerID: 3, Downloaded: n, ChunkTotal: ct})
//	p.Send(dlprogress.FileDoneMsg{FileID: "f1"})
//
//	if _, err := p.Run(); err != nil { ... }
package dlprogress

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FileStatus is the lifecycle state of a tracked file.
type FileStatus int

const (
	StatusActive FileStatus = iota
	StatusDone
	StatusError
)

// fileState is the per-file internal state.
type fileState struct {
	id          string
	name        string
	size        int64
	workers     int
	downloaded  []int64 // cumulative bytes per worker
	chunkTotal  []int64 // per-worker chunk size (may be 0 if unknown)
	chunkOffset []int64 // per-worker start offset in the file
	status      FileStatus
	err         error

	// speed tracking
	samples []sample
	startAt time.Time
	endAt   time.Time
}

type sample struct {
	at    time.Time
	bytes int64
}

// total returns the sum of bytes downloaded across all workers.
func (f *fileState) total() int64 {
	var t int64
	for _, b := range f.downloaded {
		t += b
	}
	return t
}

// speed returns the moving-average bytes/sec over recent samples.
func (f *fileState) speed() float64 {
	if len(f.samples) < 2 {
		return 0
	}
	first := f.samples[0]
	last := f.samples[len(f.samples)-1]
	dt := last.at.Sub(first.at).Seconds()
	if dt <= 0 {
		return 0
	}
	db := last.bytes - first.bytes
	if db <= 0 {
		return 0
	}
	return float64(db) / dt
}

// eta returns the expected remaining time, or 0 if unknown.
func (f *fileState) eta() time.Duration {
	if f.size <= 0 {
		return 0
	}
	sp := f.speed()
	if sp <= 0 {
		return 0
	}
	remaining := f.size - f.total()
	if remaining <= 0 {
		return 0
	}
	return time.Duration(float64(remaining)/sp) * time.Second
}

// addSample appends a new (time, total) sample and trims old ones.
func (f *fileState) addSample(now time.Time) {
	f.samples = append(f.samples, sample{at: now, bytes: f.total()})
	// keep last ~3s of samples, capped at 64 entries
	cutoff := now.Add(-3 * time.Second)
	i := 0
	for i < len(f.samples) && f.samples[i].at.Before(cutoff) {
		i++
	}
	if i > 0 {
		f.samples = f.samples[i:]
	}
	if len(f.samples) > 64 {
		f.samples = f.samples[len(f.samples)-64:]
	}
}

// Model is the Bubble Tea model. Pass it to tea.NewProgram.
type Model struct {
	width          int
	showWorkers    bool
	workerBarWidth int
	refreshRate    time.Duration
	barMode        BarMode
	styles         Styles

	order []string              // file IDs in insertion order
	files map[string]*fileState // keyed by ID

	frame int  // animation frame counter
	quit  bool // set true after a QuitMsg
}

// New returns a configured Model.
func New(opts ...Option) Model {
	m := Model{
		width:          80,
		showWorkers:    true,
		workerBarWidth: 6,
		refreshRate:    100 * time.Millisecond,
		styles:         DefaultStyles(),
		files:          make(map[string]*fileState),
	}
	for _, opt := range opts {
		opt(&m)
	}
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return m.tickCmd()
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(m.refreshRate, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quit = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		if msg.Width > 20 {
			m.width = msg.Width
		}

	case tickMsg:
		now := time.Time(msg)
		m.frame++
		for _, f := range m.files {
			if f.status == StatusActive {
				f.addSample(now)
			}
		}
		return m, m.tickCmd()

	case AddFileMsg:
		if msg.ID == "" || msg.Workers < 1 {
			return m, nil
		}
		if _, exists := m.files[msg.ID]; exists {
			return m, nil
		}
		f := &fileState{
			id:          msg.ID,
			name:        msg.Name,
			size:        msg.Size,
			workers:     msg.Workers,
			downloaded:  make([]int64, msg.Workers),
			chunkTotal:  make([]int64, msg.Workers),
			chunkOffset: make([]int64, msg.Workers),
			status:      StatusActive,
			startAt:     time.Now(),
		}
		// Apply explicit chunk layout if provided.
		if len(msg.Chunks) == msg.Workers {
			for i, c := range msg.Chunks {
				f.chunkOffset[i] = c.Offset
				f.chunkTotal[i] = c.Size
			}
		} else if msg.Size > 0 {
			// Default: even contiguous split.
			base := msg.Size / int64(msg.Workers)
			var off int64
			for i := 0; i < msg.Workers; i++ {
				f.chunkOffset[i] = off
				if i == msg.Workers-1 {
					f.chunkTotal[i] = msg.Size - off
				} else {
					f.chunkTotal[i] = base
				}
				off += f.chunkTotal[i]
			}
		}
		m.files[msg.ID] = f
		m.order = append(m.order, msg.ID)

	case ChunkProgressMsg:
		f, ok := m.files[msg.FileID]
		if !ok || msg.WorkerID < 0 || msg.WorkerID >= f.workers {
			return m, nil
		}
		// Downloaded is cumulative; ignore decreases.
		if msg.Downloaded > f.downloaded[msg.WorkerID] {
			f.downloaded[msg.WorkerID] = msg.Downloaded
		}
		if msg.ChunkTotal > 0 {
			f.chunkTotal[msg.WorkerID] = msg.ChunkTotal
		}

	case FileDoneMsg:
		if f, ok := m.files[msg.FileID]; ok {
			f.status = StatusDone
			f.endAt = time.Now()
			if f.size > 0 {
				// snap workers to their declared totals if available,
				// otherwise distribute remaining bytes to last worker.
				var sum int64
				for i, ct := range f.chunkTotal {
					if ct > 0 {
						f.downloaded[i] = ct
					}
					sum += f.downloaded[i]
				}
				if sum < f.size && len(f.downloaded) > 0 {
					f.downloaded[len(f.downloaded)-1] += f.size - sum
				}
			}
		}

	case FileErrorMsg:
		if f, ok := m.files[msg.FileID]; ok {
			f.status = StatusError
			f.err = msg.Err
			f.endAt = time.Now()
		}

	case RemoveFileMsg:
		if _, ok := m.files[msg.FileID]; ok {
			delete(m.files, msg.FileID)
			for i, id := range m.order {
				if id == msg.FileID {
					m.order = append(m.order[:i], m.order[i+1:]...)
					break
				}
			}
		}

	case QuitMsg:
		m.quit = true
		return m, tea.Quit
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if len(m.order) == 0 {
		return m.styles.Separator.Render("(no downloads)") + "\n"
	}
	var b strings.Builder
	for i, id := range m.order {
		f := m.files[id]
		if f == nil {
			continue
		}
		b.WriteString(m.renderFile(f))
		if i < len(m.order)-1 {
			b.WriteByte('\n')
		}
	}
	b.WriteByte('\n')
	return b.String()
}

// renderFile renders a single file block (header + bar + workers).
func (m Model) renderFile(f *fileState) string {
	var b strings.Builder

	// Header line: name (left) ... size (right)
	sizeStr := ""
	if f.size > 0 {
		sizeStr = fmt.Sprintf("%s / %s", humanBytes(f.total()), humanBytes(f.size))
	} else {
		sizeStr = humanBytes(f.total())
	}
	sizeRendered := m.styles.Size.Render(sizeStr)
	name := f.name
	if name == "" {
		name = f.id
	}
	nameRendered := m.styles.Name.Render(name)
	nameW := lipgloss.Width(nameRendered)
	sizeW := lipgloss.Width(sizeRendered)
	gap := m.width - nameW - sizeW
	if gap < 1 {
		gap = 1
	}
	b.WriteString(nameRendered)
	b.WriteString(strings.Repeat(" ", gap))
	b.WriteString(sizeRendered)
	b.WriteByte('\n')

	// Main progress line.
	switch f.status {
	case StatusDone:
		b.WriteString(m.renderMainBar(f, true))
	case StatusError:
		b.WriteString(m.styles.Error.Render("✗ error: "))
		if f.err != nil {
			b.WriteString(m.styles.Error.Render(f.err.Error()))
		}
	default:
		b.WriteString(m.renderMainBar(f, false))
	}
	b.WriteByte('\n')

	// Worker bars (suppressed in unified mode — chunks are already shown
	// inline in the main bar).
	if m.showWorkers && m.barMode != BarModeUnified && f.workers > 1 && f.status == StatusActive {
		b.WriteString(m.renderWorkerRow(f))
		b.WriteByte('\n')
	}

	return b.String()
}

// renderMainBar renders bar + percent + speed + ETA, or completion stats.
func (m Model) renderMainBar(f *fileState, done bool) string {
	// Reserve room for trailing stats columns.
	// Format target: "<bar>  XX.X%  12.34 MiB/s  ETA mm:ss"
	pctW := 6  // " 100.0%"
	rateW := 12 // " 1234.56 MiB/s"
	etaW := 12 // " ETA 99:59:59"
	if done {
		rateW = 10
		etaW = 8
	}
	reserved := 2 + pctW + 2 + rateW + 2 + etaW
	barW := m.width - reserved
	if barW < 10 {
		barW = 10
	}

	var bar string
	var ratio float64
	useUnified := m.barMode == BarModeUnified && f.size > 0 && f.workers > 0
	if useUnified {
		chunks := make([]ChunkRange, f.workers)
		for i := range chunks {
			chunks[i] = ChunkRange{Offset: f.chunkOffset[i], Size: f.chunkTotal[i]}
		}
		bar = renderUnifiedBar(barW, f.size, chunks, f.downloaded, done, m.styles)
		ratio = float64(f.total()) / float64(f.size)
	} else if f.size > 0 {
		ratio = float64(f.total()) / float64(f.size)
		bar = renderBar(barW, ratio, m.styles)
	} else if done {
		bar = renderBar(barW, 1, m.styles)
		ratio = 1
	} else {
		bar = renderIndeterminate(barW, m.frame, m.styles)
	}

	pctStr := "  --.-%"
	if f.size > 0 || done {
		if done {
			ratio = 1
		}
		pctStr = fmt.Sprintf("%5.1f%%", ratio*100)
	}
	pct := m.styles.Percent.Render(pctStr)

	var stats string
	if done {
		dur := f.endAt.Sub(f.startAt)
		avg := 0.0
		if dur.Seconds() > 0 {
			avg = float64(f.total()) / dur.Seconds()
		}
		stats = "  " + m.styles.Done.Render("✓ done") +
			"  " + m.styles.Speed.Render(humanRate(avg)) +
			"  " + m.styles.ETA.Render(humanDuration(dur))
	} else {
		stats = "  " + m.styles.Speed.Render(humanRate(f.speed())) +
			"  " + m.styles.ETA.Render("ETA "+humanDuration(f.eta()))
	}

	return bar + "  " + pct + stats
}

// renderWorkerRow renders the per-worker mini-bar row, wrapping as needed.
func (m Model) renderWorkerRow(f *fileState) string {
	var cells []string
	for i := 0; i < f.workers; i++ {
		var ratio float64
		if ct := f.chunkTotal[i]; ct > 0 {
			ratio = float64(f.downloaded[i]) / float64(ct)
		} else if f.size > 0 {
			// fall back: assume equal-sized chunks
			est := f.size / int64(f.workers)
			if est > 0 {
				ratio = float64(f.downloaded[i]) / float64(est)
			}
		}
		label := fmt.Sprintf("w%02d", i)
		cell := m.styles.Separator.Render(label) + " " +
			renderWorkerBar(m.workerBarWidth, ratio, m.styles)
		cells = append(cells, cell)
	}

	// pack cells across rows, accounting for visible width
	cellW := 4 + m.workerBarWidth // "wNN " + bar
	gap := 2
	perRow := (m.width - 2) / (cellW + gap)
	if perRow < 1 {
		perRow = 1
	}

	var b strings.Builder
	indent := "  "
	for i, c := range cells {
		if i%perRow == 0 {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(indent)
		} else {
			b.WriteString(strings.Repeat(" ", gap))
		}
		b.WriteString(c)
	}
	return b.String()
}

// FileCount returns the number of files currently tracked.
func (m Model) FileCount() int { return len(m.order) }

// AllDone returns true if every tracked file is done or errored.
func (m Model) AllDone() bool {
	if len(m.order) == 0 {
		return false
	}
	for _, f := range m.files {
		if f.status == StatusActive {
			return false
		}
	}
	return true
}
