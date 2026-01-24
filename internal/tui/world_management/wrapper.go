package world_management

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
)

// Screen represents the current screen/view in world management
type Screen int

const (
	ScreenConsole Screen = iota
	ScreenPlayers
	ScreenMods
	ScreenFiles
	ScreenBackup
	ScreenSettings
)

// WrapperModel wraps all world management sub-screens
type WrapperModel struct {
	world         *world.World
	cfg           *config.Config
	currentScreen Screen
	dashboard     DashboardModel
	// Future screens:
	// players   PlayersModel
	// mods      ModsModel
	// files     FilesModel
	// backup    BackupModel
	// settings  SettingsModel
	width  int
	height int
	goBack bool
}

// NewWrapperModel creates a new wrapper model for a world
func NewWrapperModel(w *world.World, cfg *config.Config) WrapperModel {
	return WrapperModel{
		world:         w,
		cfg:           cfg,
		currentScreen: ScreenConsole,
		dashboard:     NewDashboardModel(w, cfg),
	}
}

// Init initializes the wrapper
func (m WrapperModel) Init() tea.Cmd {
	return m.dashboard.Init()
}

// Update handles wrapper input and routes to sub-screens
func (m WrapperModel) Update(msg tea.Msg) (WrapperModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.dashboard.SetSize(msg.Width, msg.Height)
	}

	// Check for screen switch from sidebar
	oldCursor := m.dashboard.sidebar.GetCursor()

	// Route to current screen
	switch m.currentScreen {
	case ScreenConsole:
		var cmd tea.Cmd
		m.dashboard, cmd = m.dashboard.Update(msg)
		cmds = append(cmds, cmd)
	// Future: other screens
	default:
		var cmd tea.Cmd
		m.dashboard, cmd = m.dashboard.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Check if sidebar selection changed (screen switch)
	newCursor := m.dashboard.sidebar.GetCursor()
	if newCursor != oldCursor {
		m.currentScreen = Screen(newCursor)
	}

	return m, tea.Batch(cmds...)
}

// SetSize sets the wrapper dimensions
func (m *WrapperModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.dashboard.SetSize(width, height)
}

// View renders the current screen
func (m WrapperModel) View() string {
	return m.ViewContent()
}

// ViewContent renders the current screen content
func (m WrapperModel) ViewContent() string {
	switch m.currentScreen {
	case ScreenConsole:
		return m.dashboard.ViewContent()
	// Future: other screens
	// case ScreenPlayers:
	// 	return m.players.ViewContent()
	default:
		return m.dashboard.ViewContent()
	}
}

// GoBack returns true if user requested to go back
func (m WrapperModel) GoBack() bool {
	return m.goBack
}

// SetGoBack sets the go back flag
func (m *WrapperModel) SetGoBack(goBack bool) {
	m.goBack = goBack
}

// GetWorld returns the world being managed
func (m WrapperModel) GetWorld() *world.World {
	return m.world
}
