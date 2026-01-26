package world_management

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/app"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
)

const (
	maxLogLines  = 500
	sidebarWidth = 24
	headerHeight = 6
	inputHeight  = 3
	tickInterval = 1 * time.Second
)

// TickMsg is sent periodically to update status
type TickMsg time.Time

// LogMsg is sent when a new log line is received
type LogMsg string

// InitialLogsMsg is sent when initial logs are loaded
type InitialLogsMsg []string

// ActionResultMsg is sent when an action completes
type ActionResultMsg struct {
	Action  string
	Success bool
	Message string
}

// FocusArea represents the current focus area in the dashboard
type FocusArea int

const (
	FocusSidebar FocusArea = iota
	FocusLogs
	FocusInput
	FocusButtons
)

// ButtonType represents the action buttons
type ButtonType int

const (
	ButtonStart ButtonType = iota
	ButtonRestart
	ButtonStop
)

// ButtonPosition represents the position and size of a button
type ButtonPosition struct {
	X      int
	Y      int
	Width  int
	Height int
}

// DashboardModel is the main console/dashboard screen
type DashboardModel struct {
	world   *world.World
	cfg     *config.Config
	manager *app.WorldManager

	// Log management
	logs         []string
	logsViewport viewport.Model

	// Command input
	commandInput textinput.Model

	// UI state
	focusArea        FocusArea
	selectedButton   ButtonType
	buttonsPositions map[ButtonType]ButtonPosition

	// Server status (updated in real-time)
	serverStatus  string
	playerCount   int
	maxPlayers    int
	storageUsages string

	// Log tracking to avoid duplicates
	previousLogCount int

	// Dimensions
	width  int
	height int
}

// NewDashboardModel creates a new dashboard model for a world
func NewDashboardModel(w *world.World, cfg *config.Config, manager *app.WorldManager) DashboardModel {
	// Create viewport for logs
	vp := viewport.New(80, 10)
	vp.Style = lipgloss.NewStyle().Background(cardBgColor)
	vp.MouseWheelEnabled = true

	// Create text input for commands
	ti := textinput.New()
	ti.Placeholder = "Input..."
	ti.Prompt = "> "
	ti.PromptStyle = inputPromptStyle
	ti.TextStyle = inputTextStyle
	ti.PlaceholderStyle = inputPlaceholderStyle
	ti.CharLimit = 256

	return DashboardModel{
		world:            w,
		cfg:              cfg,
		manager:          manager,
		logs:             make([]string, 0, maxLogLines),
		logsViewport:     vp,
		commandInput:     ti,
		focusArea:        FocusButtons,
		selectedButton:   ButtonStart,
		buttonsPositions: make(map[ButtonType]ButtonPosition),
		serverStatus:     "Offline",
		playerCount:      0,
		maxPlayers:       w.MaxPlayers,
		storageUsages:    w.MaxRAM,
	}
}

// Init initializes the dashboard
func (m DashboardModel) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		m.fetchInitialLogs(),
	)
}

// tickCmd creates a tick command
func tickCmd() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// fetchInitialLogs fetches logs if server is running
func (m DashboardModel) fetchInitialLogs() tea.Cmd {
	return func() tea.Msg {
		if m.manager == nil {
			return nil
		}
		logs, err := m.manager.GetLogs(100)
		if err == nil && len(logs) > 0 {
			return InitialLogsMsg(logs)
		}
		return nil
	}
}

// pollLogs fetches new logs from the session
func (m DashboardModel) pollLogs() tea.Cmd {
	return func() tea.Msg {
		if m.manager == nil {
			return nil
		}
		// Fetch more lines than our buffer to ensure we catch new ones
		logs, err := m.manager.GetLogs(maxLogLines)
		if err != nil || len(logs) == 0 {
			return nil
		}
		return InitialLogsMsg(logs)
	}
}

