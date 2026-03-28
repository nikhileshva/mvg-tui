package tui

import (
	"strings"
	"testing"
	"time"

	mvg "github.com/nikhileshva/go-mvg"
)

func TestFormatDeparture_OnTime(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	d := mvg.Departure{
		Label:                 "U3",
		Destination:           "Fürstenried West",
		TransportType:         mvg.TransportUBahn,
		Platform:              1,
		DelayMinutes:          0,
		Cancelled:             false,
		Realtime:              true,
		RealtimeDepartureTime: now.Add(5 * time.Minute).UnixMilli(),
		PlannedDepartureTime:  now.Add(5 * time.Minute).UnixMilli(),
	}

	row := formatDepartureRow(d, now, 80)
	if !strings.Contains(row, "U3") {
		t.Fatalf("expected U3 in output: %s", row)
	}
	if !strings.Contains(row, "Fürstenried West") {
		t.Fatalf("expected destination in output: %s", row)
	}
	if !strings.Contains(row, "5 min") {
		t.Fatalf("expected 5 min in output: %s", row)
	}
}

func TestFormatDeparture_Delayed(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	d := mvg.Departure{
		Label:                 "S1",
		Destination:           "Freising",
		TransportType:         mvg.TransportSBahn,
		Platform:              4,
		DelayMinutes:          3,
		Cancelled:             false,
		Realtime:              true,
		RealtimeDepartureTime: now.Add(8 * time.Minute).UnixMilli(),
		PlannedDepartureTime:  now.Add(5 * time.Minute).UnixMilli(),
	}

	row := formatDepartureRow(d, now, 80)
	if !strings.Contains(row, "+3") {
		t.Fatalf("expected +3 delay in output: %s", row)
	}
}

func TestFormatDeparture_Cancelled(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	d := mvg.Departure{
		Label:                "19",
		Destination:          "Pasing",
		TransportType:        mvg.TransportTram,
		Cancelled:            true,
		PlannedDepartureTime: now.Add(10 * time.Minute).UnixMilli(),
	}

	row := formatDepartureRow(d, now, 80)
	if !strings.Contains(row, "cancelled") {
		t.Fatalf("expected cancelled in output: %s", row)
	}
}

func TestFormatDeparture_NarrowTerminal(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	d := mvg.Departure{
		Label:                 "U3",
		Destination:           "Fürstenried West",
		TransportType:         mvg.TransportUBahn,
		Platform:              1,
		Realtime:              true,
		RealtimeDepartureTime: now.Add(5 * time.Minute).UnixMilli(),
		PlannedDepartureTime:  now.Add(5 * time.Minute).UnixMilli(),
	}

	narrow := formatDepartureRow(d, now, 45)
	if strings.Contains(narrow, "Gl.") {
		t.Fatalf("narrow terminal should not show platform column: %s", narrow)
	}

	wide := formatDepartureRow(d, now, 80)
	if !strings.Contains(wide, "Gl.") {
		t.Fatalf("wide terminal should show platform column: %s", wide)
	}
}

func TestDepartureModel_Empty(t *testing.T) {
	m := NewDepartureModel("Test Station", 80)

	view := m.View()
	if !strings.Contains(view, "Test Station") {
		t.Fatalf("expected station name in view: %s", view)
	}
}
