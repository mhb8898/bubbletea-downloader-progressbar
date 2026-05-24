package dlprogress

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderBar renders a determinate bar of total width `width` cells where
// `ratio` in [0,1] is the filled fraction. Uses eighths blocks for a
// smoother leading edge.
func renderBar(width int, ratio float64, styles Styles) string {
	if width < 1 {
		return ""
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	const blocks = " ▏▎▍▌▋▊▉█"
	totalEighths := int(ratio * float64(width) * 8)
	full := totalEighths / 8
	rem := totalEighths % 8

	var b strings.Builder
	if full > 0 {
		b.WriteString(styles.BarFull.Render(strings.Repeat("█", full)))
	}
	if full < width {
		if rem > 0 {
			// partial leading edge
			b.WriteString(styles.BarTip.Render(string([]rune(blocks)[rem])))
			full++
		}
	}
	if full < width {
		b.WriteString(styles.BarEmpty.Render(strings.Repeat("░", width-full)))
	}
	return b.String()
}

// renderIndeterminate renders an animated bar for unknown-size downloads.
// frame increments over time.
func renderIndeterminate(width int, frame int, styles Styles) string {
	if width < 1 {
		return ""
	}
	bw := 6
	if bw > width {
		bw = width
	}
	span := width + bw
	pos := frame % (2 * span)
	if pos >= span {
		pos = 2*span - pos
	}
	pos -= bw // can go negative
	var b strings.Builder
	for i := 0; i < width; i++ {
		if i >= pos && i < pos+bw {
			b.WriteString(styles.BarFull.Render("█"))
		} else {
			b.WriteString(styles.BarEmpty.Render("░"))
		}
	}
	return b.String()
}

// renderWorkerBar renders a small per-worker chunk bar.
func renderWorkerBar(width int, ratio float64, styles Styles) string {
	if width < 1 {
		return ""
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio * float64(width))
	if filled > width {
		filled = width
	}
	return styles.Worker.Render(strings.Repeat("▓", filled)) +
		styles.BarEmpty.Render(strings.Repeat("░", width-filled))
}

// renderUnifiedBar renders an IDM-style bar of total width `width` cells
// where each chunk fills its own slice of the file's byte range in place,
// with red boundary markers at chunk starts.
//
// chunks[i] gives the (offset, size) of worker i; downloaded[i] is its
// cumulative bytes. `done` forces all chunks to display as fully filled.
func renderUnifiedBar(
	width int,
	size int64,
	chunks []ChunkRange,
	downloaded []int64,
	done bool,
	styles Styles,
) string {
	if width < 1 || size <= 0 || len(chunks) == 0 {
		return ""
	}

	type cell struct {
		ch rune
		st *lipgloss.Style
	}
	cells := make([]cell, width)
	empty := styles.BarEmpty
	full := styles.BarFull
	tip := styles.BarTip
	boundary := styles.Boundary
	for i := range cells {
		cells[i] = cell{ch: '░', st: &empty}
	}

	const eighths = " ▏▎▍▌▋▊▉█"
	wf := float64(width)
	sf := float64(size)

	for i, c := range chunks {
		if c.Size <= 0 {
			continue
		}
		startCell := float64(c.Offset) / sf * wf
		endCell := float64(c.Offset+c.Size) / sf * wf
		dl := downloaded[i]
		if done || dl > c.Size {
			dl = c.Size
		}
		doneCell := float64(c.Offset+dl) / sf * wf

		// Fill cells in [floor(startCell), ceil(endCell)).
		sCellInt := int(startCell)
		eCellInt := int(endCell)
		if endCell > float64(eCellInt) {
			eCellInt++
		}
		if eCellInt > width {
			eCellInt = width
		}

		for ci := sCellInt; ci < eCellInt; ci++ {
			cellStart := float64(ci)
			cellEnd := float64(ci + 1)
			// chunk coverage of this cell (clamp to chunk range)
			coverStart := cellStart
			if startCell > coverStart {
				coverStart = startCell
			}
			coverEnd := cellEnd
			if endCell < coverEnd {
				coverEnd = endCell
			}
			if coverEnd <= coverStart {
				continue
			}
			// filled portion of the chunk coverage in this cell
			fillEnd := doneCell
			if fillEnd > coverEnd {
				fillEnd = coverEnd
			}
			fillStart := coverStart
			if fillStart > fillEnd {
				fillStart = fillEnd
			}
			filledFrac := fillEnd - fillStart
			if filledFrac >= (coverEnd - coverStart) {
				// fully filled by this chunk
				cells[ci] = cell{ch: '█', st: &full}
			} else if filledFrac > 0 {
				// partial fill: render eighths anchored at left of cell
				e := int(filledFrac * 8)
				if e < 1 {
					e = 1
				}
				if e > 8 {
					e = 8
				}
				cells[ci] = cell{ch: []rune(eighths)[e], st: &tip}
			}
			// else: keep empty
		}

		// Boundary marker on the chunk-start cell for non-first chunks.
		if i > 0 && sCellInt < width {
			cells[sCellInt] = cell{ch: '│', st: &boundary}
		}
	}

	var b strings.Builder
	for _, cl := range cells {
		b.WriteString(cl.st.Render(string(cl.ch)))
	}
	return b.String()
}

// padRight pads s with spaces to visual width w.
func padRight(s string, w int) string {
	vw := lipgloss.Width(s)
	if vw >= w {
		return s
	}
	return s + strings.Repeat(" ", w-vw)
}
