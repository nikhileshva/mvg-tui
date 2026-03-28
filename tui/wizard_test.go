package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
)

func TestWizardModel_AdvancesThroughStationsAndSavesConfig(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	client := &fakeWizardAPI{
		resultsByQuery: map[string][]mvg.Station{
			"Home":   {{Name: "Marienplatz", GlobalID: "de:09162:2"}},
			"Office": {{Name: "Hauptbahnhof", GlobalID: "de:09162:6"}},
		},
	}

	m := NewWizardModel(client, 80)

	updated, cmd := m.Update(stationSelectedMsg{station: mvg.Station{Name: "Marienplatz", GlobalID: "de:09162:2"}})
	m = updated.(WizardModel)
	if m.step != wizardOffice {
		t.Fatalf("expected office step, got %v", m.step)
	}
	if cmd == nil {
		t.Fatal("expected search init command for office step")
	}

	updated, cmd = m.Update(stationSelectedMsg{station: mvg.Station{Name: "Hauptbahnhof", GlobalID: "de:09162:6"}})
	m = updated.(WizardModel)
	if m.step != wizardConfirm {
		t.Fatalf("expected confirm step, got %v", m.step)
	}
	view := m.View()
	if !strings.Contains(view, "Marienplatz") || !strings.Contains(view, "Hauptbahnhof") {
		t.Fatalf("expected selected stations in confirm view: %s", view)
	}

	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(WizardModel)
	if cmd == nil {
		t.Fatal("expected save command from confirm step")
	}

	msg := cmd()
	doneMsg, ok := msg.(wizardDoneMsg)
	if !ok {
		t.Fatalf("expected wizardDoneMsg, got %T", msg)
	}
	updated, cmd = m.Update(doneMsg)
	m = updated.(WizardModel)
	if !m.Done {
		t.Fatal("expected wizard to be marked done")
	}
	if cmd == nil {
		t.Fatal("expected confirm success to return a quit command")
	}
	if m.SavedCfg.Stations.Home != "Marienplatz" || m.SavedCfg.Stations.Office != "Hauptbahnhof" {
		t.Fatalf("unexpected saved config: %+v", m.SavedCfg.Stations)
	}

	savedPath := config.ConfigPath()
	if _, err := os.Stat(savedPath); err != nil {
		t.Fatalf("expected config file at %s: %v", savedPath, err)
	}
}

func TestWizardModel_CancelRestartsHomeStep(t *testing.T) {
	client := &fakeWizardAPI{}
	m := NewWizardModel(client, 80)
	m.step = wizardConfirm
	m.homeStation = mvg.Station{Name: "Marienplatz", GlobalID: "de:09162:2"}
	m.officeStation = mvg.Station{Name: "Hauptbahnhof", GlobalID: "de:09162:6"}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	m = updated.(WizardModel)
	if m.step != wizardHome {
		t.Fatalf("expected home step after cancel, got %v", m.step)
	}
	if m.homeStation.Name != "" || m.officeStation.Name != "" {
		t.Fatalf("expected selections to reset, got home=%q office=%q", m.homeStation.Name, m.officeStation.Name)
	}
	if cmd == nil {
		t.Fatal("expected search init command after cancel")
	}
}

type fakeWizardAPI struct {
	resultsByQuery map[string][]mvg.Station
	queries        []string
}

func (f *fakeWizardAPI) SearchStations(_ context.Context, query string) ([]mvg.Station, error) {
	f.queries = append(f.queries, query)
	if results, ok := f.resultsByQuery[query]; ok {
		return results, nil
	}
	return nil, nil
}

func (f *fakeWizardAPI) Departures(context.Context, string, *mvg.DepartureOptions) ([]mvg.Departure, error) {
	return nil, nil
}

func (f *fakeWizardAPI) Routes(context.Context, string, string, *mvg.RouteOptions) ([]mvg.Route, error) {
	return nil, nil
}

func TestWizardModel_ConfigPathResolvesInsideTempHome(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	path := config.ConfigPath()
	if !strings.HasPrefix(path, filepath.Clean(configHome)) {
		t.Fatalf("expected config path under temp home, got %s", path)
	}
}
