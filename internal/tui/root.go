package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mineworker-go/internal/runtime/monitor"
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
	stateManageWorld
	stateSystemSetup
)

type tickMsg time.Time
type metricsMsg monitor.Metrics

type Model struct {
	state            sessionState
	choices          []MenuItem
	cursor           int
	width            int
	height           int
	quitting         bool
	currentTime      time.Time
	monitor          *monitor.Monitor
	metrics          monitor.Metrics
	createWorldModel CreateWorldModel
}

func NewModel() Model {
	mon := monitor.NewMonitor(2 * time.Second)
	mon.Start()

	return Model{
		state: stateMainMenu,
		choices: []MenuItem{
			{title: "Create World", description: "Set up a new Minecraft server world", icon: "🌍"},
			{title: "Manage Worlds", description: "Start, stop, and configure existing worlds", icon: "⚙️ "},
			{title: "System Setup", description: "Configure Java, networking, and cloud storage", icon: "🔧"},
			{title: "Exit", description: "Close MineWorker and return to terminal", icon: "👋"},
		},
		cursor:      0,
		width:       80,
		height:      24,
		currentTime: time.Now(),
		monitor:     mon,
		metrics:     mon.Get(),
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
	}

	// Route based on current state
	switch m.state {
	case stateCreateWorld:
		return m.updateCreateWorld(msg)
	default:
		return m.updateMainMenu(msg)
	}
}

func (m Model) updateCreateWorld(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" {
			if m.createWorldModel.GoBack() {
				// Go back to main menu
				m.state = stateMainMenu
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.createWorldModel, cmd = m.createWorldModel.Update(msg)
	return m, cmd
}

func (m Model) updateMainMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			m.monitor.Stop()
			return m, tea.Quit
		case "up", "k", "w":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}
		case "down", "j", "s":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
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

func (m Model) handleSelection() (tea.Model, tea.Cmd) {
	switch m.cursor {
	case 0: // Create World
		m.state = stateCreateWorld
		m.createWorldModel = NewCreateWorldModel()
		m.createWorldModel.width = m.width
		m.createWorldModel.height = m.height
		return m, m.createWorldModel.Init()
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
