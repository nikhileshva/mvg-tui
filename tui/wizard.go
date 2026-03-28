package tui

import (
	"fmt"
	"log/slog"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
)

type wizardStep int

const (
	wizardHome wizardStep = iota
	wizardOffice
	wizardConfirm
)

type wizardDoneMsg struct {
	cfg config.Config
}

// WizardModel guides first-run setup.
type WizardModel struct {
	step          wizardStep
	search        SearchModel
	homeStation   mvg.Station
	officeStation mvg.Station
	client        mvg.API
	width         int
	Done          bool
	SavedCfg      config.Config
	Err           error
}

// NewWizardModel creates the first-run wizard.
func NewWizardModel(client mvg.API, width int) WizardModel {
	search := NewSearchModel(width)
	search.SetClient(client)

	return WizardModel{
		step:   wizardHome,
		search: search,
		client: client,
		width:  width,
	}
}

func (m WizardModel) Init() tea.Cmd {
	return m.search.Init()
}

func (m WizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.search.Width = msg.Width
		m.search.Input.Width = max(msg.Width-4, 10)
		return m, nil

	case wizardDoneMsg:
		if err := msg.cfg.SaveTo(config.ConfigPath()); err != nil {
			m.Err = err
			slog.Error("failed to save config", "error", err)
			return m, nil
		}

		m.Done = true
		m.SavedCfg = msg.cfg
		slog.Info("config saved", "path", config.ConfigPath())
		return m, tea.Quit

	case stationSelectedMsg:
		switch m.step {
		case wizardHome:
			m.homeStation = msg.station
			m.step = wizardOffice
			m.search = NewSearchModel(m.width)
			m.search.SetClient(m.client)
			return m, m.search.Init()
		case wizardOffice:
			m.officeStation = msg.station
			m.step = wizardConfirm
			return m, nil
		}
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.step == wizardConfirm {
			switch keyMsg.String() {
			case "y", "Y", "enter":
				cfg := config.Default()
				cfg.Stations.Home = m.homeStation.Name
				cfg.Stations.Office = m.officeStation.Name
				return m, func() tea.Msg { return wizardDoneMsg{cfg: cfg} }
			case "n", "N", "esc":
				m.step = wizardHome
				m.homeStation = mvg.Station{}
				m.officeStation = mvg.Station{}
				m.search = NewSearchModel(m.width)
				m.search.SetClient(m.client)
				return m, m.search.Init()
			}
			return m, nil
		}
	}

	if m.step != wizardConfirm {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m WizardModel) View() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00649a")).Padding(1, 0)
	b.WriteString(titleStyle.Render("Welcome to mvg-tui!"))
	b.WriteString("\n")
	b.WriteString("Let's set up your commute stations.\n\n")

	steps := []string{"Home Station", "Office Station", "Confirm"}
	for i, s := range steps {
		switch {
		case wizardStep(i) == m.step:
			b.WriteString(fmt.Sprintf("  [%d] %s  <-\n", i+1, s))
		case wizardStep(i) < m.step:
			b.WriteString(fmt.Sprintf("  [x] %s\n", s))
		default:
			b.WriteString(fmt.Sprintf("  [%d] %s\n", i+1, s))
		}
	}
	b.WriteString("\n")

	switch m.step {
	case wizardHome:
		b.WriteString("Search for your HOME station:\n\n")
		b.WriteString(m.search.View())
	case wizardOffice:
		b.WriteString(fmt.Sprintf("Home: %s\n\n", StyleStationName.Render(m.homeStation.Name)))
		b.WriteString("Search for your OFFICE station:\n\n")
		b.WriteString(m.search.View())
	case wizardConfirm:
		b.WriteString(fmt.Sprintf("Home:   %s\n", StyleStationName.Render(m.homeStation.Name)))
		b.WriteString(fmt.Sprintf("Office: %s\n\n", StyleStationName.Render(m.officeStation.Name)))
		b.WriteString("Save this configuration? [Y/n] ")
	}

	if m.Err != nil {
		b.WriteString("\n")
		b.WriteString(StyleError.Render(fmt.Sprintf("Error: %v", m.Err)))
	}

	return b.String()
}
