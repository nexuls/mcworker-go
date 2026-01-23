package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neuronexul/mineworker-go/internal/app"
	"github.com/neuronexul/mineworker-go/internal/config"
	"github.com/neuronexul/mineworker-go/internal/domain/world"
)

// Stage display information
var stageInfo = map[app.Stage]struct {
	icon  string
	label string
}{
	app.StageInit:     {icon: "📁", label: "Creating Directory"},
	app.StageJava:     {icon: "☕", label: "Java Runtime"},
	app.StageDownload: {icon: "⬇️", label: "Downloading Server"},
	app.StageSetup:    {icon: "⚙️", label: "Server Setup"},
	app.StageEula:     {icon: "📜", label: "EULA"},
	app.StageScripts:  {icon: "📝", label: "Generating Scripts"},
	app.StageConfig:   {icon: "💾", label: "Saving Config"},
	app.StageNetwork:  {icon: "🌐", label: "Network"},
	app.StageComplete: {icon: "✅", label: "Complete"},
	app.StageFailed:   {icon: "❌", label: "Failed"},
}

// Messages for async operations
type progressUpdateMsg app.ProgressUpdate
type logMessageMsg string
type creationCompleteMsg struct {
	world            *world.World
	err              error
	remainingUpdates []app.ProgressUpdate
	remainingLogs    []string
}

// CreationProgressModel displays the server creation progress
type CreationProgressModel struct {
	// World being created
	world *world.World

	// Config for session management
	cfg *config.Config

	// Progress tracking
	currentStage    app.Stage
	stageProgress   float64
	statusMessage   string
	completedStages []app.Stage

	// Logs
	logs       []string
	maxLogs    int
	logsOffset int

	// UI state
	spinner  spinner.Model
	width    int
	height   int
	complete bool
	failed   bool
	errMsg   string

	// Task management
	task     *app.CreateTask
	cancel   context.CancelFunc
	doneChan chan error
	started  bool
}

// NewCreationProgressModel creates a new creation progress model
func NewCreationProgressModel(w *world.World, cfg *config.Config) CreationProgressModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(secondaryColor).Background(cardBgColor)

	return CreationProgressModel{
		world:           w,
		cfg:             cfg,
		currentStage:    app.StageInit,
		logs:            make([]string, 0, 500),
		maxLogs:         500,
		logsOffset:      -1, // -1 means auto-scroll to bottom
		spinner:         sp,
		width:           80,
		height:          24,
		completedStages: make([]app.Stage, 0),
	}
}

func (m *CreationProgressModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.startCreation(),
	)
}

// startCreation begins the server creation process
func (m *CreationProgressModel) startCreation() tea.Cmd {
	// Create task with config
	task, err := app.NewCreateTask(m.world, m.cfg)
	if err != nil {
		m.failed = true
		m.errMsg = err.Error()
		m.addLog(fmt.Sprintf("ERROR: %v", err))
		return nil
	}

	m.task = task
	m.doneChan = make(chan error, 1)
	m.started = true

	// Set initial stage
	m.currentStage = app.StageInit
	m.statusMessage = "Initializing..."
	m.addLog("Starting server creation...")

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	m.cancel = cancel

	// Capture references for the goroutine to avoid stale pointer issues
	doneChan := m.doneChan
	taskRef := m.task

	// Start the creation task in a goroutine
	go func() {
		doneChan <- taskRef.Execute(ctx)
	}()

	// Start listening for updates
	return m.listenForUpdates()
}

// listenForUpdates listens for a single update from the task channels and returns it as a message
// Priority: Progress > Logs > Done (to ensure all buffered messages are processed)
// IMPORTANT: We capture task and doneChan by value to avoid issues with Bubble Tea's value receiver pattern
func (m *CreationProgressModel) listenForUpdates() tea.Cmd {
	// Capture references at call time to avoid closure capturing stale pointer state
	task := m.task
	doneChan := m.doneChan

	return func() tea.Msg {
		if task == nil || doneChan == nil {
			return nil
		}

		// First, try to read from Progress (non-blocking) - highest priority
		select {
		case update, ok := <-task.Progress:
			if ok {
				return progressUpdateMsg(update)
			}
			// Channel closed, fall through
		default:
			// Nothing available, fall through
		}

		// Then, try to read from Logs (non-blocking)
		select {
		case logMsg, ok := <-task.Logs:
			if ok {
				return logMessageMsg(logMsg)
			}
			// Channel closed, fall through
		default:
			// Nothing available, fall through
		}

		// Finally, do a blocking wait on all channels
		// Loop until we get a valid message or doneChan fires
		// This handles the case where Progress/Logs channels close before completion
		for {
			select {
			case update, ok := <-task.Progress:
				if ok {
					return progressUpdateMsg(update)
				}
				// Channel closed, continue waiting for doneChan
			case logMsg, ok := <-task.Logs:
				if ok {
					return logMessageMsg(logMsg)
				}
				// Channel closed, continue waiting for doneChan
			case err := <-doneChan:
				// Task completed, drain any remaining buffered messages
				return drainAndCompleteTask(task, err)
			}
		}
	}
}

