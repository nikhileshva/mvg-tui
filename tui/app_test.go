package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
)

type fakeAppAPI struct {
	stations       []mvg.Station
	departures     []mvg.Departure
	routes         []mvg.Route
	searchErr      error
	departuresErr  error
	routesErr      error
	searchQueries  []string
	departureCalls []string
}

func (f *fakeAppAPI) SearchStations(_ context.Context, query string) ([]mvg.Station, error) {
	f.searchQueries = append(f.searchQueries, query)
	return f.stations, f.searchErr
}

func (f *fakeAppAPI) Departures(_ context.Context, stationID string, _ *mvg.DepartureOptions) ([]mvg.Departure, error) {
	f.departureCalls = append(f.departureCalls, stationID)
	return f.departures, f.departuresErr
}

func (f *fakeAppAPI) Routes(_ context.Context, _, _ string, _ *mvg.RouteOptions) ([]mvg.Route, error) {
	return f.routes, f.routesErr
}

func TestAppModel_Init(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init should return a command when a home station is configured")
	}
}

func TestAppModel_ViewSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	cfg.Stations.Office = "Garching-Forschungszentrum"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	if m.activeStation != "Marienplatz" {
		t.Fatalf("expected Marienplatz, got %s", m.activeStation)
	}

	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = newModel.(AppModel)
	if m.activeStation != "Garching-Forschungszentrum" {
		t.Fatalf("expected Garching-Forschungszentrum, got %s", m.activeStation)
	}

	newModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = newModel.(AppModel)
	if m.activeStation != "Marienplatz" {
		t.Fatalf("expected Marienplatz, got %s", m.activeStation)
	}
}

func TestAppModel_CLIOverride(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "Hauptbahnhof", "")
	if m.activeStation != "Hauptbahnhof" {
		t.Fatalf("expected Hauptbahnhof override, got %s", m.activeStation)
	}
}

func TestAppModel_Update_SearchKeySwitchesView(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = newModel.(AppModel)

	if m.view != viewSearch {
		t.Fatalf("expected search view, got %v", m.view)
	}
	if cmd == nil {
		t.Fatal("expected search init command when entering search view")
	}
	if !strings.Contains(m.View(), "Search Station") {
		t.Fatalf("expected search view render, got %s", m.View())
	}
}

func TestAppModel_Update_StationResolvedStartsFetch(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	newModel, cmd := m.Update(stationResolvedMsg{
		station: mvg.Station{Name: "Marienplatz", GlobalID: "de:09162:2"},
		target:  "from",
	})
	m = newModel.(AppModel)

	if m.stationID != "de:09162:2" {
		t.Fatalf("expected station ID to be set, got %s", m.stationID)
	}
	if !m.departure.Loading {
		t.Fatal("expected departure model to enter loading state after station resolution")
	}
	if cmd == nil {
		t.Fatal("expected departures fetch command after station resolution")
	}
}

func TestAppModel_Update_StationSelectedHandoffsToDepartureBoard(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	m.view = viewSearch
	newModel, cmd := m.Update(stationSelectedMsg{
		station: mvg.Station{Name: "Hauptbahnhof", GlobalID: "de:09162:6"},
	})
	m = newModel.(AppModel)

	if m.view != viewDepartures {
		t.Fatalf("expected departures view after station selection, got %v", m.view)
	}
	if m.activeStation != "Hauptbahnhof" {
		t.Fatalf("expected active station Hauptbahnhof, got %s", m.activeStation)
	}
	if m.stationID != "de:09162:6" {
		t.Fatalf("expected station ID to be set, got %s", m.stationID)
	}
	if !m.departure.Loading {
		t.Fatal("expected departure board to enter loading state after selection")
	}
	if cmd == nil {
		t.Fatal("expected departures fetch command after station selection")
	}
}

func TestAppModel_Update_DeparturesStoresResults(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	newModel, _ := m.Update(departuresMsg{
		departures: []mvg.Departure{{Label: "U3", Destination: "Moosach"}},
		stationID:  "de:09162:2",
	})
	m = newModel.(AppModel)

	if len(m.departure.Departures) != 1 {
		t.Fatalf("expected 1 departure, got %d", len(m.departure.Departures))
	}
	if m.departure.Departures[0].Label != "U3" {
		t.Fatalf("expected U3 departure, got %+v", m.departure.Departures[0])
	}
	if m.departure.Loading {
		t.Fatal("expected loading to be false after departures arrive")
	}
}

