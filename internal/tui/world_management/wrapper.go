package world_management

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	sidebar       SidebarModel
	dashboard     DashboardModel
	players       PlayersModel
	// Future screens:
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
		sidebar:       NewSidebarModel(),
		dashboard:     NewDashboardModel(w, cfg),
		players:       NewPlayersModel(w, cfg),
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
		m.sidebar.SetSize(sidebarWidth, msg.Height-2)
		m.dashboard.SetSize(msg.Width, msg.Height)
		m.players.SetSize(msg.Width, msg.Height)

	case tea.MouseMsg:
		sidebarX := sidebarWidth + 1

		switch msg.Action {
		case tea.MouseActionMotion:
			if msg.X <= sidebarX {
				var cmd tea.Cmd
				m.sidebar, cmd = m.sidebar.Update(msg)
				cmds = append(cmds, cmd)
			}

		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonLeft:
				if msg.X <= sidebarX {
					var cmd tea.Cmd
					m.sidebar, cmd = m.sidebar.Update(msg)
					cmds = append(cmds, cmd)
				}

			case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
				if msg.X <= sidebarX {
					var cmd tea.Cmd
					m.sidebar, cmd = m.sidebar.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}

	case tea.KeyMsg:
		// Handle sidebar keyboard input (F1-F6, up/down when sidebar focused)
		switch msg.String() {
		case "f1":
			m.sidebar.SetSelected(0)
		case "f2":
			m.sidebar.SetSelected(1)
		case "f3":
			m.sidebar.SetSelected(2)
		case "f4":
			m.sidebar.SetSelected(3)
		case "f5":
			m.sidebar.SetSelected(4)
		case "f6":
			m.sidebar.SetSelected(5)
		}
	}

	// Check for screen switch from sidebar
	oldScreen := m.currentScreen
	newScreen := Screen(m.sidebar.GetSelected())
	if newScreen != oldScreen {
		m.currentScreen = newScreen
	}

	// Route to current screen (excluding sidebar events already handled)
	switch m.currentScreen {
	case ScreenConsole:
		var cmd tea.Cmd
		m.dashboard, cmd = m.dashboard.Update(msg)
		cmds = append(cmds, cmd)
	case ScreenPlayers:
		var cmd tea.Cmd
		m.players, cmd = m.players.Update(msg)
		cmds = append(cmds, cmd)
	// Future: other screens
	default:
		var cmd tea.Cmd
		m.dashboard, cmd = m.dashboard.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// SetSize sets the wrapper dimensions
func (m *WrapperModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.sidebar.SetSize(sidebarWidth, height-3)
	m.dashboard.SetSize(width, height)
	m.players.SetSize(width, height)
}

// View renders the current screen
func (m WrapperModel) View() string {
	return m.ViewContent()
}

// ViewContent renders the current screen content
func (m WrapperModel) ViewContent() string {
	// Render sidebar
	sidebar := m.sidebar.View()

	// Get main content from current screen
	var mainContent string
	switch m.currentScreen {
	case ScreenConsole:
		mainContent = m.dashboard.ViewMainContent()
	case ScreenPlayers:
		mainContent = m.players.ViewMainContent()
	// Future: other screens
	default:
		mainContent = m.dashboard.ViewMainContent()
	}

	// Join sidebar and main content horizontally
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainContent)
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
