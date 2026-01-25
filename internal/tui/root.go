package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
	"github.com/neuronexul/mcworker/internal/runtime/monitor"
	"github.com/neuronexul/mcworker/internal/tui/world_management"
	utils "github.com/neuronexul/mcworker/internal/utils"
)

const logo = `
 ███╗   ███╗██╗███╗   ██╗███████╗██╗    ██╗ ██████╗ ██████╗ ██╗  ██╗███████╗██████╗ 
 ████╗ ████║██║████╗  ██║██╔════╝██║    ██║██╔═══██╗██╔══██╗██║ ██╔╝██╔════╝██╔══██╗
 ██╔████╔██║██║██╔██╗ ██║█████╗  ██║ █╗ ██║██║   ██║██████╔╝█████╔╝ █████╗  ██████╔╝
 ██║╚██╔╝██║██║██║╚██╗██║██╔══╝  ██║███╗██║██║   ██║██╔══██╗██╔═██╗ ██╔══╝  ██╔══██╗
 ██║ ╚═╝ ██║██║██║ ╚████║███████╗╚███╔███╔╝╚██████╔╝██║  ██║██║  ██╗███████╗██║  ██║
 ╚═╝     ╚═╝╚═╝╚═╝  ╚═══╝╚══════╝ ╚══╝╚══╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝`

type MenuItem struct {
	title       string
	description string
	icon        string
}

type sessionState int

const (
	stateMainMenu sessionState = iota
	stateCreateWorld
	stateCreatingWorld // New state for creation progress
	stateManageWorld
	stateWorldDashboard // World dashboard screen
	stateSystemSetup
)

type tickMsg time.Time
type metricsMsg monitor.Metrics

// Message to trigger server creation
type startCreationMsg struct {
	world *world.World
}

type Model struct {
	state                 sessionState
	choices               []MenuItem
	cursor                int
	width                 int
	height                int
	quitting              bool
	currentTime           time.Time
	monitor               *monitor.Monitor
	metrics               monitor.Metrics
	createWorldModel      CreateWorldModel
	creationProgressModel CreationProgressModel
	systemSetupModel      SystemSetupModel
	manageWorldsModel     ManageWorldsModel
	worldDashboardModel   world_management.WrapperModel
	configValid           bool
	configErrors          []string
}

func NewModel() Model {
	mon := monitor.NewMonitor(2 * time.Second)
	mon.Start()

	// Load and validate config
	paths, _ := utils.GetPaths()
	configPath := paths.ConfigFile

	var configValid bool
	var configErrors []string

	// Check if config file exists first
	if !config.Exists(configPath) {
		configValid = false
		configErrors = []string{"Config file not found. Please complete System Setup."}
	} else {
		cfg, _ := config.Load(configPath)
		configErrors = cfg.Validate()
		configValid = len(configErrors) == 0
	}

	cursor := 0
	if !configValid {
		cursor = 2
	}

	return Model{
		state: stateMainMenu,
		choices: []MenuItem{
			{title: "Create World", description: "Set up a new Minecraft server world", icon: "🌍"},
			{title: "Manage Worlds", description: "Start, stop, and configure existing worlds", icon: "⚙️"},
			{title: "System Setup", description: "Configure Paths, networking, and cloud storage", icon: "🔧"},
			{title: "Exit", description: "Close MineWorker and return to terminal", icon: "👋"},
		},
		cursor:       cursor,
		width:        80,
		height:       24,
		currentTime:  time.Now(),
		monitor:      mon,
		metrics:      mon.Get(),
		configValid:  configValid,
		configErrors: configErrors,
	}
}

func tickEvery() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) pollMetrics() tea.Cmd {
	return tea.Every(2*time.Second, func(t time.Time) tea.Msg {
		return metricsMsg(m.monitor.Get())
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		tea.SetWindowTitle("MineWorker"),
		tickEvery(),
		m.pollMetrics(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle window size globally
	if wsm, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = wsm.Width
		m.height = wsm.Height
	}

	switch msg := msg.(type) {
	case tickMsg:
		location, err := time.LoadLocation("Asia/Kolkata")
		if err == nil {
			m.currentTime = time.Now().Local().In(location)
		} else {
			m.currentTime = time.Time(msg)
		}
		return m, tickEvery()

	case metricsMsg:
		m.metrics = monitor.Metrics(msg)
		return m, m.pollMetrics()

	case startCreationMsg:
		// Transition to creation progress state
		m.state = stateCreatingWorld
		// Load config for session management
		paths, _ := utils.GetPaths()
		cfg, _ := config.Load(paths.ConfigFile)
		m.creationProgressModel = NewCreationProgressModel(msg.world, cfg)
		m.creationProgressModel.width = m.width
		m.creationProgressModel.height = m.height
		return m, m.creationProgressModel.Init()
	}

	// Route based on current state
	switch m.state {
	case stateCreateWorld:
		return m.updateCreateWorld(msg)
	case stateCreatingWorld:
		return m.updateCreatingWorld(msg)
	case stateManageWorld:
		return m.updateManageWorlds(msg)
	case stateWorldDashboard:
		return m.updateWorldDashboard(msg)
	case stateSystemSetup:
		return m.updateSystemSetup(msg)
	default:
		return m.updateMainMenu(msg)
	}
}

func (m Model) updateCreateWorld(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.createWorldModel.GoBack() {
				// Go back to main menu
				m.state = stateMainMenu
				return m, nil
			}
		case "enter":
			// Check if we're on review step and should start creation
			if m.createWorldModel.currentStep == stepReview {
				return m.startWorldCreation()
			}
		}
	}

	var cmd tea.Cmd
	m.createWorldModel, cmd = m.createWorldModel.Update(msg)
	return m, cmd
}