// drainAndCompleteTask drains remaining messages from Progress/Logs and returns completion
// This is a standalone function to avoid closure capturing issues with pointer receivers
func drainAndCompleteTask(task *app.CreateTask, err error) tea.Msg {
	var remainingUpdates []app.ProgressUpdate
	var remainingLogs []string

	// Drain remaining progress updates
	for {
		select {
		case update, ok := <-task.Progress:
			if !ok {
				goto drainLogs
			}
			remainingUpdates = append(remainingUpdates, update)
		default:
			goto drainLogs
		}
	}

drainLogs:
	// Drain remaining log messages
	for {
		select {
		case logMsg, ok := <-task.Logs:
			if !ok {
				goto done
			}
			remainingLogs = append(remainingLogs, logMsg)
		default:
			goto done
		}
	}

done:
	return creationCompleteMsg{
		world:            nil, // Will be set from model state in Update handler
		err:              err,
		remainingUpdates: remainingUpdates,
		remainingLogs:    remainingLogs,
	}
}

func (m CreationProgressModel) Update(msg tea.Msg) (CreationProgressModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle log scrolling
		switch msg.String() {
		case "up", "k":
			m.scrollLogsUp(1)
		case "down", "j":
			m.scrollLogsDown(1)
		case "pgup":
			m.scrollLogsUp(10)
		case "pgdown":
			m.scrollLogsDown(10)
		case "home":
			m.logsOffset = 0
		case "end":
			m.logsOffset = -1 // Auto-scroll to bottom
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case spinner.TickMsg:
		if !m.complete && !m.failed {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case progressUpdateMsg:
		update := app.ProgressUpdate(msg)
		m.currentStage = update.Stage
		m.stageProgress = update.Progress
		m.statusMessage = update.Message

		if update.Stage == app.StageFailed {
			m.failed = true
			if update.Error != nil {
				m.errMsg = update.Error.Error()
			}
		} else if update.Progress >= 1.0 && update.Stage != app.StageComplete {
			// Stage completed (but not the final completion stage)
			m.completedStages = append(m.completedStages, update.Stage)
		}
		// Continue listening for more updates (including StageComplete - we need to wait for creationCompleteMsg)
		if !m.failed {
			cmds = append(cmds, m.listenForUpdates())
		}

	case logMessageMsg:
		m.addLog(string(msg))
		// Continue listening for more updates
		if !m.complete && !m.failed {
			cmds = append(cmds, m.listenForUpdates())
		}

	case creationCompleteMsg:
		// First, process any remaining updates that were drained
		for _, update := range msg.remainingUpdates {
			m.currentStage = update.Stage
			m.stageProgress = update.Progress
			m.statusMessage = update.Message
			if update.Progress >= 1.0 && update.Stage != app.StageComplete && update.Stage != app.StageFailed {
				m.completedStages = append(m.completedStages, update.Stage)
			}
		}
		// Then, process any remaining logs
		for _, logMsg := range msg.remainingLogs {
			m.addLog(logMsg)
		}
		// Finally, set completion state
		if msg.err != nil {
			m.failed = true
			m.errMsg = msg.err.Error()
			m.addLog(fmt.Sprintf("ERROR: %v", msg.err))
		} else {
			m.complete = true
			m.currentStage = app.StageComplete
			m.addLog("Server creation complete!")
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *CreationProgressModel) addLog(msg string) {
	var currentTime time.Time
	location, err := time.LoadLocation("Asia/Kolkata")
	if err == nil {
		currentTime = time.Now().Local().In(location)
	} else {
		currentTime = time.Now()
	}

	timestamp := currentTime.Format("15:04:05")

	// Split message by newlines to handle multi-line logs properly
	// This prevents the log box from overflowing when messages contain '\n'
	lines := strings.Split(msg, "\n")
	for _, line := range lines {
		m.logs = append(m.logs, fmt.Sprintf("[%s] %s", timestamp, line))
		if len(m.logs) > m.maxLogs {
			m.logs = m.logs[1:]
		}
	}
	// If auto-scrolling is enabled, keep at bottom
	if m.logsOffset == -1 {
		// Keep auto-scroll enabled
	}
}

// scrollLogsUp scrolls the log view up by n lines
func (m *CreationProgressModel) scrollLogsUp(n int) {
	maxLines := 12 // Visible lines in log box
	if len(m.logs) <= maxLines {
		return
	}

	// If at auto-scroll (bottom), set offset to end
	if m.logsOffset == -1 {
		m.logsOffset = len(m.logs) - maxLines
	}

	m.logsOffset -= n
	if m.logsOffset < 0 {
		m.logsOffset = 0
	}
}

// scrollLogsDown scrolls the log view down by n lines
func (m *CreationProgressModel) scrollLogsDown(n int) {
	maxLines := 12 // Visible lines in log box
	if len(m.logs) <= maxLines {
		return
	}

	maxOffset := len(m.logs) - maxLines

	// If at auto-scroll, nothing to scroll down
	if m.logsOffset == -1 {
		return
	}

	m.logsOffset += n
	if m.logsOffset >= maxOffset {
		m.logsOffset = -1 // Enable auto-scroll
	}
}

func (m CreationProgressModel) View() string {
	return m.ViewContent()
}

// ViewContent returns the progress view content
func (m CreationProgressModel) ViewContent() string {
	contentWidth := m.width
	if contentWidth > maxWidth {
		contentWidth = maxWidth
	}

	const gap = 2
	// Calculate column widths
	leftPanelWidth := 30
	rightPanelWidth := contentWidth - leftPanelWidth - gap
	if rightPanelWidth < 40 {
		rightPanelWidth = 40
	}

	// Calculate heights for right panel boxes
	statusBoxHeight := 4
	logsHeight := 12

	// Left panel: Header + Stages list
	leftPanel := m.renderLeftPanel(leftPanelWidth, statusBoxHeight+logsHeight+5)

	// Right panel: Current status on top, Logs below
	currentStatus := m.renderCurrentStatusBox(rightPanelWidth, statusBoxHeight)
	logs := m.renderLogsBox(rightPanelWidth, logsHeight)

	rightPanel := lipgloss.JoinVertical(lipgloss.Left,
		currentStatus,
		logs,
	)

	// Join left and right panels horizontally with styled gap
	// Use PaddingRight with background to fill the gap with color
	leftPanelWithGap := lipgloss.NewStyle().
		Background(cardBgColor).
		PaddingRight(gap).
		Render(leftPanel)

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		leftPanelWithGap,
		rightPanel,
	)

	// Add help at the bottom
	var content strings.Builder
	content.WriteString(mainContent)
	content.WriteString("\n\n")
	content.WriteString(m.renderHelp())

	return content.String()
}

func (m CreationProgressModel) renderHeader(width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Background(cardBgColor).
		Width(width).
		Align(lipgloss.Center)

	var title string
	if m.complete {
		title = "✅ SERVER CREATED SUCCESSFULLY"
	} else if m.failed {
		title = "❌ SERVER CREATION FAILED"
	} else {
		title = "⚡ CREATING SERVER"
	}

	subtitleStyle := lipgloss.NewStyle().
		Foreground(dimTextColor).
		Background(cardBgColor).
		Width(width).
		Align(lipgloss.Center).
		PaddingLeft(3)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render(title),
		subtitleStyle.Render(m.world.Name),
		subtitleStyle.Render(m.world.ServerType+" • "+m.world.MinecraftVersion),
	)
}

// renderLeftPanel renders the left panel with header and vertical stages list
func (m CreationProgressModel) renderLeftPanel(width int, height int) string {
	panelStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#444")).
		BorderBackground(cardBgColor).
		Background(cardBgColor).
		Width(width).
		Height(height).
		Padding(1, 1)

	// Header
	header := m.renderHeader(width - 4) // Account for padding/border

	// Stages list (vertical)
	stages := m.renderStagesVertical(width - 4)

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		stages,
	)

	return panelStyle.Render(content)
}

