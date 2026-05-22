package dlprogress

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Option configures a Model.
type Option func(*Model)

// WithWidth sets the total rendering width in cells. Defaults to 80.
func WithWidth(w int) Option {
	return func(m *Model) {
		if w > 20 {
			m.width = w
		}
	}
}

// WithShowWorkers toggles per-worker mini-bar rendering. Default: true.
func WithShowWorkers(show bool) Option {
	return func(m *Model) { m.showWorkers = show }
}

// WithWorkerBarWidth sets the width of each per-worker mini bar.
// Defaults to 6.
func WithWorkerBarWidth(w int) Option {
	return func(m *Model) {
		if w >= 2 {
			m.workerBarWidth = w
		}
	}
}

// WithRefreshRate sets how often the model emits internal ticks for
// animation and ETA updates. Defaults to 100ms.
func WithRefreshRate(d time.Duration) Option {
	return func(m *Model) {
		if d >= 16*time.Millisecond {
			m.refreshRate = d
		}
	}
}

// WithStyles overrides the default lipgloss styles.
func WithStyles(s Styles) Option {
	return func(m *Model) { m.styles = s }
}

// Styles controls the look of the rendered UI.
type Styles struct {
	Name      lipgloss.Style
	Size      lipgloss.Style
	BarFull   lipgloss.Style
	BarEmpty  lipgloss.Style
	BarTip    lipgloss.Style
	Percent   lipgloss.Style
	Speed     lipgloss.Style
	ETA       lipgloss.Style
	Worker    lipgloss.Style
	Done      lipgloss.Style
	Error     lipgloss.Style
	Separator lipgloss.Style
}

// DefaultStyles returns a pleasant default style set.
func DefaultStyles() Styles {
	return Styles{
		Name:      lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")),
		Size:      lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		BarFull:   lipgloss.NewStyle().Foreground(lipgloss.Color("36")),
		BarEmpty:  lipgloss.NewStyle().Foreground(lipgloss.Color("238")),
		BarTip:    lipgloss.NewStyle().Foreground(lipgloss.Color("48")),
		Percent:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("48")),
		Speed:     lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
		ETA:       lipgloss.NewStyle().Foreground(lipgloss.Color("141")),
		Worker:    lipgloss.NewStyle().Foreground(lipgloss.Color("33")),
		Done:      lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),
		Error:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196")),
		Separator: lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
	}
}