func (m Model) updateCreatingWorld(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			// Only allow escape if creation is complete
			if m.creationProgressModel.IsComplete() {
				m.state = stateMainMenu
				return m, nil
			}
		case "enter":
			// Return to menu if complete
			if m.creationProgressModel.IsComplete() {
				m.state = stateMainMenu
				return m, nil
			}
		case "o":
			// Open directory if successful
			if m.creationProgressModel.IsSuccess() {
				// Try to open the directory in file explorer
				openDirectory(m.creationProgressModel.GetWorldPath())
			}
		}
	}

	var cmd tea.Cmd
	m.creationProgressModel, cmd = m.creationProgressModel.Update(msg)
	return m, cmd
}

func (m Model) updateManageWorlds(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.manageWorldsModel.GoBack() {
				m.state = stateMainMenu
				return m, nil
			}
		case "enter":
			// Open world dashboard for selected world
			if selectedWorld := m.manageWorldsModel.GetSelectedWorld(); selectedWorld != nil {
				m.state = stateWorldDashboard
				// Load config for BaseDomain display
				paths, _ := utils.GetPaths()
				cfg, _ := config.Load(paths.ConfigFile)
				m.worldDashboardModel = world_management.NewWrapperModel(selectedWorld, cfg)
				m.worldDashboardModel.SetSize(m.width, m.height)
				return m, m.worldDashboardModel.Init()
			}
		}
	}

	var cmd tea.Cmd
	m.manageWorldsModel, cmd = m.manageWorldsModel.Update(msg)
	return m, cmd
}

func (m Model) updateWorldDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			// Go back to manage worlds
			m.state = stateManageWorld
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.worldDashboardModel, cmd = m.worldDashboardModel.Update(msg)
	return m, cmd
}

func (m Model) updateSystemSetup(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.systemSetupModel.GoBack() {
				// Reload config status and go back to main menu
				m.reloadConfigStatus()
				m.state = stateMainMenu
				return m, nil
			}
		case "enter":
			// If setup is complete (saved), return to menu
			if m.systemSetupModel.IsComplete() {
				m.reloadConfigStatus()
				m.state = stateMainMenu
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.systemSetupModel, cmd = m.systemSetupModel.Update(msg)
	return m, cmd
}

func (m *Model) reloadConfigStatus() {
	paths, _ := utils.GetPaths()
	configPath := paths.ConfigFile

	if !config.Exists(configPath) {
		m.configValid = false
		m.configErrors = []string{"Config file not found. Please complete System Setup."}
	} else {
		cfg, _ := config.Load(configPath)
		m.configErrors = cfg.Validate()
		m.configValid = len(m.configErrors) == 0
	}

	// Reset cursor if config is now valid
	if m.configValid && m.cursor == 2 {
		m.cursor = 0
	}
}

func (m Model) startWorldCreation() (tea.Model, tea.Cmd) {
	// Get configuration from form
	cfg := m.createWorldModel.GetWorldConfig()

	// Get base path from default paths (WorldsDir)
	paths, err := utils.GetPaths()
	if err != nil {
		m.createWorldModel.errMsg = "Failed to get paths: " + err.Error()
		return m, nil
	}
	basePath := paths.WorldsDir

	// Create world from config
	w, err := CreateWorldFromConfig(cfg, basePath)
	if err != nil {
		m.createWorldModel.errMsg = err.Error()
		return m, nil
	}

	// Start creation
	return m, func() tea.Msg {
		return startCreationMsg{world: w}
	}
}

func (m Model) updateMainMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.MouseMsg:
		switch msg.Action {
		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				return m.updateCursor(true)
			case tea.MouseButtonWheelDown:
				return m.updateCursor(false)
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			m.monitor.Stop()
			return m, tea.Quit
		case "up", "k", "w":
			return m.updateCursor(true)
		case "down", "j", "s":
			return m.updateCursor(false)
		case "enter", " ":
			return m.handleSelection()
		case "1", "2", "3", "4":
			idx := int(msg.String()[0] - '1')
			if idx >= 0 && idx < len(m.choices) {
				m.cursor = idx
				return m.handleSelection()
			}
		}
	}
	return m, nil
}

func (m Model) updateCursor(up bool) (tea.Model, tea.Cmd) {
	if up {
		if !m.configValid {
			// Skip disabled items (0 and 1), only allow 2 and 3
			if m.cursor == 3 {
				m.cursor = 2
			} else {
				m.cursor = 3
			}
		} else {
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}
		}
	} else {
		if !m.configValid {
			// Skip disabled items (0 and 1), only allow 2 and 3
			if m.cursor == 2 {
				m.cursor = 3
			} else {
				m.cursor = 2
			}
		} else {
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		}
	}

	return m, nil
}