func TestAppModel_Update_TickSchedulesRefresh(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	m.stationID = "de:09162:2"

	newModel, cmd := m.Update(tickMsg{})
	m = newModel.(AppModel)

	if !m.departure.Loading {
		t.Fatal("expected loading to be true when tick triggers refresh")
	}
	if cmd == nil {
		t.Fatal("expected refresh command batch on tick")
	}
}

func TestAppModel_ConnectionsView_WhenToFlagSet(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	m := NewAppModel(cfg, &fakeAppAPI{}, "Aubing", "Neuperlach Zentrum")
	if m.view != viewConnections {
		t.Fatalf("expected connections view when --to is set, got %v", m.view)
	}
	if m.toStation != "Neuperlach Zentrum" {
		t.Fatalf("expected toStation, got %q", m.toStation)
	}
}

func TestAppModel_DeparturesView_WhenOnlyFromSet(t *testing.T) {
	cfg := config.Default()

	m := NewAppModel(cfg, &fakeAppAPI{}, "Aubing", "")
	if m.view != viewDepartures {
		t.Fatalf("expected departures view when only --from is set, got %v", m.view)
	}
}

func TestAppModel_ConnectionsView_DefaultsToHomeOffice(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	cfg.Stations.Office = "Garching-Forschungszentrum"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")
	if m.view != viewConnections {
		t.Fatalf("expected connections view when home+office configured, got %v", m.view)
	}
	if m.activeStation != "Marienplatz" {
		t.Fatalf("expected from=home, got %q", m.activeStation)
	}
	if m.toStation != "Garching-Forschungszentrum" {
		t.Fatalf("expected to=office, got %q", m.toStation)
	}
}

func TestAppModel_Update_RoutesStoresResults(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Aubing"

	m := NewAppModel(cfg, &fakeAppAPI{}, "Aubing", "Neuperlach")
	newModel, _ := m.Update(routesMsg{
		routes: []mvg.Route{{Parts: []mvg.RoutePart{{Line: mvg.RouteLine{Label: "S4"}}}}},
	})
	m = newModel.(AppModel)

	if len(m.connection.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(m.connection.Routes))
	}
	if m.connection.Loading {
		t.Fatal("expected loading false after routes arrive")
	}
}

func TestAppModel_Update_ToStationResolved(t *testing.T) {
	cfg := config.Default()

	m := NewAppModel(cfg, &fakeAppAPI{}, "Aubing", "Neuperlach")
	m.stationID = "de:09162:1710" // from already resolved

	newModel, cmd := m.Update(stationResolvedMsg{
		station: mvg.Station{Name: "Neuperlach Zentrum", GlobalID: "de:09162:1030"},
		target:  "to",
	})
	m = newModel.(AppModel)

	if m.toStationID != "de:09162:1030" {
		t.Fatalf("expected toStationID set, got %q", m.toStationID)
	}
	if cmd == nil {
		t.Fatal("expected routes fetch command after both stations resolved")
	}
}

func TestAppModel_HomeKeyShowsConnectionsWhenBothConfigured(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	cfg.Stations.Office = "Garching"

	m := NewAppModel(cfg, &fakeAppAPI{}, "Aubing", "")
	m.view = viewDepartures

	newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = newModel.(AppModel)

	if m.view != viewConnections {
		t.Fatalf("expected connections view after pressing H with home+office, got %v", m.view)
	}
	if cmd == nil {
		t.Fatal("expected resolve commands")
	}
}

func TestAppModel_OfficeKeySwapsDirection(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	cfg.Stations.Office = "Garching"

	m := NewAppModel(cfg, &fakeAppAPI{}, "", "")

	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = newModel.(AppModel)

	if m.activeStation != "Garching" {
		t.Fatalf("expected office as from, got %q", m.activeStation)
	}
	if m.toStation != "Marienplatz" {
		t.Fatalf("expected home as to, got %q", m.toStation)
	}
}
