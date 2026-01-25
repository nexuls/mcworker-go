package world_management

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
)

const (
	maxLogLines  = 500
	sidebarWidth = 24
	headerHeight = 6
	inputHeight  = 3
)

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
	world *world.World
	cfg   *config.Config

	// Log management
	logs         []string
	logsViewport viewport.Model

	// Command input
	commandInput textinput.Model

	// UI state
	sidebar          SidebarModel
	focusArea        FocusArea
	selectedButton   ButtonType
	buttonsPositions map[ButtonType]ButtonPosition

	// Server status (display only for now)
	serverStatus  string
	playerCount   int
	maxPlayers    int
	storageUsages string

	// Dimensions
	width  int
	height int
}

// NewDashboardModel creates a new dashboard model for a world
func NewDashboardModel(w *world.World, cfg *config.Config) DashboardModel {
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
		logs:             make([]string, 0, maxLogLines),
		logsViewport:     vp,
		commandInput:     ti,
		sidebar:          NewSidebarModel(),
		focusArea:        FocusSidebar,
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
	return nil
}

// Update handles dashboard input
func (m DashboardModel) Update(msg tea.Msg) (DashboardModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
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
			if msg.X <= sidebarX {
				var cmd tea.Cmd
				m.sidebar, cmd = m.sidebar.Update(msg)
				cmds = append(cmds, cmd)
			}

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
				m.changeFocusOnClick(msg)

			case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
				if msg.X <= sidebarX {
					var cmd tea.Cmd
					m.sidebar, cmd = m.sidebar.Update(msg)
					cmds = append(cmds, cmd)
				}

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
			m.handleButtonSelect()
			return m, nil

		case "ctrl+r":
			m.selectedButton = ButtonRestart
			m.handleButtonSelect()
			return m, nil

		case "ctrl+shift+q":
			m.selectedButton = ButtonStop
			m.handleButtonSelect()
			return m, nil
		}

		// Handle input based on focus area
		switch m.focusArea {
		case FocusSidebar:
			var cmd tea.Cmd
			m.sidebar, cmd = m.sidebar.Update(msg)
			cmds = append(cmds, cmd)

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
				m.handleButtonSelect()
			}

		case FocusLogs:
			var cmd tea.Cmd
			m.logsViewport, cmd = m.logsViewport.Update(msg)
			cmds = append(cmds, cmd)

		case FocusInput:
			switch msg.String() {
			case "enter":
				cmd := m.commandInput.Value()
				if cmd != "" {
					m.addLog("> " + cmd)
					m.commandInput.SetValue("")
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

func (m *DashboardModel) changeFocusOnClick(msg tea.MouseMsg) {
	sidebarX := sidebarWidth + 1
	headerY := headerHeight - 1
	inputY := m.height - inputHeight - 1

	if msg.X <= sidebarX {
		if m.focusArea != FocusSidebar {
			m.focusArea = FocusSidebar
		}
	}

	if msg.X > sidebarX && msg.Y <= headerY {
		if m.focusArea != FocusButtons {
			m.focusArea = FocusButtons
		}
		m.handleButtonClick(msg)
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

	m.sidebar.SetFocused(m.focusArea == FocusSidebar)
	if m.focusArea == FocusInput {
		m.commandInput.Focus()
	} else {
		m.commandInput.Blur()
	}
}

func (m *DashboardModel) handleButtonClick(msg tea.MouseMsg) {
	for i, pos := range m.buttonsPositions {
		if msg.X >= pos.X && msg.X <= pos.X+pos.Width && msg.Y >= pos.Y && msg.Y <= pos.Y+pos.Height {
			if m.selectedButton == ButtonType(i) {
				m.handleButtonSelect()
			} else {
				m.selectedButton = ButtonType(i)
			}
			return
		}
	}
}

func (m *DashboardModel) cycleFocusForward() {
	switch m.focusArea {
	case FocusSidebar:
		m.sidebar.SetFocused(false)
		m.focusArea = FocusButtons
	case FocusButtons:
		m.focusArea = FocusLogs
	case FocusLogs:
		m.focusArea = FocusInput
		m.commandInput.Focus()
	case FocusInput:
		m.commandInput.Blur()
		m.focusArea = FocusSidebar
		m.sidebar.SetFocused(true)
	}
}

func (m *DashboardModel) cycleFocusBackward() {
	switch m.focusArea {
	case FocusSidebar:
		m.sidebar.SetFocused(false)
		m.focusArea = FocusInput
		m.commandInput.Focus()
	case FocusButtons:
		m.focusArea = FocusSidebar
		m.sidebar.SetFocused(true)
	case FocusLogs:
		m.focusArea = FocusButtons
	case FocusInput:
		m.commandInput.Blur()
		m.focusArea = FocusLogs
	}
}

// handleButtonSelect handles the button selection action
func (m *DashboardModel) handleButtonSelect() {
	// Dummy
	switch m.selectedButton {
	case ButtonStart:
		m.addLog("[ACTION] Start button pressed")
	case ButtonRestart:
		m.addLog("[ACTION] Restart button pressed")
	case ButtonStop:
		m.addLog("[ACTION] Stop button pressed")
	}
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

	m.sidebar.SetSize(sidebarWidth, availableHeight-1)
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
	return m.ViewContent()
}

// ViewContent renders the dashboard content
func (m *DashboardModel) ViewContent() string {
	contentWidth := m.width - sidebarWidth - 2
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Render sidebar
	sidebar := m.sidebar.View()

	// Render main content area
	mainContent := m.renderMainContent(contentWidth)

	// Join sidebar and main content horizontally
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainContent)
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

	if m.focusArea == FocusButtons {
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
	} else {
		startStyle = startButtonStyle
		restartStyle = restartButtonStyle
		stopStyle = stopButtonStyle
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
