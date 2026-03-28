package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	mvg "github.com/nikhileshva/go-mvg"
	"github.com/nikhileshva/mvg-tui/config"
	"github.com/nikhileshva/mvg-tui/tui"
	"github.com/spf13/cobra"
)

var (
	fromFlag  string
	toFlag    string
	debugFlag bool
)

var programLevel = new(slog.LevelVar)

type teaProgram interface {
	Run() (tea.Model, error)
}

var loadConfig = config.Load

var newClient = func() mvg.API {
	return mvg.New()
}

var newProgram = func(model tea.Model, opts ...tea.ProgramOption) teaProgram {
	return tea.NewProgram(model, opts...)
}

var rootCmd = &cobra.Command{
	Use:     "mvg-tui",
	Short:   "Munich public transit departure board",
	Long:    "A terminal UI for real-time Munich (MVG) public transit departures.",
	Version: "0.1.0",
	RunE:    runApp,
}

var configShowCmd = &cobra.Command{
	Use:   "config",
	Short: "Show resolved configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		_, _ = fmt.Fprintf(out, "Config file: %s\n", config.ConfigPath())
		_, _ = fmt.Fprintf(out, "Home station: %s\n", cfg.Stations.Home)
		_, _ = fmt.Fprintf(out, "Office station: %s\n", cfg.Stations.Office)
		_, _ = fmt.Fprintf(out, "Refresh interval: %s\n", cfg.Settings.RefreshInterval)
		_, _ = fmt.Fprintf(out, "Show platform: %v\n", cfg.Settings.ShowPlatformOrDefault())
		return nil
	},
}

func init() {
	rootCmd.Flags().StringVar(&fromFlag, "from", "", "departure station name")
	rootCmd.Flags().StringVar(&toFlag, "to", "", "destination station name")
	rootCmd.PersistentFlags().BoolVar(&debugFlag, "debug", false, "enable debug logging")
	rootCmd.AddCommand(configShowCmd)
}

func Execute() error {
	return rootCmd.Execute()
}

func runApp(cmd *cobra.Command, args []string) error {
	programLevel.Set(slog.LevelWarn)
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: programLevel,
	})
	slog.SetDefault(slog.New(handler))

	if debugFlag {
		programLevel.Set(slog.LevelDebug)
		slog.Debug("debug logging enabled")
	}

	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}
	slog.Debug("config loaded", "home", cfg.Stations.Home, "office", cfg.Stations.Office)

	client := newClient()

	if shouldRunWizard(cfg, fromFlag) {
		return runWizard(cmd, client)
	}

	station := resolveStation(cfg, fromFlag)
	slog.Debug("mvg-tui starting", "station", station, "to", toFlag)
	model := tui.NewAppModel(cfg, client, fromFlag, toFlag)

	_, err = newProgram(model, tea.WithAltScreen()).Run()
	return err
}

func runWizard(cmd *cobra.Command, client mvg.API) error {
	wizard := tui.NewWizardModel(client, 80)
	finalModel, err := newProgram(wizard).Run()
	if err != nil {
		return err
	}

	w, ok := finalModel.(tui.WizardModel)
	if !ok || !w.Done {
		return nil
	}

	_, _ = fmt.Fprintln(commandOutput(cmd), "Config saved! Launching mvg-tui...")

	model := tui.NewAppModel(w.SavedCfg, client, "", "")
	_, err = newProgram(model, tea.WithAltScreen()).Run()
	return err
}

func shouldRunWizard(cfg config.Config, from string) bool {
	return cfg.Stations.Home == "" && cfg.Stations.Office == "" && from == ""
}

func resolveStation(cfg config.Config, from string) string {
	if from != "" {
		return from
	}

	return cfg.Stations.Home
}

func commandOutput(cmd *cobra.Command) io.Writer {
	if cmd == nil {
		return os.Stdout
	}

	return cmd.OutOrStdout()
}
