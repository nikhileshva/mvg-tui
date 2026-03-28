package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	mvg "github.com/nikhileshva/go-mvg"
)

const maxVisibleStops = 3

var (
	styleBorder    = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	styleTimeBold  = lipgloss.NewStyle().Bold(true)
	styleTransfer  = lipgloss.NewStyle().Foreground(lipgloss.Color("#d4a017"))
	styleDim       = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
	styleSelected  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00649a"))
	styleOccupancy = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
)

// ConnectionModel renders a connections board between two stations.
type ConnectionModel struct {
	FromName    string
	ToName      string
	Routes      []mvg.Route
	Loading     bool
	Err         error
	Width       int
	LastUpdated time.Time
	Cursor      int
	Expanded    bool
}

// NewConnectionModel creates the connection board view state.
func NewConnectionModel(from, to string, width int) ConnectionModel {
	return ConnectionModel{
		FromName: from,
		ToName:   to,
		Width:    width,
	}
}

// View renders the current connection board state.
func (m ConnectionModel) View() string {
	var b strings.Builder

	width := max(m.Width, 1)
	title := StyleTitle.Render("MVG Connections")
	route := StyleStationName.Render(m.FromName + " → " + m.ToName)
	gap := width - lipgloss.Width(title) - lipgloss.Width(route)
	if gap < 1 {
		gap = 1
	}

	b.WriteString(title)
	b.WriteString(strings.Repeat(" ", gap))
	b.WriteString(route)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n")

	switch {
	case m.Loading && len(m.Routes) == 0:
		b.WriteString("\n  Loading connections...\n")
		return b.String()
	case m.Err != nil && len(m.Routes) == 0:
		b.WriteString("\n  ")
		b.WriteString(StyleError.Render(fmt.Sprintf("Error: %v", m.Err)))
		b.WriteString("\n")
		return b.String()
	case len(m.Routes) == 0:
		b.WriteString("\n  No connections found.\n")
		return b.String()
	}

	for i, route := range m.Routes {
		selected := i == m.Cursor
		expanded := selected && m.Expanded
		b.WriteString(renderRouteCard(route, selected, expanded, width))
		if i < len(m.Routes)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n")
	b.WriteString(StyleFooter.Render(formatConnectionFooter(m.LastUpdated, m.Loading)))

	return b.String()
}

// renderRouteCard draws a single route as a compact summary or expanded detail.
func renderRouteCard(route mvg.Route, selected, expanded bool, width int) string {
	if len(route.Parts) == 0 {
		return ""
	}

	var b strings.Builder

	dur, _ := route.TotalDuration()
	changes := route.NumChanges()
	firstPart := route.Parts[0]
	lastPart := route.Parts[len(route.Parts)-1]

	depTime := parseTimeShort(firstPart.From.PlannedDeparture)
	arrTime := parseTimeShort(lastPart.To.PlannedDeparture)
	depDelay := firstPart.From.DepartureDelayInMinutes
	arrDelay := lastPart.To.ArrivalDelayInMinutes

	// --- Line badges: S4 › U5 ---
	var badges []string
	for _, part := range route.Parts {
		badges = append(badges, TransportStyle(string(part.Line.TransportType)).Render(part.Line.Label))
	}
	badgeStr := strings.Join(badges, styleDim.Render(" › "))

	// --- Summary line ---
	marker := "  "
	if selected {
		marker = styleSelected.Render("> ")
	}

	depStr := styleTimeBold.Render(depTime)
	if depDelay > 0 {
		depStr += StyleDelay.Render(fmt.Sprintf(" +%d", depDelay))
	}
	arrStr := styleTimeBold.Render(arrTime)
	if arrDelay > 0 {
		arrStr += StyleDelay.Render(fmt.Sprintf(" +%d", arrDelay))
	}

	timeRange := depStr + styleDim.Render(" → ") + arrStr

	changesStr := styleDim.Render("direct")
	if changes == 1 {
		changesStr = styleDim.Render("1 change")
	} else if changes > 1 {
		changesStr = styleDim.Render(fmt.Sprintf("%d changes", changes))
	}

	durStr := styleDim.Render(formatDuration(dur))

	summary := fmt.Sprintf("%s%s   %s   %s   %s", marker, timeRange, durStr, changesStr, badgeStr)

	if expanded {
		border := styleBorder.Render
		boxTop := border("  ┌" + strings.Repeat("─", max(width-4, 1)))
		boxBot := border("  └" + strings.Repeat("─", max(width-4, 1)))

		b.WriteString(summary)
		b.WriteString("\n")
		b.WriteString(boxTop)
		b.WriteString("\n")

		for j, part := range route.Parts {
			renderLegExpanded(&b, part, width)
			if j < len(route.Parts)-1 {
				renderTransfer(&b, part, route.Parts[j+1], width)
			}
		}

		b.WriteString(boxBot)
		b.WriteString("\n")
	} else {
		b.WriteString(summary)
		b.WriteString("\n")
	}

	return b.String()
}

// renderLegExpanded draws a single transit leg with departure, intermediate stops, and arrival.
func renderLegExpanded(b *strings.Builder, part mvg.RoutePart, width int) {
	border := styleBorder.Render
	label := TransportStyle(string(part.Line.TransportType)).Render(fmt.Sprintf(" %s ", part.Line.Label))

	// Departure station
	depTime := styleTimeBold.Render(parseTimeShort(part.From.PlannedDeparture))
	depDelay := ""
	if part.From.DepartureDelayInMinutes > 0 {
		depDelay = " " + StyleDelay.Render(fmt.Sprintf("+%d", part.From.DepartureDelayInMinutes))
	}
	platform := ""
	if part.From.Platform > 0 {
		platform = styleDim.Render(fmt.Sprintf("  Gl.%d", part.From.Platform))
	}

	fromName := part.From.Name
	dest := styleDim.Render(fmt.Sprintf("→ %s", part.Line.Destination))

	b.WriteString(fmt.Sprintf("  %s  %s  %s%s  %s%s  %s\n",
		border("│"), label, depTime, depDelay, fromName, platform, dest))

	// Intermediate stops
	stops := part.IntermediateStops
	if len(stops) > 0 {
		showCount := min(maxVisibleStops, len(stops))
		hidden := len(stops) - showCount

		for i := 0; i < showCount; i++ {
			stop := stops[i]
			stopTime := styleDim.Render(parseTimeShort(stop.PlannedDeparture))
			stopName := styleDim.Render(stop.Name)
			b.WriteString(fmt.Sprintf("  %s         %s  %s  %s\n",
				border("│"), border("│"), stopTime, stopName))
		}

		if hidden > 0 {
			b.WriteString(fmt.Sprintf("  %s         %s  %s\n",
				border("│"), border("│"), styleDim.Render(fmt.Sprintf("⋮ %d more stops", hidden))))
		}
	}

	// Arrival station
	arrTime := styleTimeBold.Render(parseTimeShort(part.To.PlannedDeparture))
	arrDelay := ""
	if part.To.ArrivalDelayInMinutes > 0 {
		arrDelay = " " + StyleDelay.Render(fmt.Sprintf("+%d", part.To.ArrivalDelayInMinutes))
	}
	arrPlatform := ""
	if part.To.Platform > 0 {
		arrPlatform = styleDim.Render(fmt.Sprintf("  Gl.%d", part.To.Platform))
	}

	toName := part.To.Name

	b.WriteString(fmt.Sprintf("  %s         %s  %s%s  %s%s\n",
		border("│"), border("▼"), arrTime, arrDelay, toName, arrPlatform))
}

// renderTransfer draws the transfer between two legs.
func renderTransfer(b *strings.Builder, current, next mvg.RoutePart, width int) {
	border := styleBorder.Render

	parts := []string{}
	if current.InterchangePathDurationInMinutes > 0 {
		parts = append(parts, fmt.Sprintf("%d min walk", current.InterchangePathDurationInMinutes))
	}
	if next.ChangeStatus == "TIGHT" || current.ChangeStatus == "TIGHT" {
		parts = append(parts, StyleDelay.Render("tight"))
	}

	transferInfo := "change"
	if len(parts) > 0 {
		transferInfo = strings.Join(parts, " · ")
	}

	b.WriteString(fmt.Sprintf("  %s\n", border("│")))
	b.WriteString(fmt.Sprintf("  %s         %s %s\n", border("│"), styleTransfer.Render("↓"), styleTransfer.Render(transferInfo)))
	b.WriteString(fmt.Sprintf("  %s\n", border("│")))
}

func formatConnectionFooter(lastUpdated time.Time, loading bool) string {
	keys := "[↑/↓] select  [Enter] details  [H]ome  [O]ffice  [S]earch  [R]efresh  [Q]uit"
	if loading {
		return keys + "   refreshing..."
	}
	if !lastUpdated.IsZero() {
		return keys + fmt.Sprintf("   updated %s", lastUpdated.Format("15:04:05"))
	}
	return keys
}

func parseTimeShort(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return "??:??"
	}
	return t.Format("15:04")
}

func formatDuration(d time.Duration) string {
	minutes := int(d.Minutes())
	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}
	return fmt.Sprintf("%dh%02d", minutes/60, minutes%60)
}