// renderStagesVertical renders stages as a vertical list
func (m CreationProgressModel) renderStagesVertical(width int) string {
	stages := []app.Stage{
		app.StageInit,
		app.StageJava,
		app.StageDownload,
		app.StageSetup,
		app.StageEula,
		app.StageScripts,
		app.StageConfig,
		app.StageNetwork,
	}

	var lines []string

	for _, stage := range stages {
		info := stageInfo[stage]
		isComplete := m.isStageComplete(stage)
		isCurrent := m.currentStage == stage && !m.complete && !m.failed

		var statusIcon string
		var textStyle lipgloss.Style

		if isComplete {
			statusIcon = "✓ "
			textStyle = lipgloss.NewStyle().Foreground(successColor).Background(cardBgColor)
		} else if isCurrent {
			statusIcon = m.spinner.View()
			textStyle = lipgloss.NewStyle().Foreground(secondaryColor).Bold(true).Background(cardBgColor)
		} else {
			statusIcon = "○ "
			textStyle = lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor)
		}

		// Render text part separately with its own style to avoid ANSI code interference from spinner
		textPart := textStyle.Render(fmt.Sprintf(" %s %s", info.icon, info.label))
		// Calculate remaining width and pad to fill
		lineContent := statusIcon + textPart
		lineStyle := lipgloss.NewStyle().Width(width).Background(cardBgColor)
		lines = append(lines, lineStyle.Render(lineContent))
	}

	return strings.Join(lines, "\n")
}

