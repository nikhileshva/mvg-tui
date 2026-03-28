package tui

import (
	"strings"
	"testing"
	"time"

	mvg "github.com/nikhileshva/go-mvg"
)

func TestConnectionModel_Empty(t *testing.T) {
	m := NewConnectionModel("Aubing", "Neuperlach Zentrum", 80)

	view := m.View()
	if !strings.Contains(view, "Aubing") {
		t.Fatalf("expected from station in view: %s", view)
	}
	if !strings.Contains(view, "Neuperlach Zentrum") {
		t.Fatalf("expected to station in view: %s", view)
	}
	if !strings.Contains(view, "No connections found") {
		t.Fatalf("expected empty state: %s", view)
	}
}

func TestConnectionModel_Loading(t *testing.T) {
	m := NewConnectionModel("Aubing", "Neuperlach Zentrum", 80)
	m.Loading = true

	view := m.View()
	if !strings.Contains(view, "Loading connections") {
		t.Fatalf("expected loading state: %s", view)
	}
}

func sampleRoute() mvg.Route {
	return mvg.Route{
		Parts: []mvg.RoutePart{
			{
				From: mvg.RouteStop{Name: "Aubing", PlannedDeparture: "2026-03-28T10:19:00+01:00", DepartureDelayInMinutes: 3, Platform: 2},
				To:   mvg.RouteStop{Name: "Karlsplatz (Stachus)", PlannedDeparture: "2026-03-28T10:38:00+01:00", Platform: 1},
				Line: mvg.RouteLine{Label: "S4", TransportType: mvg.TransportSBahn, Destination: "Trudering"},
				IntermediateStops: []mvg.RouteStop{
					{Name: "Leienfelsstraße", PlannedDeparture: "2026-03-28T10:22:00+01:00"},
					{Name: "Pasing", PlannedDeparture: "2026-03-28T10:27:00+01:00"},
					{Name: "Laim", PlannedDeparture: "2026-03-28T10:30:00+01:00"},
					{Name: "Hirschgarten", PlannedDeparture: "2026-03-28T10:32:00+01:00"},
					{Name: "Donnersbergerbrücke", PlannedDeparture: "2026-03-28T10:34:00+01:00"},
				},
				InterchangePathDurationInMinutes: 3,
			},
			{
				From: mvg.RouteStop{Name: "Karlsplatz (Stachus)", PlannedDeparture: "2026-03-28T10:45:00+01:00", Platform: 2},
				To:   mvg.RouteStop{Name: "Neuperlach Zentrum", PlannedDeparture: "2026-03-28T10:59:00+01:00", Platform: 2},
				Line: mvg.RouteLine{Label: "U5", TransportType: mvg.TransportUBahn, Destination: "Neuperlach Süd"},
				IntermediateStops: []mvg.RouteStop{
					{Name: "Odeonsplatz", PlannedDeparture: "2026-03-28T10:47:00+01:00"},
					{Name: "Lehel", PlannedDeparture: "2026-03-28T10:48:00+01:00"},
				},
				ChangeStatus: "TIGHT",
			},
		},
	}
}

func TestConnectionModel_CompactView(t *testing.T) {
	m := NewConnectionModel("Aubing", "Neuperlach Zentrum", 100)
	m.Routes = []mvg.Route{sampleRoute()}

	view := m.View()
	if !strings.Contains(view, "10:19") {
		t.Fatalf("expected departure time: %s", view)
	}
	if !strings.Contains(view, "10:59") {
		t.Fatalf("expected arrival time: %s", view)
	}
	if !strings.Contains(view, "40 min") {
		t.Fatalf("expected duration: %s", view)
	}
	if !strings.Contains(view, "1 change") {
		t.Fatalf("expected change count: %s", view)
	}
	if !strings.Contains(view, "S4") {
		t.Fatalf("expected S4 badge: %s", view)
	}
	if !strings.Contains(view, "U5") {
		t.Fatalf("expected U5 badge: %s", view)
	}
	// Compact view should NOT show intermediate stops
	if strings.Contains(view, "Pasing") {
		t.Fatalf("compact view should not show intermediate stops: %s", view)
	}
}

