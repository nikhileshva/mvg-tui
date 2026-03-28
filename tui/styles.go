package tui

import "github.com/charmbracelet/lipgloss"

// MVG brand colors by transport type.
var (
	ColorUBahn = lipgloss.Color("#00649a")
	ColorSBahn = lipgloss.Color("#408335")
	ColorTram  = lipgloss.Color("#d4001a")
	ColorBus   = lipgloss.Color("#6e3b77")
	ColorBahn  = lipgloss.Color("#333333")

	ColorDelay     = lipgloss.Color("#d4001a")
	ColorOnTime    = lipgloss.Color("#408335")
	ColorCancelled = lipgloss.Color("#888888")
	colorWhite     = lipgloss.Color("#ffffff")
	colorMuted     = lipgloss.Color("#888888")
)

// Transport type label styles.
var (
	StyleUBahn = lipgloss.NewStyle().Foreground(colorWhite).Background(ColorUBahn).Bold(true).Padding(0, 1)
	StyleSBahn = lipgloss.NewStyle().Foreground(colorWhite).Background(ColorSBahn).Bold(true).Padding(0, 1)
	StyleTram  = lipgloss.NewStyle().Foreground(colorWhite).Background(ColorTram).Bold(true).Padding(0, 1)
	StyleBus   = lipgloss.NewStyle().Foreground(colorWhite).Background(ColorBus).Bold(true).Padding(0, 1)
	StyleBahn  = lipgloss.NewStyle().Foreground(colorWhite).Background(ColorBahn).Bold(true).Padding(0, 1)
)

// UI element styles.
var (
	StyleTitle       = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	StyleHeader      = lipgloss.NewStyle().Bold(true).Foreground(colorMuted)
	StyleFooter      = lipgloss.NewStyle().Foreground(colorMuted)
	StyleDelay       = lipgloss.NewStyle().Foreground(ColorDelay)
	StyleOnTime      = lipgloss.NewStyle().Foreground(ColorOnTime)
	StyleCancelled   = lipgloss.NewStyle().Foreground(ColorCancelled).Strikethrough(true)
	StyleError       = lipgloss.NewStyle().Foreground(ColorDelay).Bold(true)
	StyleStationName = lipgloss.NewStyle().Bold(true).Foreground(ColorUBahn)
)

// TransportStyle returns the lipgloss style for a transport type label.
func TransportStyle(transportType string) lipgloss.Style {
	switch transportType {
	case "UBAHN":
		return StyleUBahn
	case "SBAHN":
		return StyleSBahn
	case "TRAM":
		return StyleTram
	case "BUS", "REGIONAL_BUS":
		return StyleBus
	case "BAHN":
		return StyleBahn
	default:
		return lipgloss.NewStyle().Padding(0, 1)
	}
}