func (m CreationProgressModel) isStageComplete(stage app.Stage) bool {
	for _, s := range m.completedStages {
		if s == stage {
			return true
		}
	}
	return false
}

// renderCurrentStatusBox renders the current stage status in a bordered box
func (m CreationProgressModel) renderCurrentStatusBox(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#444")).
		BorderBackground(cardBgColor).
		Background(cardBgColor).
		Width(width).
		Height(height).
		Padding(0, 1)

	titleStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Bold(true).
		Background(cardBgColor).
		Width(width + 2)

	var content string

	if m.complete {
		// Show success info inside the box
		labelStyle := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor)
		valueStyle := lipgloss.NewStyle().Foreground(textColor).Bold(true).Background(cardBgColor)

		var info strings.Builder
		info.WriteString(labelStyle.Render("World: ") + valueStyle.Render(m.world.Name) + "\n")
		info.WriteString(labelStyle.Render("Directory: ") + valueStyle.Render(m.world.Path) + "\n")
		info.WriteString(labelStyle.Render("Server: ") + valueStyle.Render(m.world.ServerType+" "+m.world.MinecraftVersion) + "\n")
		info.WriteString(labelStyle.Render("Port: ") + valueStyle.Render(strconv.Itoa(m.world.Port)))
		content = info.String()
	} else if m.failed {
		// Show error info
		errorStyle := lipgloss.NewStyle().Foreground(errorColor).Background(cardBgColor)
		hintStyle := lipgloss.NewStyle().Foreground(dimTextColor).Italic(true).Background(cardBgColor)

		var info strings.Builder
		info.WriteString(errorStyle.Render("Error: "+m.errMsg) + "\n\n")
		info.WriteString(hintStyle.Render("Check the logs below for more details."))
		content = info.String()
	} else {
		// Show current stage progress
		info := stageInfo[m.currentStage]

		barWidth := width - 7
		if barWidth < 20 {
			barWidth = 20
		}
		filledWidth := int(m.stageProgress * float64(barWidth))
		if filledWidth > barWidth {
			filledWidth = barWidth
		}

		filled := strings.Repeat("█", filledWidth)
		empty := strings.Repeat("░", barWidth-filledWidth)

		barStyle := lipgloss.NewStyle().Foreground(secondaryColor).Background(cardBgColor)
		emptyBarStyle := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor)
		labelStyle := lipgloss.NewStyle().Foreground(textColor).Background(cardBgColor).Bold(true).Width(width)
		msgStyle := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Italic(true).Width(width)

		progressBar := barStyle.Render(filled) + emptyBarStyle.Render(empty)
		percent := lipgloss.NewStyle().Foreground(textColor).Background(cardBgColor).Render(
			fmt.Sprintf(" %d%%", int(m.stageProgress*100)),
		)

		content = lipgloss.JoinVertical(lipgloss.Left,
			labelStyle.Render(info.icon+" "+info.label),
			lipgloss.NewStyle().Width(width).Background(cardBgColor).Render(""),
			progressBar+percent,
			msgStyle.Render(m.statusMessage),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("📊 Current Stage"),
		boxStyle.Render(content),
	)
}