// Update handles dashboard input
func (m DashboardModel) Update(msg tea.Msg) (DashboardModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case TickMsg:
		// Update status periodically
		m.updateStatus()
		cmds = append(cmds, tickCmd())
		// Poll for new logs
		cmds = append(cmds, m.pollLogs())

	case InitialLogsMsg:
		// Handle batch of logs from initial fetch or polling
		if len(msg) > 0 {
			// Check if we have new logs by comparing count
			if len(msg) != m.previousLogCount {
				// Replace all logs with the fresh content from tmux
				m.logs = make([]string, 0, maxLogLines)
				for _, log := range msg {
					if log != "" { // Skip empty lines
						m.logs = append(m.logs, log)
					}
				}
				m.previousLogCount = len(msg)
				m.updateLogsContent()
			}
		}

	case LogMsg:
		// Add single log line (for manual additions like commands)
		m.addLog(string(msg))

	case ActionResultMsg:
		// Handle action result
		if msg.Success {
			m.addLog(fmt.Sprintf("[SUCCESS] %s: %s", msg.Action, msg.Message))
		} else {
			m.addLog(fmt.Sprintf("[ERROR] %s: %s", msg.Action, msg.Message))
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height - 1
		m.updateDimensions()

	case tea.MouseMsg:
		sidebarX := sidebarWidth + 1
		headerY := headerHeight - 1
		inputY := m.height - inputHeight - 1

		switch msg.Action {
		case tea.MouseActionMotion:
			if msg.X > sidebarX && msg.Y > headerY && msg.Y <= inputY {
				var cmd tea.Cmd
				m.logsViewport, cmd = m.logsViewport.Update(msg)
				cmds = append(cmds, cmd)
			}

			if msg.X > sidebarX && msg.Y > inputY && msg.Y < m.height {
				var cmd tea.Cmd
				m.commandInput, cmd = m.commandInput.Update(msg)
				cmds = append(cmds, cmd)
			}

		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonLeft:
				cmd := m.changeFocusOnClick(msg)
				if cmd != nil {
					cmds = append(cmds, cmd)
				}

			case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
				if msg.X > sidebarX && msg.Y > headerY && msg.Y <= inputY {
					var cmd tea.Cmd
					m.logsViewport, cmd = m.logsViewport.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			// Cycle focus: Sidebar -> Buttons -> Logs -> Input -> Sidebar
			m.cycleFocusForward()
			return m, nil

		case "shift+tab":
			m.cycleFocusBackward()
			return m, nil

		case "ctrl+s":
			m.selectedButton = ButtonStart
			return m, m.handleButtonSelect()

		case "ctrl+r":
			m.selectedButton = ButtonRestart
			return m, m.handleButtonSelect()

		case "ctrl+shift+q":
			m.selectedButton = ButtonStop
			return m, m.handleButtonSelect()
		}

		// Handle input based on focus area
		switch m.focusArea {
		case FocusButtons:
			switch msg.String() {
			case "left", "h":
				if m.selectedButton > ButtonStart {
					m.selectedButton--
				}
			case "right", "l":
				if m.selectedButton < ButtonStop {
					m.selectedButton++
				}
			case "enter":
				return m, m.handleButtonSelect()
			}

		case FocusLogs:
			var cmd tea.Cmd
			m.logsViewport, cmd = m.logsViewport.Update(msg)
			cmds = append(cmds, cmd)

		case FocusInput:
			switch msg.String() {
			case "enter":
				cmdText := m.commandInput.Value()
				if cmdText != "" {
					m.addLog("> " + cmdText)
					m.commandInput.SetValue("")
					// Send command to server if running
					if m.manager != nil {
						err := m.manager.SendCommand(cmdText)
						if err != nil {
							m.addLog("[ERROR] " + err.Error())
						}
					}
				}
			default:
				var cmd tea.Cmd
				m.commandInput, cmd = m.commandInput.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *DashboardModel) changeFocusOnClick(msg tea.MouseMsg) tea.Cmd {
	sidebarX := sidebarWidth + 1
	headerY := headerHeight - 1
	inputY := m.height - inputHeight - 1

	var cmd tea.Cmd

	if msg.X <= sidebarX {
		if m.focusArea != FocusSidebar {
			m.focusArea = FocusSidebar
		}
	}

	if msg.X > sidebarX && msg.Y <= headerY {
		if m.focusArea != FocusButtons {
			m.focusArea = FocusButtons
		}
		cmd = m.handleButtonClick(msg)
	}

	if msg.X > sidebarX && msg.Y > headerY && msg.Y <= inputY {
		if m.focusArea != FocusLogs {
			m.focusArea = FocusLogs
		}
	}

	if msg.X > sidebarX && msg.Y > inputY && msg.Y < m.height {
		if m.focusArea != FocusInput {
			m.focusArea = FocusInput
		}
	}

	if m.focusArea == FocusInput {
		m.commandInput.Focus()
	} else {
		m.commandInput.Blur()
	}

	return cmd
}

func (m *DashboardModel) handleButtonClick(msg tea.MouseMsg) tea.Cmd {
	for i, pos := range m.buttonsPositions {
		if msg.X >= pos.X && msg.X <= pos.X+pos.Width && msg.Y >= pos.Y && msg.Y <= pos.Y+pos.Height {
			if m.selectedButton == ButtonType(i) {
				return m.handleButtonSelect()
			} else {
				m.selectedButton = ButtonType(i)
			}
			return nil
		}
	}
	return nil
}

func (m *DashboardModel) cycleFocusForward() {
	switch m.focusArea {
	case FocusButtons:
		m.focusArea = FocusLogs
	case FocusLogs:
		m.focusArea = FocusInput
		m.commandInput.Focus()
	case FocusInput:
		m.commandInput.Blur()
		m.focusArea = FocusButtons
	}
}

func (m *DashboardModel) cycleFocusBackward() {
	switch m.focusArea {
	case FocusButtons:
		m.focusArea = FocusInput
		m.commandInput.Focus()
	case FocusLogs:
		m.focusArea = FocusButtons
	case FocusInput:
		m.commandInput.Blur()
		m.focusArea = FocusLogs
	}
}

// handleButtonSelect handles the button selection action
func (m *DashboardModel) handleButtonSelect() tea.Cmd {
	if m.manager == nil {
		m.addLog("[ERROR] No manager available")
		return nil
	}

	switch m.selectedButton {
	case ButtonStart:
		m.addLog("[ACTION] Starting server...")
		return func() tea.Msg {
			err := m.manager.StartWorld(context.Background())
			if err != nil {
				return ActionResultMsg{Action: "Start", Success: false, Message: err.Error()}
			}
			return ActionResultMsg{Action: "Start", Success: true, Message: "Server started"}
		}
	case ButtonRestart:
		m.addLog("[ACTION] Restarting server...")
		return func() tea.Msg {
			err := m.manager.RestartWorld(context.Background())
			if err != nil {
				return ActionResultMsg{Action: "Restart", Success: false, Message: err.Error()}
			}
			return ActionResultMsg{Action: "Restart", Success: true, Message: "Server restarted"}
		}
	case ButtonStop:
		m.addLog("[ACTION] Stopping server...")
		return func() tea.Msg {
			err := m.manager.StopWorld(context.Background())
			if err != nil {
				return ActionResultMsg{Action: "Stop", Success: false, Message: err.Error()}
			}
			return ActionResultMsg{Action: "Stop", Success: true, Message: "Server stopped"}
		}
	}
	return nil
}

// updateStatus updates the server status from the WorldManager
func (m *DashboardModel) updateStatus() {
	if m.manager == nil {
		return
	}

	status := m.manager.GetStatus(context.Background())

	switch status.Status {
	case app.StatusOnline:
		m.serverStatus = "Online"
	case app.StatusOffline:
		m.serverStatus = "Offline"
	case app.StatusStarting:
		m.serverStatus = "Starting"
	case app.StatusStopping:
		m.serverStatus = "Stopping"
	default:
		m.serverStatus = string(status.Status)
	}

	m.playerCount = status.PlayerCount
	m.maxPlayers = status.MaxPlayers
	m.storageUsages = status.DiskUsage
}

// updateDimensions recalculates component sizes
func (m *DashboardModel) updateDimensions() {
	// Content width = total width - sidebar - gaps
	contentWidth := m.width - sidebarWidth - 2
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Available height = total height - status bar (1)
	availableHeight := m.height - 1

	// Logs height = available - header - input - gaps
	logsHeight := availableHeight - headerHeight - inputHeight - 2
	if logsHeight < 5 {
		logsHeight = 5
	}

	m.logsViewport.Width = contentWidth - 4 // account for borders
	m.logsViewport.Height = logsHeight + 1  // account for borders
	m.logsViewport.YPosition = headerHeight + 1

	m.commandInput.Width = contentWidth - 8
}

// SetSize sets the dashboard dimensions
func (m *DashboardModel) SetSize(width, height int) {
	m.width = width
	m.height = height - 1
	m.updateDimensions()
}

// addLog adds a log line with ring buffer behavior
func (m *DashboardModel) addLog(msg string) {
	if len(m.logs) >= maxLogLines {
		m.logs = m.logs[1:]
	}
	m.logs = append(m.logs, msg)
	m.updateLogsContent()
}

// updateLogsContent updates the viewport content
func (m *DashboardModel) updateLogsContent() {
	content := strings.Join(m.logs, "\n")
	m.logsViewport.SetContent(content)
	m.logsViewport.GotoBottom()
}

// View renders the dashboard
func (m *DashboardModel) View() string {
	return m.ViewMainContent()
}

// ViewMainContent renders just the main dashboard area (without sidebar)
func (m *DashboardModel) ViewMainContent() string {
	contentWidth := m.width - sidebarWidth - 2
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Render main content area
	return m.renderMainContent(contentWidth)
}

// renderMainContent renders the main dashboard area
func (m *DashboardModel) renderMainContent(width int) string {
	// Calculate heights
	logsHeight := m.height - headerHeight - inputHeight - 2

	// Header with world info and buttons
	header := m.renderHeader(width)

	// Logs viewport
	logs := m.renderLogs(width, logsHeight)

	// Command input
	input := m.renderInput(width)

	// Stack vertically
	return lipgloss.JoinVertical(lipgloss.Left, header, logs, input)
}

// renderHeader renders the world info header with action buttons
func (m *DashboardModel) renderHeader(width int) string {
	// Left side: World name, status, description, info
	name := worldNameStyle.Render(m.world.Name)

	statusDot := "◉"
	var status string
	if m.serverStatus == "Online" {
		status = statusOnlineStyle.Render(statusDot + " " + m.serverStatus)
	} else {
		status = statusOfflineStyle.Render(statusDot + " " + m.serverStatus)
	}

	titleLine := name + lipgloss.NewStyle().Background(cardBgColor).Render("  ") + status

	// Description
	desc := m.world.Description
	if desc == "" {
		desc = "No description"
	}
	descLine := descriptionStyle.Render(desc)

	// Info row
	hostPort := fmt.Sprintf("localhost:%d", m.world.Port)
	if m.cfg != nil && m.cfg.DNS.Cloudflare != nil && m.cfg.DNS.Cloudflare.BaseDomain != "" {
		hostPort = fmt.Sprintf("%s:%d", m.cfg.DNS.Cloudflare.BaseDomain, m.world.Port)
	}

	serverType := m.world.ServerType
	if serverType == "" {
		serverType = "Unknown"
	}
	version := m.world.MinecraftVersion
	if version == "" {
		version = "?"
	}

	infoLine1 := infoLabelStyle.Render("🌐 ") + infoValueStyle.Render(hostPort) +
		infoLabelStyle.Render("\n⚙️ ") + infoValueStyle.Render(fmt.Sprintf("%s (%s)", serverType, version))

	infoLine2 := infoLabelStyle.Render("👥 ") + infoValueStyle.Render(fmt.Sprintf("%d/%d", m.playerCount, m.maxPlayers)) +
		infoLabelStyle.Render("\n💾 ") + infoValueStyle.Render(m.storageUsages)

	// Add spacing between columns with background
	infoLine1 = lipgloss.NewStyle().Background(cardBgColor).PaddingRight(4).Render(infoLine1)
	infoLine2 = lipgloss.NewStyle().Background(cardBgColor).Render(infoLine2)

	infoLine := lipgloss.JoinHorizontal(lipgloss.Top, infoLine1, infoLine2)

	maxWidth := lipgloss.Width(titleLine)
	maxWidth = max(maxWidth, lipgloss.Width(descLine))
	maxWidth = max(maxWidth, lipgloss.Width(infoLine))

	bgStyle := lipgloss.NewStyle().Background(cardBgColor)
	titleLine = bgStyle.Width(maxWidth).Render(titleLine)
	descLine = bgStyle.Width(maxWidth).Render(descLine)
	infoLine = bgStyle.Width(maxWidth).Render(infoLine)

	// Left content (title, desc, info stacked vertically)
	leftContent := lipgloss.JoinVertical(lipgloss.Left, titleLine, descLine, infoLine)

	// Right side: Buttons
	buttons := m.renderButtons(lipgloss.Width(leftContent), width)

	// Calculate widths for horizontal layout
	leftWidth := lipgloss.Width(leftContent)
	buttonsWidth := lipgloss.Width(buttons)
	innerWidth := width - 4 // account for border

	// Add spacer between left and right content
	spacerWidth := innerWidth - leftWidth - buttonsWidth
	if spacerWidth < 1 {
		spacerWidth = 1
	}
	leftContent = lipgloss.NewStyle().Background(cardBgColor).PaddingRight(spacerWidth).Render(leftContent)

	// Join horizontally: left content + spacer + buttons
	content := lipgloss.JoinHorizontal(lipgloss.Top, leftContent, buttons)

	if m.focusArea == FocusButtons {
		panelBorderStyle = panelBorderStyle.BorderForeground(primaryColor)
	} else {
		panelBorderStyle = panelBorderStyle.BorderForeground(borderColor)
	}

	return panelBorderStyle.Width(width - 2).Render(content)
}

// renderButtons renders the action buttons
func (m *DashboardModel) renderButtons(leftWidth int, width int) string {
	var startStyle, restartStyle, stopStyle lipgloss.Style

	switch m.selectedButton {
	case ButtonStart:
		startStyle = startButtonFocusedStyle
		restartStyle = restartButtonStyle
		stopStyle = stopButtonStyle
	case ButtonRestart:
		startStyle = startButtonStyle
		restartStyle = restartButtonFocusedStyle
		stopStyle = stopButtonStyle
	case ButtonStop:
		startStyle = startButtonStyle
		restartStyle = restartButtonStyle
		stopStyle = stopButtonFocusedStyle
	}

	spacer := lipgloss.NewStyle().Background(cardBgColor).PaddingRight(0)

	startBtn := spacer.Render(startStyle.Render("Start\nCtrl+S"))
	restartBtn := spacer.Render(restartStyle.Render("Restart\nCtrl+R"))
	stopBtn := stopStyle.Render("Stop\nCtrl+Shift+Q")

	buttons := lipgloss.JoinHorizontal(lipgloss.Top, startBtn, restartBtn, stopBtn)

	// Calculate button positions
	// Base X position is after sidebar + some padding for header content
	buttonsWidth := lipgloss.Width(buttons)
	innerWidth := width - 4
	spacerWidth := innerWidth - leftWidth - buttonsWidth
	if spacerWidth < 1 {
		spacerWidth = 1
	}

	baseX := sidebarWidth + 1 + leftWidth + spacerWidth + 2
	currentX := baseX

	startWidth := lipgloss.Width(startBtn)
	startHeight := lipgloss.Height(startBtn)
	m.buttonsPositions[ButtonStart] = ButtonPosition{
		X:      currentX,
		Y:      1, // Top of header area
		Width:  startWidth,
		Height: startHeight,
	}
	currentX += startWidth

	restartWidth := lipgloss.Width(restartBtn)
	restartHeight := lipgloss.Height(restartBtn)
	m.buttonsPositions[ButtonRestart] = ButtonPosition{
		X:      currentX,
		Y:      1,
		Width:  restartWidth,
		Height: restartHeight,
	}
	currentX += restartWidth

	stopWidth := lipgloss.Width(stopBtn)
	stopHeight := lipgloss.Height(stopBtn)
	m.buttonsPositions[ButtonStop] = ButtonPosition{
		X:      currentX,
		Y:      1,
		Width:  stopWidth,
		Height: stopHeight,
	}

	return buttons
}

// renderLogs renders the scrollable logs area
func (m DashboardModel) renderLogs(width, height int) string {
	boxWidth := width - 2
	activeBorderColor := borderColor
	if m.focusArea == FocusLogs {
		activeBorderColor = primaryColor
	}

	// Check if scrollable
	isScrollable := m.logsViewport.TotalLineCount() > m.logsViewport.VisibleLineCount()

	// Create style - use custom border without bottom if scrollable
	var style lipgloss.Style
	// Custom border without bottom - we'll add it manually
	customBorder := lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
	}
	style = lipgloss.NewStyle().
		Border(customBorder, false, true, !isScrollable, true). // no bottom border
		BorderForeground(activeBorderColor).
		BorderBackground(cardBgColor).
		Background(cardBgColor).
		Padding(0, 1).
		Width(boxWidth).
		Height(height)

	if len(m.logs) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(cardBgColor).
			Italic(true).
			Render("No logs yet. Start the server to see output here.")
		if isScrollable {
			return m.buildTopBorder(boxWidth, activeBorderColor, " Server Logs ") + "\n" +
				style.Render(placeholder) + "\n" +
				m.buildBottomBorder(boxWidth, activeBorderColor, 0)
		}
		return m.buildTopBorder(boxWidth, activeBorderColor, " Server Logs ") + "\n" +
			style.Render(placeholder)
	}

	rendered := m.buildTopBorder(boxWidth, activeBorderColor, " Server Logs ") + "\n" +
		style.Render(m.logsViewport.View())

	// Add custom bottom border with scroll percentage
	if isScrollable {
		scrollPercent := int(m.logsViewport.ScrollPercent() * 100)
		bottomBorder := m.buildBottomBorder(boxWidth, activeBorderColor, scrollPercent)
		rendered = rendered + "\n" + bottomBorder
	}

	return rendered
}

// buildTopBorder creates a top border with title
func (m DashboardModel) buildTopBorder(width int, borderColorVal lipgloss.Color, title string) string {
	// Rounded border characters
	const topLeft = "╭"
	const topRight = "╮"
	const horizontal = "─"

	labelLen := len(title)

	// Calculate border segments
	// Total width = bottomLeft + horizontal chars + bottomRight
	innerWidth := width - 2 // subtract corners
	if innerWidth < labelLen+4 {
		// Not enough space, just build plain border
		borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
		return borderStyle.Render(topLeft + strings.Repeat(horizontal, innerWidth) + topRight)
	}

	// Position label near the right side
	leftPadding := 1
	rightBorderLen := innerWidth - labelLen - leftPadding + 2

	borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
	labelStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)

	leftPart := borderStyle.Render(topLeft + strings.Repeat(horizontal, leftPadding))
	labelPart := labelStyle.Render(title)
	rightPart := borderStyle.Render(strings.Repeat(horizontal, rightBorderLen) + topRight)

	return leftPart + labelPart + rightPart
}

// buildBottomBorder creates a bottom border with scroll percentage
func (m DashboardModel) buildBottomBorder(width int, borderColorVal lipgloss.Color, scrollPercent int) string {
	// Rounded border characters
	const bottomLeft = "╰"
	const bottomRight = "╯"
	const horizontal = "─"

	arrow := "↕"
	switch scrollPercent {
	case 0:
		arrow = "↑"
	case 100:
		arrow = "↓"
	}

	scrollLabel := fmt.Sprintf(" %d%% %s ", scrollPercent, arrow)
	labelLen := len([]rune(scrollLabel))

	// Calculate border segments
	// Total width = bottomLeft + horizontal chars + bottomRight
	innerWidth := width - 2 // subtract corners
	if innerWidth < labelLen+4 {
		// Not enough space, just build plain border
		borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
		return borderStyle.Render(bottomLeft + strings.Repeat(horizontal, innerWidth) + bottomRight)
	}

	// Position label near the right side
	rightPadding := 1
	leftBorderLen := innerWidth - labelLen - rightPadding + 2

	borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
	labelStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)

	leftPart := borderStyle.Render(bottomLeft + strings.Repeat(horizontal, leftBorderLen))
	labelPart := labelStyle.Render(scrollLabel)
	rightPart := borderStyle.Render(strings.Repeat(horizontal, rightPadding) + bottomRight)

	return leftPart + labelPart + rightPart
}

// renderInput renders the command input field
func (m DashboardModel) renderInput(width int) string {
	style := inputBoxStyle.Width(width - 2)
	if m.focusArea == FocusInput {
		style = inputFocusedBoxStyle.Width(width - 2)
	}

	return style.Render(m.commandInput.View())
}

// GetWorld returns the world being managed
func (m DashboardModel) GetWorld() *world.World {
	return m.world
}
