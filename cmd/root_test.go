package cmd

import (
	"bytes"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
	"github.com/nikhileshva/mvg-tui/tui"
	"github.com/spf13/cobra"
)

func TestResolveStation_UsesConfigWhenFlagEmpty(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	if got := resolveStation(cfg, ""); got != "Marienplatz" {
		t.Fatalf("expected Marienplatz, got %q", got)
	}
}

func TestResolveStation_FlagOverridesConfig(t *testing.T) {
	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"

	if got := resolveStation(cfg, "Hauptbahnhof"); got != "Hauptbahnhof" {
		t.Fatalf("expected Hauptbahnhof, got %q", got)
	}
}

type fakeProgram struct {
	ran   bool
	model tea.Model
}

func (p *fakeProgram) Run() (tea.Model, error) {
	p.ran = true
	return p.model, nil
}

func TestRunApp_StartsBubbleTeaProgram(t *testing.T) {
	oldLoadConfig := loadConfig
	oldNewClient := newClient
	oldNewProgram := newProgram
	oldFromFlag := fromFlag
	oldToFlag := toFlag
	oldDebugFlag := debugFlag
	t.Cleanup(func() {
		loadConfig = oldLoadConfig
		newClient = oldNewClient
		newProgram = oldNewProgram
		fromFlag = oldFromFlag
		toFlag = oldToFlag
		debugFlag = oldDebugFlag
	})

	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	loadConfig = func() (config.Config, error) {
		return cfg, nil
	}
	newClient = func() mvg.API {
		return mvg.New()
	}

	program := &fakeProgram{}
	var capturedModel tea.Model
	newProgram = func(model tea.Model, _ ...tea.ProgramOption) teaProgram {
		capturedModel = model
		return program
	}

	fromFlag = "Hauptbahnhof"
	toFlag = ""
	debugFlag = false

	if err := runApp(nil, nil); err != nil {
		t.Fatalf("runApp returned error: %v", err)
	}
	if !program.ran {
		t.Fatal("expected Bubble Tea program to run")
	}

	appModel, ok := capturedModel.(tui.AppModel)
	if !ok {
		t.Fatalf("expected captured model to be tui.AppModel, got %T", capturedModel)
	}
	if appModel.View() == "" {
		t.Fatal("expected app model to render a non-empty view")
	}
}

func TestRunApp_UsesWizardOnFirstRun(t *testing.T) {
	oldLoadConfig := loadConfig
	oldNewClient := newClient
	oldNewProgram := newProgram
	oldFromFlag := fromFlag
	oldToFlag := toFlag
	oldDebugFlag := debugFlag
	t.Cleanup(func() {
		loadConfig = oldLoadConfig
		newClient = oldNewClient
		newProgram = oldNewProgram
		fromFlag = oldFromFlag
		toFlag = oldToFlag
		debugFlag = oldDebugFlag
	})

	loadConfig = func() (config.Config, error) {
		return config.Default(), nil
	}
	newClient = func() mvg.API {
		return mvg.New()
	}

	savedCfg := config.Default()
	savedCfg.Stations.Home = "Marienplatz"
	savedCfg.Stations.Office = "Hauptbahnhof"

	var models []tea.Model
	callCount := 0
	newProgram = func(model tea.Model, _ ...tea.ProgramOption) teaProgram {
		models = append(models, model)
		callCount++
		if callCount == 1 {
			return &fakeProgram{model: tui.WizardModel{Done: true, SavedCfg: savedCfg}}
		}
		return &fakeProgram{model: model}
	}

	fromFlag = ""
	toFlag = ""
	debugFlag = false

	cmd := &cobra.Command{}
	var out bytes.Buffer
	cmd.SetOut(&out)

	if err := runApp(cmd, nil); err != nil {
		t.Fatalf("runApp returned error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 Bubble Tea programs, got %d", len(models))
	}
	if _, ok := models[0].(tui.WizardModel); !ok {
		t.Fatalf("expected first model to be tui.WizardModel, got %T", models[0])
	}
	appModel, ok := models[1].(tui.AppModel)
	if !ok {
		t.Fatalf("expected second model to be tui.AppModel, got %T", models[1])
	}
	if appModel.View() == "" {
		t.Fatal("expected launched app model to render a non-empty view")
	}
	if !bytes.Contains(out.Bytes(), []byte("Config saved! Launching mvg-tui...")) {
		t.Fatalf("expected launch message in output, got %q", out.String())
	}
}

func TestConfigShowCmd_PrintsResolvedConfiguration(t *testing.T) {
	oldLoadConfig := loadConfig
	t.Cleanup(func() {
		loadConfig = oldLoadConfig
	})

	cfg := config.Default()
	cfg.Stations.Home = "Marienplatz"
	cfg.Stations.Office = "Hauptbahnhof"

	loadConfig = func() (config.Config, error) {
		return cfg, nil
	}

	cmd := &cobra.Command{}
	var out bytes.Buffer
	cmd.SetOut(&out)

	if err := configShowCmd.RunE(cmd, nil); err != nil {
		t.Fatalf("configShowCmd returned error: %v", err)
	}

	output := out.String()
	for _, fragment := range []string{
		"Config file:",
		"Home station: Marienplatz",
		"Office station: Hauptbahnhof",
		"Refresh interval: 30s",
		"Show platform: true",
	} {
		if !bytes.Contains(out.Bytes(), []byte(fragment)) {
			t.Fatalf("expected %q in output, got %q", fragment, output)
		}
	}
}

func TestShouldRunWizard(t *testing.T) {
	cfg := config.Default()

	if !shouldRunWizard(cfg, "") {
		t.Fatal("expected wizard for empty config without flag override")
	}

	cfg.Stations.Home = "Marienplatz"
	if shouldRunWizard(cfg, "") {
		t.Fatal("did not expect wizard when home station is configured")
	}
	if shouldRunWizard(config.Default(), "Hauptbahnhof") {
		t.Fatal("did not expect wizard when --from override is provided")
	}
}
