package dlprogress

import (
	"fmt"
	"time"
)

// humanBytes formats a byte count using IEC units.
func humanBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	suffix := "KMGTPE"[exp]
	return fmt.Sprintf("%.2f %ciB", float64(n)/float64(div), suffix)
}

// humanRate formats a bytes/second rate.
func humanRate(bps float64) string {
	if bps <= 0 || bps != bps { // NaN / non-positive
		return "  -- B/s"
	}
	const unit = 1024.0
	suffixes := []string{"B/s", "KiB/s", "MiB/s", "GiB/s", "TiB/s"}
	i := 0
	for bps >= unit && i < len(suffixes)-1 {
		bps /= unit
		i++
	}
	return fmt.Sprintf("%6.2f %s", bps, suffixes[i])
}

// humanDuration prints a short ETA. Returns "--:--" if d is unknown.
func humanDuration(d time.Duration) string {
	if d <= 0 {
		return "--:--"
	}
	if d > 99*time.Hour {
		return ">99h"
	}
	secs := int(d.Seconds())
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
