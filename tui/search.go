package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
)

const debounceInterval = 300 * time.Millisecond

type searchResultsMsg struct {
	query   string
	results []mvg.Station
	err     error
}

type stationSelectedMsg struct {
	station mvg.Station
}

type debounceMsg struct {
	query string
}

// SearchModel renders a station search input and result list.
type SearchModel struct {
	Input     textinput.Model
	Results   []mvg.Station
	Cursor    int
	Loading   bool
	Err       error
	Width     int
	lastQuery string
	client    mvg.API
}

// NewSearchModel creates a focused station search view.
func NewSearchModel(width int) SearchModel {
	input := textinput.New()
	input.Placeholder = "Type a station name..."
	input.CharLimit = 100
	input.Width = max(width-4, 10)
	input.Focus()

	return SearchModel{
		Input: input,
		Width: width,
	}
}

// SetClient wires the search model to an MVG API implementation.
func (m *SearchModel) SetClient(client mvg.API) {
	m.client = client
}

// CursorDown moves the selected result down by one row.
func (m *SearchModel) CursorDown() {
	if m.Cursor < len(m.Results)-1 {
		m.Cursor++
	}
}

// CursorUp moves the selected result up by one row.
func (m *SearchModel) CursorUp() {
	if m.Cursor > 0 {
		m.Cursor--
	}
}

// Selected returns the currently highlighted station.
func (m *SearchModel) Selected() mvg.Station {
	if m.Cursor >= 0 && m.Cursor < len(m.Results) {
		return m.Results[m.Cursor]
	}

	return mvg.Station{}
}

// Init starts the text input cursor blink.
func (m SearchModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles keyboard input and async search messages.
func (m SearchModel) Update(msg tea.Msg) (SearchModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "down", "j":
			m.CursorDown()
			return m, nil
		case "up", "k":
			m.CursorUp()
			return m, nil
		case "enter":
			if len(m.Results) == 0 {
				return m, nil
			}
			return m, func() tea.Msg {
				return stationSelectedMsg{station: m.Selected()}
			}
		}

	case debounceMsg:
		if msg.query == strings.TrimSpace(m.Input.Value()) && m.client != nil {
			m.Loading = true
			return m, m.searchCmd(msg.query)
		}
		return m, nil

	case searchResultsMsg:
		m.Loading = false
		if msg.err != nil {
			m.Err = msg.err
			return m, nil
		}

		m.Results = msg.results
		m.Cursor = 0
		m.Err = nil
		return m, nil
	}

	var cmd tea.Cmd
	m.Input, cmd = m.Input.Update(msg)

	query := strings.TrimSpace(m.Input.Value())
	if query != m.lastQuery {
		m.lastQuery = query
		m.Results = nil
		m.Cursor = 0
		m.Err = nil

		if len(query) >= 2 {
			return m, tea.Batch(cmd, tea.Tick(debounceInterval, func(time.Time) tea.Msg {
				return debounceMsg{query: query}
			}))
		}
	}

	return m, cmd
}

// View renders the search input and current result state.
func (m SearchModel) View() string {
	var b strings.Builder

	width := max(m.Width, 1)
	b.WriteString(StyleTitle.Render("Search Station"))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n\n")
	b.WriteString("  ")
	b.WriteString(m.Input.View())
	b.WriteString("\n\n")

	switch {
	case m.Loading:
		b.WriteString("  Searching...\n")
	case m.Err != nil:
		b.WriteString("  ")
		b.WriteString(StyleError.Render(fmt.Sprintf("Error: %v", m.Err)))
		b.WriteString("\n")
	case len(m.Results) > 0:
		for i, station := range m.Results {
			cursor := "  "
			if i == m.Cursor {
				cursor = "> "
			}
			b.WriteString(fmt.Sprintf("%s%s (%s)\n", cursor, station.Name, transportTypesLabel(station.TransportTypes)))
		}
	case len(strings.TrimSpace(m.Input.Value())) >= 2:
		b.WriteString("  No stations found.\n")
	}

	b.WriteString("\n")
	b.WriteString(StyleFooter.Render("[↑/↓] navigate  [Enter] select  [Esc] back"))

	return b.String()
}

func (m SearchModel) searchCmd(query string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		results, err := m.client.SearchStations(ctx, query)
		return searchResultsMsg{
			query:   query,
			results: results,
			err:     err,
		}
	}
}

func transportTypesLabel(types []mvg.TransportType) string {
	if len(types) == 0 {
		return "unknown"
	}

	labels := make([]string, len(types))
	for i, transportType := range types {
		labels[i] = string(transportType)
	}

	return strings.Join(labels, ", ")
}