func (m Model) handleSelection() (tea.Model, tea.Cmd) {
	switch m.cursor {
	case 0: // Create World
		// Block if config is invalid
		if !m.configValid {
			return m, nil
		}
		m.state = stateCreateWorld
		m.createWorldModel = NewCreateWorldModel()
		m.createWorldModel.width = m.width
		m.createWorldModel.height = m.height
		return m, m.createWorldModel.Init()
	case 1: // Manage Worlds
		// Block if config is invalid
		if !m.configValid {
			return m, nil
		}
		m.state = stateManageWorld
		m.manageWorldsModel = NewManageWorldsModel()
		m.manageWorldsModel.width = m.width
		m.manageWorldsModel.height = m.height
		return m, m.manageWorldsModel.Init()
	case 2: // System Setup
		m.state = stateSystemSetup
		m.systemSetupModel = NewSystemSetupModel()
		m.systemSetupModel.width = m.width
		m.systemSetupModel.height = m.height
		return m, m.systemSetupModel.Init()
	case 3: // Exit
		m.quitting = true
		return m, tea.Quit
	default:
		return m, nil
	}
}

func (m Model) View() string {
	if m.quitting {
		return "\n  👋 Thanks for using MineWorker!\n\n"
	}

	// Get the main content based on current state
	var mainContent string
	switch m.state {
	case stateCreateWorld:
		mainContent = m.createWorldModel.ViewContent()
	case stateCreatingWorld:
		mainContent = m.creationProgressModel.ViewContent()
	case stateManageWorld:
		mainContent = m.manageWorldsModel.ViewContent()
	case stateWorldDashboard:
		mainContent = m.worldDashboardModel.ViewContent()
	case stateSystemSetup:
		mainContent = m.systemSetupModel.ViewContent()
	default:
		mainContent = m.viewMainMenuContent()
	}

	// Status bar (global)
	statusBar := m.renderStatusBar(m.width)

	// Main content area height (minus status bar)
	mainAreaHeight := m.height - 1

	// Center the content in the main area
	centered := lipgloss.Place(
		m.width,
		mainAreaHeight,
		lipgloss.Center,
		lipgloss.Center,
		mainContent,
		lipgloss.WithWhitespaceBackground(bgColor),
	)

	// Combine content + status bar
	fullScreen := centered + "\n" + statusBar

	if m.width < 105 {
		style := lipgloss.NewStyle().
			Background(cardBgColor).
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center)

		return style.Render("A terminal of width at least 100 columns is required for the tui,\n\nPlease Resize or Zoom out to view the tui.")
	}

	return baseStyle.Width(m.width).Height(m.height).Render(fullScreen)
}

func (m Model) renderStatusBar(width int) string {
	// Left side items
	separator := statusItemStyle.Render("  │  ")

	// CPU with color coding
	cpuLabel := statusLabelStyle.Render("CPU: ")
	cpuValue := m.formatMetricValue(m.metrics.CPUPercent)

	// Memory with color coding
	memLabel := statusLabelStyle.Render("MEM: ")
	memValue := m.formatMetricValue(m.metrics.MemoryPercent)
	memDetail := statusLabelStyle.Render(fmt.Sprintf(" (%.1f/%.1fGB)", m.metrics.MemoryUsedGB, m.metrics.MemoryTotalGB))

	worldsStatus := statusLabelStyle.Render("Worlds: ") + statusValueStyle.Render("0 running")

	leftContent := cpuLabel + cpuValue + separator + memLabel + memValue + memDetail + separator + worldsStatus

	// Right side - time
	timeStr := m.currentTime.Format("03:04:05 PM")
	dateStr := m.currentTime.Format("Jan 02, 2006")
	rightContent := statusLabelStyle.Render(dateStr+"  ") + statusValueStyle.Render(timeStr)

	// Calculate spacing
	leftWidth := lipgloss.Width(leftContent)
	rightWidth := lipgloss.Width(rightContent)
	spacerWidth := width - leftWidth - rightWidth - 4 // -4 for padding
	if spacerWidth < 1 {
		spacerWidth = 1
	}
	spacer := statusItemStyle.Render(strings.Repeat(" ", spacerWidth))

	return statusBarStyle.Width(width).Render(leftContent + spacer + rightContent)
}

func (m Model) formatMetricValue(percent float64) string {
	valueStr := fmt.Sprintf("%5.1f%%", percent)

	if percent < 50 {
		return statusValueGoodStyle.Render(valueStr)
	} else if percent < 80 {
		return statusValueWarnStyle.Render(valueStr)
	}
	return statusValueCritStyle.Render(valueStr)
}

// openDirectory opens a directory in the system file explorer.
func openDirectory(path string) {
	// This is a no-op for now - would use platform-specific commands:
	// Windows: explorer.exe <path>
	// Linux: xdg-open <path>
	// macOS: open <path>
	_ = path
}
