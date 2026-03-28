package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	mvg "github.com/nikhileshva/go-mvg"
)

// DepartureModel renders a departure board for a station.
type DepartureModel struct {
	StationName string
	Departures  []mvg.Departure
	Loading     bool
	Err         error
	Width       int
	LastUpdated time.Time
}

// NewDepartureModel creates the departure board view state.
func NewDepartureModel(station string, width int) DepartureModel {
	return DepartureModel{
		StationName: station,
		Width:       width,
	}
}

// View renders the current departure board state.
func (m DepartureModel) View() string {
	var b strings.Builder

	width := max(m.Width, 1)
	title := StyleTitle.Render("MVG Departures")
	station := StyleStationName.Render(m.StationName)
	gap := width - lipgloss.Width(title) - lipgloss.Width(station)
	if gap < 1 {
		gap = 1
	}

	b.WriteString(title)
	b.WriteString(strings.Repeat(" ", gap))
	b.WriteString(station)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n")

	switch {
	case m.Loading && len(m.Departures) == 0:
		b.WriteString("\n  Loading departures...\n")
		return b.String()
	case m.Err != nil && len(m.Departures) == 0:
		b.WriteString("\n  ")
		b.WriteString(StyleError.Render(fmt.Sprintf("Error: %v", m.Err)))
		b.WriteString("\n")
		return b.String()
	case len(m.Departures) == 0:
		b.WriteString("\n  No departures scheduled.\n")
		return b.String()
	}

	b.WriteString(StyleHeader.Render(formatHeader(width)))
	b.WriteString("\n")

	now := time.Now()
	for _, departure := range m.Departures {
		b.WriteString(formatDepartureRow(departure, now, width))
		b.WriteString("\n")
	}

	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n")
	b.WriteString(StyleFooter.Render(formatFooter(m.LastUpdated, m.Loading)))

	return b.String()
}

func formatHeader(width int) string {
	if width < 60 {
		return fmt.Sprintf("  %-6s %-20s %s", "LINE", "DESTINATION", "DEPARTS")
	}

	return fmt.Sprintf("  %-6s %-28s %-10s %s", "LINE", "DESTINATION", "PLATFORM", "DEPARTS")
}

func formatDepartureRow(d mvg.Departure, now time.Time, width int) string {
	label := TransportStyle(string(d.TransportType)).Render(fmt.Sprintf("%-4s", d.Label))

	maxDest := 28
	if width < 60 {
		maxDest = 20
	}

	destination := d.Destination
	if len(destination) > maxDest {
		destination = destination[:maxDest-1] + "…"
	}

	timeText := departureTimeText(d, now)
	platform := ""
	if d.Platform > 0 {
		platform = fmt.Sprintf("Gl. %d", d.Platform)
	}

	if width < 60 {
		return fmt.Sprintf("  %s %-*s %s", label, maxDest, destination, timeText)
	}

	return fmt.Sprintf("  %s %-*s %-10s %s", label, maxDest, destination, platform, timeText)
}

func departureTimeText(d mvg.Departure, now time.Time) string {
	if d.Cancelled {
		return StyleCancelled.Render("cancelled")
	}

	minutes := d.MinutesUntil(now)
	var base string
	if minutes <= 0 {
		base = StyleOnTime.Render("now")
	} else {
		base = fmt.Sprintf("%d min", minutes)
	}

	if d.DelayMinutes > 0 {
		base += " " + StyleDelay.Render(fmt.Sprintf("+%d", d.DelayMinutes))
	}

	return base
}

func formatFooter(lastUpdated time.Time, loading bool) string {
	keys := "[H]ome  [O]ffice  [S]earch  [R]efresh  [Q]uit"
	if loading {
		return keys + "   refreshing..."
	}
	if !lastUpdated.IsZero() {
		return keys + fmt.Sprintf("   updated %s", lastUpdated.Format("15:04:05"))
	}

	return keys
}