func TestConnectionModel_ExpandedView(t *testing.T) {
	m := NewConnectionModel("Aubing", "Neuperlach Zentrum", 100)
	m.Routes = []mvg.Route{sampleRoute()}
	m.Expanded = true

	view := m.View()
	// Expanded should show box borders
	if !strings.Contains(view, "┌") {
		t.Fatalf("expected box top border: %s", view)
	}
	if !strings.Contains(view, "└") {
		t.Fatalf("expected box bottom border: %s", view)
	}
	// Should show departure stations
	if !strings.Contains(view, "Aubing") {
		t.Fatalf("expected departure station: %s", view)
	}
	if !strings.Contains(view, "Karlsplatz (Stachus)") {
		t.Fatalf("expected transfer station: %s", view)
	}
	// Should show some intermediate stops (max 3)
	if !strings.Contains(view, "Leienfelsstraße") {
		t.Fatalf("expected first intermediate stop: %s", view)
	}
	// Should show "more stops" for hidden ones
	if !strings.Contains(view, "more stops") {
		t.Fatalf("expected 'more stops' indicator: %s", view)
	}
	// Should show transfer info
	if !strings.Contains(view, "3 min walk") {
		t.Fatalf("expected walk duration: %s", view)
	}
	if !strings.Contains(view, "tight") {
		t.Fatalf("expected tight connection indicator: %s", view)
	}
	// Should show platform info
	if !strings.Contains(view, "Gl.2") {
		t.Fatalf("expected platform info: %s", view)
	}
	// Should show line destination
	if !strings.Contains(view, "Trudering") {
		t.Fatalf("expected line destination: %s", view)
	}
}

func TestConnectionModel_DelayShown(t *testing.T) {
	m := NewConnectionModel("A", "B", 80)
	m.Routes = []mvg.Route{
		{
			Parts: []mvg.RoutePart{
				{
					From: mvg.RouteStop{Name: "A", PlannedDeparture: "2026-03-28T10:00:00+01:00", DepartureDelayInMinutes: 5},
					To:   mvg.RouteStop{Name: "B", PlannedDeparture: "2026-03-28T10:20:00+01:00"},
					Line: mvg.RouteLine{Label: "U3", TransportType: mvg.TransportUBahn},
				},
			},
		},
	}

	view := m.View()
	if !strings.Contains(view, "+5") {
		t.Fatalf("expected delay +5 in view: %s", view)
	}
}

func TestConnectionModel_DirectShowsNoBadgeSeparator(t *testing.T) {
	m := NewConnectionModel("A", "B", 80)
	m.Routes = []mvg.Route{
		{
			Parts: []mvg.RoutePart{
				{
					From: mvg.RouteStop{Name: "A", PlannedDeparture: "2026-03-28T10:00:00+01:00"},
					To:   mvg.RouteStop{Name: "B", PlannedDeparture: "2026-03-28T10:20:00+01:00"},
					Line: mvg.RouteLine{Label: "U3", TransportType: mvg.TransportUBahn},
				},
			},
		},
	}

	view := m.View()
	if !strings.Contains(view, "direct") {
		t.Fatalf("expected 'direct' for single-leg route: %s", view)
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		minutes int
		want    string
	}{
		{15, "15 min"},
		{40, "40 min"},
		{60, "1h00"},
		{90, "1h30"},
		{125, "2h05"},
	}
	for _, tt := range tests {
		got := formatDuration(time.Duration(tt.minutes) * time.Minute)
		if got != tt.want {
			t.Errorf("formatDuration(%d min) = %q, want %q", tt.minutes, got, tt.want)
		}
	}
}