// renderLogsBox renders the logs in a bordered box with scroll support
func (m CreationProgressModel) renderLogsBox(width, maxLines int) string {
	visibleLines := maxLines // Account for padding/border

	// Calculate scroll indicator
	var scrollIndicator string
	if len(m.logs) > visibleLines {
		switch m.logsOffset {
		case -1:
			scrollIndicator = " ▼" // At bottom (auto-scroll)
		case 0:
			scrollIndicator = " ▲" // At top
		default:
			scrollIndicator = " ↕" // In middle
		}
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Bold(true).
		Background(cardBgColor).
		Width(width + 2)

	logStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#444")).
		BorderBackground(cardBgColor).
		Padding(0, 1).
		Width(width).
		Height(maxLines).
		Background(cardBgColor)

	// Determine which logs to display based on offset
	var displayLogs []string
	if len(m.logs) <= visibleLines {
		displayLogs = m.logs
	} else if m.logsOffset == -1 {
		// Auto-scroll: show last visibleLines
		displayLogs = m.logs[len(m.logs)-visibleLines:]
	} else {
		end := m.logsOffset + visibleLines
		if end > len(m.logs) {
			end = len(m.logs)
		}
		displayLogs = m.logs[m.logsOffset:end]
	}

	logContent := strings.Builder{}
	for _, log := range displayLogs {
		// Truncate long log lines to fit width
		logLine := log
		maxLogWidth := width - 4 // Account for padding and border
		if len(logLine) > maxLogWidth {
			logLine = logLine[:maxLogWidth-3] + "..."
		}
		logContent.WriteString(logLine + "\n")
	}

	// Pad with empty lines if needed
	for i := len(displayLogs); i < visibleLines; i++ {
		logContent.WriteString("\n")
	}

	// Build scroll hint
	scrollHint := ""
	if len(m.logs) > visibleLines {
		hintStyle := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor)
		position := len(m.logs) - visibleLines
		if m.logsOffset != -1 {
			position = m.logsOffset
		}
		scrollHint = hintStyle.Render(fmt.Sprintf(" [%d/%d]", position+visibleLines, len(m.logs)))
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("📋 Logs"+scrollIndicator+scrollHint),
		logStyle.Render(logContent.String()),
	)
}

func (m CreationProgressModel) renderHelp() string {
	if m.complete {
		return helpBarStyle.Render(
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Return to menu") +
				helpDescStyle.Render("    ") +
				helpKeyStyle.Render("o") + helpDescStyle.Render(" Open directory"),
		)
	}
	if m.failed {
		return helpBarStyle.Render(
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Return to menu") +
				helpDescStyle.Render("    ") +
				helpKeyStyle.Render("r") + helpDescStyle.Render(" Retry"),
		)
	}
	return helpBarStyle.Render(
		helpKeyStyle.Render("Esc") + helpDescStyle.Render(" Cancel") +
			helpDescStyle.Render("    ") +
			helpKeyStyle.Render("↑/↓") + helpDescStyle.Render(" Scroll logs"),
	)
}

// IsComplete returns true if creation is finished (success or failure)
func (m CreationProgressModel) IsComplete() bool {
	return m.complete || m.failed
}

// IsSuccess returns true if creation was successful
func (m CreationProgressModel) IsSuccess() bool {
	return m.complete && !m.failed
}

// GetWorldPath returns the path to the created world
func (m CreationProgressModel) GetWorldPath() string {
	return m.world.Path
}

// CreateWorldFromConfig creates a World from the form configuration
func CreateWorldFromConfig(cfg map[string]interface{}, basePath string) (*world.World, error) {
	name := getString(cfg, "name", "")
	if name == "" {
		return nil, fmt.Errorf("world name is required")
	}

	wcfg := world.WorldConfig{
		Name:             name,
		Description:      getString(cfg, "description", ""),
		MinecraftVersion: getString(cfg, "mcVersion", ""),
		ServerType:       getString(cfg, "serverType", "vanilla"),
		Port:             getInt(cfg, "port", 25565),
		DNS:              getString(cfg, "dns", ""),
		OnlineMode:       getBool(cfg, "onlineMode", true),
		Difficulty:       getString(cfg, "difficulty", "normal"),
		Gamemode:         getString(cfg, "gamemode", "survival"),
		PVP:              getBool(cfg, "pvp", true),
		AllowFlight:      getBool(cfg, "allowFlight", false),
	}

	w, err := world.NewWorld(wcfg)
	if err != nil {
		return nil, err
	}

	// Set the path
	w.Path = filepath.Join(basePath, name)

	// Set RAM from config
	w.MinRAM = getString(cfg, "minRAM", "2G")
	w.MaxRAM = getString(cfg, "maxRAM", "4G")

	return w, nil
}

// Helper functions for config parsing
func getString(cfg map[string]interface{}, key, defaultVal string) string {
	if v, ok := cfg[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return defaultVal
}

func getInt(cfg map[string]interface{}, key string, defaultVal int) int {
	if v, ok := cfg[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		case string:
			if i, err := strconv.Atoi(val); err == nil {
				return i
			}
		}
	}
	return defaultVal
}

func getBool(cfg map[string]interface{}, key string, defaultVal bool) bool {
	if v, ok := cfg[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return defaultVal
}
