package tui

import (
	"slices"
	"testing"
)

func TestDefaultKeyMap_Bindings(t *testing.T) {
	keyMap := DefaultKeyMap()

	tests := []struct {
		name     string
		keys     []string
		binding  []string
		helpKey  string
		helpDesc string
	}{
		{name: "home", binding: keyMap.Home.Keys(), keys: []string{"h"}, helpKey: "h", helpDesc: "home station"},
		{name: "office", binding: keyMap.Office.Keys(), keys: []string{"o"}, helpKey: "o", helpDesc: "office station"},
		{name: "search", binding: keyMap.Search.Keys(), keys: []string{"s", "/"}, helpKey: "s", helpDesc: "search station"},
		{name: "refresh", binding: keyMap.Refresh.Keys(), keys: []string{"r"}, helpKey: "r", helpDesc: "refresh"},
		{name: "quit", binding: keyMap.Quit.Keys(), keys: []string{"q", "ctrl+c"}, helpKey: "q", helpDesc: "quit"},
		{name: "escape", binding: keyMap.Escape.Keys(), keys: []string{"esc"}, helpKey: "esc", helpDesc: "back"},
		{name: "up", binding: keyMap.Up.Keys(), keys: []string{"up", "k"}, helpKey: "↑/k", helpDesc: "up"},
		{name: "down", binding: keyMap.Down.Keys(), keys: []string{"down", "j"}, helpKey: "↓/j", helpDesc: "down"},
		{name: "enter", binding: keyMap.Enter.Keys(), keys: []string{"enter"}, helpKey: "enter", helpDesc: "select"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !slices.Equal(tt.binding, tt.keys) {
				t.Fatalf("expected keys %v, got %v", tt.keys, tt.binding)
			}
		})
	}

	if help := keyMap.Home.Help(); help.Key != "h" || help.Desc != "home station" {
		t.Fatalf("unexpected home help: %+v", help)
	}
	if help := keyMap.Search.Help(); help.Key != "s" || help.Desc != "search station" {
		t.Fatalf("unexpected search help: %+v", help)
	}
	if help := keyMap.Enter.Help(); help.Key != "enter" || help.Desc != "select" {
		t.Fatalf("unexpected enter help: %+v", help)
	}
}
