package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
)

type fakeSearchAPI struct {
	results []mvg.Station
	err     error
	queries []string
}

func (f *fakeSearchAPI) SearchStations(_ context.Context, query string) ([]mvg.Station, error) {
	f.queries = append(f.queries, query)
	return f.results, f.err
}

func (f *fakeSearchAPI) Departures(context.Context, string, *mvg.DepartureOptions) ([]mvg.Departure, error) {
	return nil, nil
}

func (f *fakeSearchAPI) Routes(context.Context, string, string, *mvg.RouteOptions) ([]mvg.Route, error) {
	return nil, nil
}

func TestSearchModel_View_Empty(t *testing.T) {
	m := NewSearchModel(80)

	view := m.View()
	if !strings.Contains(view, "Search Station") {
		t.Fatalf("expected search title in view: %s", view)
	}
}

func TestSearchModel_View_Loading(t *testing.T) {
	m := NewSearchModel(80)
	m.Loading = true

	view := m.View()
	if !strings.Contains(view, "Searching...") {
		t.Fatalf("expected loading state in view: %s", view)
	}
}

func TestSearchModel_SetResults(t *testing.T) {
	m := NewSearchModel(80)
	m.Results = []mvg.Station{
		{Name: "Marienplatz", GlobalID: "de:09162:2"},
		{Name: "Hauptbahnhof", GlobalID: "de:09162:6"},
	}

	view := m.View()
	if !strings.Contains(view, "Marienplatz") {
		t.Fatalf("expected Marienplatz in results: %s", view)
	}
}

func TestSearchModel_Selection(t *testing.T) {
	m := NewSearchModel(80)
	m.Results = []mvg.Station{
		{Name: "Marienplatz", GlobalID: "de:09162:2"},
		{Name: "Hauptbahnhof", GlobalID: "de:09162:6"},
	}

	if m.Cursor != 0 {
		t.Fatalf("expected cursor 0, got %d", m.Cursor)
	}

	m.CursorDown()
	if m.Cursor != 1 {
		t.Fatalf("expected cursor 1, got %d", m.Cursor)
	}

	m.CursorDown()
	if m.Cursor != 1 {
		t.Fatalf("expected cursor 1 after clamp, got %d", m.Cursor)
	}

	m.CursorUp()
	if m.Cursor != 0 {
		t.Fatalf("expected cursor 0 after moving up, got %d", m.Cursor)
	}

	selected := m.Selected()
	if selected.Name != "Marienplatz" {
		t.Fatalf("expected Marienplatz, got %s", selected.Name)
	}
}

func TestSearchModel_Update_TypingStartsDebounce(t *testing.T) {
	m := NewSearchModel(80)

	var cmd tea.Cmd
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("M")})
	if cmd == nil {
		t.Fatal("expected text input update command for first rune")
	}

	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if cmd == nil {
		t.Fatal("expected debounce command when query reaches minimum length")
	}
}

func TestSearchModel_Update_DebounceRunsSearch(t *testing.T) {
	client := &fakeSearchAPI{
		results: []mvg.Station{{Name: "Marienplatz", GlobalID: "de:09162:2"}},
	}
	m := NewSearchModel(80)
	m.SetClient(client)
	m.Input.SetValue("Mar")

	updated, cmd := m.Update(debounceMsg{query: "Mar"})
	if !updated.Loading {
		t.Fatal("expected loading to be set while search is in flight")
	}
	if cmd == nil {
		t.Fatal("expected search command from matching debounce message")
	}

	msg := cmd()
	resultsMsg, ok := msg.(searchResultsMsg)
	if !ok {
		t.Fatalf("expected searchResultsMsg, got %T", msg)
	}
	if len(resultsMsg.results) != 1 || resultsMsg.results[0].Name != "Marienplatz" {
		t.Fatalf("unexpected search results: %+v", resultsMsg.results)
	}
	if len(client.queries) != 1 || client.queries[0] != "Mar" {
		t.Fatalf("expected search query Mar, got %v", client.queries)
	}
}

func TestSearchModel_Update_EnterSelectsHighlightedStation(t *testing.T) {
	m := NewSearchModel(80)
	m.Results = []mvg.Station{
		{Name: "Marienplatz", GlobalID: "de:09162:2"},
		{Name: "Hauptbahnhof", GlobalID: "de:09162:6"},
	}
	m.Cursor = 1

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected command when selecting a station")
	}

	msg := cmd()
	selected, ok := msg.(stationSelectedMsg)
	if !ok {
		t.Fatalf("expected stationSelectedMsg, got %T", msg)
	}
	if selected.station.Name != "Hauptbahnhof" {
		t.Fatalf("expected Hauptbahnhof, got %s", selected.station.Name)
	}
	if updated.Cursor != 1 {
		t.Fatalf("expected cursor to remain on selected row, got %d", updated.Cursor)
	}
}
