package tui

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
)

const refreshInterval = 30 * time.Second

type viewState int

const (
	viewDepartures viewState = iota
	viewConnections
	viewSearch
)

type departuresMsg struct {
	departures []mvg.Departure
	stationID  string
	err        error
}

type routesMsg struct {
	routes []mvg.Route
	err    error
}

type stationResolvedMsg struct {
	station mvg.Station
	target  string // "from" or "to"
	err     error
}

type tickMsg time.Time

// AppModel is the root Bubble Tea model for the application.
type AppModel struct {
	cfg           config.Config
	client        mvg.API
	keys          KeyMap
	departure     DepartureModel
	connection    ConnectionModel
	search        SearchModel
	activeStation string
	stationID     string
	toStation     string
	toStationID   string
	view          viewState
	width         int
	height        int
	quitting      bool
}

// NewAppModel creates the root application model.
func NewAppModel(cfg config.Config, client mvg.API, fromFlag string, toFlag string) AppModel {
	station := cfg.Stations.Home
	if fromFlag != "" {
		station = fromFlag
	}

	toStation := ""
	if toFlag != "" {
		toStation = toFlag
	} else if cfg.Stations.Office != "" && station == cfg.Stations.Home {
		toStation = cfg.Stations.Office
	}

	width := 80
	search := NewSearchModel(width)
	search.SetClient(client)

	defaultView := viewDepartures
	if toStation != "" {
		defaultView = viewConnections
	}

	return AppModel{
		cfg:           cfg,
		client:        client,
		keys:          DefaultKeyMap(),
		departure:     NewDepartureModel(station, width),
		connection:    NewConnectionModel(station, toStation, width),
		search:        search,
		activeStation: station,
		toStation:     toStation,
		view:          defaultView,
		width:         width,
	}
}

// Init resolves the initial station(s) and starts the refresh ticker.
func (m AppModel) Init() tea.Cmd {
	if m.activeStation == "" {
		return nil
	}

	cmds := []tea.Cmd{
		m.resolveStation(m.activeStation, "from"),
		tickCmd(),
	}

	if m.toStation != "" {
		cmds = append(cmds, m.resolveStation(m.toStation, "to"))
	}

	return tea.Batch(cmds...)
}

// Update routes messages between global handlers and the active view.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.departure.Width = msg.Width
		m.connection.Width = msg.Width
		m.search.Width = msg.Width
		m.search.Input.Width = max(msg.Width-4, 10)
		return m, nil

	case stationResolvedMsg:
		if msg.err != nil {
			slog.Error("station resolve failed", "target", msg.target, "error", msg.err)
			if msg.target == "to" {
				m.connection.Err = msg.err
				m.connection.Loading = false
			} else {
				m.departure.Err = msg.err
				m.departure.Loading = false
				m.connection.Err = msg.err
				m.connection.Loading = false
			}
			return m, nil
		}

		if msg.target == "to" {
			m.toStationID = msg.station.GlobalID
			m.connection.ToName = msg.station.Name
			slog.Debug("to-station resolved", "name", msg.station.Name, "id", msg.station.GlobalID)
			if m.stationID != "" && m.view == viewConnections {
				m.connection.Loading = true
				return m, m.fetchRoutes(m.stationID, m.toStationID)
			}
			return m, nil
		}

		m.stationID = msg.station.GlobalID
		m.departure.StationName = msg.station.Name
		m.connection.FromName = msg.station.Name
		slog.Debug("from-station resolved", "name", msg.station.Name, "id", msg.station.GlobalID)

		if m.view == viewConnections {
			if m.toStationID != "" {
				m.connection.Loading = true
				return m, m.fetchRoutes(m.stationID, m.toStationID)
			}
			return m, nil
		}

		m.departure.Loading = true
		return m, m.fetchDepartures(m.stationID)

	case departuresMsg:
		m.departure.Loading = false
		if msg.err != nil {
			slog.Error("departures fetch failed", "station_id", msg.stationID, "error", msg.err)
			m.departure.Err = msg.err
			return m, nil
		}

		m.departure.Departures = msg.departures
		m.departure.Err = nil
		m.departure.LastUpdated = time.Now()
		slog.Debug("departures loaded", "count", len(msg.departures), "station_id", msg.stationID)
		return m, nil

	case routesMsg:
		m.connection.Loading = false
		if msg.err != nil {
			slog.Error("routes fetch failed", "error", msg.err)
			m.connection.Err = msg.err
			return m, nil
		}

		m.connection.Routes = msg.routes
		m.connection.Err = nil
		m.connection.LastUpdated = time.Now()
		slog.Debug("routes loaded", "count", len(msg.routes))
		return m, nil

	case tickMsg:
		if m.view == viewConnections && m.stationID != "" && m.toStationID != "" {
			m.connection.Loading = true
			return m, tea.Batch(
				m.fetchRoutes(m.stationID, m.toStationID),
				tickCmd(),
			)
		}
		if m.stationID != "" && m.view == viewDepartures {
			m.departure.Loading = true
			return m, tea.Batch(
				m.fetchDepartures(m.stationID),
				tickCmd(),
			)
		}
		return m, tickCmd()
	}

	if m.view == viewSearch {
		return m.updateSearch(msg)
	}

	return m.updateMainView(msg)
}

