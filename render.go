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

// padRight pads s with spaces to visual width w.
func padRight(s string, w int) string {
	vw := lipgloss.Width(s)
	if vw >= w {
		return s
	}
	return s + strings.Repeat(" ", w-vw)
}