func (m AppModel) updateMainView(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch {
	case key.Matches(keyMsg, m.keys.Quit):
		m.quitting = true
		return m, tea.Quit

	case key.Matches(keyMsg, m.keys.Home):
		if m.cfg.Stations.Home != "" && m.cfg.Stations.Office != "" {
			m.activeStation = m.cfg.Stations.Home
			m.toStation = m.cfg.Stations.Office
			m.stationID = ""
			m.toStationID = ""
			m.view = viewConnections
			m.connection = NewConnectionModel(m.activeStation, m.toStation, m.currentWidth())
			m.connection.Loading = true
			return m, tea.Batch(
				m.resolveStation(m.activeStation, "from"),
				m.resolveStation(m.toStation, "to"),
			)
		}
		if m.cfg.Stations.Home != "" {
			m.activeStation = m.cfg.Stations.Home
			m.stationID = ""
			m.toStation = ""
			m.toStationID = ""
			m.view = viewDepartures
			m.departure = NewDepartureModel(m.activeStation, m.currentWidth())
			m.departure.Loading = true
			return m, m.resolveStation(m.activeStation, "from")
		}

	case key.Matches(keyMsg, m.keys.Office):
		if m.cfg.Stations.Office != "" && m.cfg.Stations.Home != "" {
			m.activeStation = m.cfg.Stations.Office
			m.toStation = m.cfg.Stations.Home
			m.stationID = ""
			m.toStationID = ""
			m.view = viewConnections
			m.connection = NewConnectionModel(m.activeStation, m.toStation, m.currentWidth())
			m.connection.Loading = true
			return m, tea.Batch(
				m.resolveStation(m.activeStation, "from"),
				m.resolveStation(m.toStation, "to"),
			)
		}
		if m.cfg.Stations.Office != "" {
			m.activeStation = m.cfg.Stations.Office
			m.stationID = ""
			m.toStation = ""
			m.toStationID = ""
			m.view = viewDepartures
			m.departure = NewDepartureModel(m.activeStation, m.currentWidth())
			m.departure.Loading = true
			return m, m.resolveStation(m.activeStation, "from")
		}

	case key.Matches(keyMsg, m.keys.Refresh):
		if m.view == viewConnections && m.stationID != "" && m.toStationID != "" {
			m.connection.Loading = true
			return m, m.fetchRoutes(m.stationID, m.toStationID)
		}
		if m.stationID != "" {
			m.departure.Loading = true
			return m, m.fetchDepartures(m.stationID)
		}

	case key.Matches(keyMsg, m.keys.Search):
		m.view = viewSearch
		m.search = NewSearchModel(m.currentWidth())
		m.search.SetClient(m.client)
		return m, m.search.Init()

	case key.Matches(keyMsg, m.keys.Down):
		if m.view == viewConnections && len(m.connection.Routes) > 0 {
			m.connection.Expanded = false
			if m.connection.Cursor < len(m.connection.Routes)-1 {
				m.connection.Cursor++
			}
		}
		return m, nil

	case key.Matches(keyMsg, m.keys.Up):
		if m.view == viewConnections && len(m.connection.Routes) > 0 {
			m.connection.Expanded = false
			if m.connection.Cursor > 0 {
				m.connection.Cursor--
			}
		}
		return m, nil

	case key.Matches(keyMsg, m.keys.Enter):
		if m.view == viewConnections && len(m.connection.Routes) > 0 {
			m.connection.Expanded = !m.connection.Expanded
		}
		return m, nil
	}

	return m, nil
}

func (m AppModel) updateSearch(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.Escape) {
			m.view = viewDepartures
			return m, nil
		}
		if key.Matches(msg, m.keys.Quit) {
			m.quitting = true
			return m, tea.Quit
		}

	case stationSelectedMsg:
		m.activeStation = msg.station.Name
		m.stationID = msg.station.GlobalID
		m.departure = NewDepartureModel(msg.station.Name, m.currentWidth())
		m.departure.Loading = true
		m.view = viewDepartures
		return m, m.fetchDepartures(msg.station.GlobalID)
	}

	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	return m, cmd
}

// View renders the currently active root view.
func (m AppModel) View() string {
	if m.quitting {
		return ""
	}

	switch m.view {
	case viewSearch:
		return m.search.View()
	case viewConnections:
		return m.connection.View()
	default:
		return m.departure.View()
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m AppModel) resolveStation(name string, target string) tea.Cmd {
	return func() tea.Msg {
		if m.client == nil {
			return stationResolvedMsg{target: target, err: fmt.Errorf("mvg client is not configured")}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		stations, err := m.client.SearchStations(ctx, name)
		if err != nil {
			return stationResolvedMsg{target: target, err: err}
		}
		if len(stations) == 0 {
			return stationResolvedMsg{target: target, err: fmt.Errorf("no station found for %q", name)}
		}

		return stationResolvedMsg{station: stations[0], target: target}
	}
}

func (m AppModel) fetchDepartures(stationID string) tea.Cmd {
	return func() tea.Msg {
		if m.client == nil {
			return departuresMsg{stationID: stationID, err: fmt.Errorf("mvg client is not configured")}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		departures, err := m.client.Departures(ctx, stationID, nil)
		return departuresMsg{
			departures: departures,
			stationID:  stationID,
			err:        err,
		}
	}
}

func (m AppModel) fetchRoutes(originID, destinationID string) tea.Cmd {
	return func() tea.Msg {
		if m.client == nil {
			return routesMsg{err: fmt.Errorf("mvg client is not configured")}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		routes, err := m.client.Routes(ctx, originID, destinationID, nil)
		return routesMsg{
			routes: routes,
			err:    err,
		}
	}
}

func (m AppModel) currentWidth() int {
	if m.width > 0 {
		return m.width
	}

	if m.departure.Width > 0 {
		return m.departure.Width
	}

	return 80
}
