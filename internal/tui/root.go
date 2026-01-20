package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	primaryColor   = lipgloss.Color("#7C3AED") // Vibrant purple
	secondaryColor = lipgloss.Color("#10B981") // Emerald green
	accentColor    = lipgloss.Color("#F59E0B") // Amber
	textColor      = lipgloss.Color("#F9FAFB") // Light gray
	dimTextColor   = lipgloss.Color("#6B7280") // Muted gray
	bgColor        = lipgloss.Color("#1a1b26") // Dark background
	cardBgColor    = lipgloss.Color("#1a1b26") // Card background
	statusBgColor  = lipgloss.Color("#16161e") // Status bar background
)

const maxWidth = 90

// Styles - will be initialized with proper widths
var (
	baseStyle = lipgloss.NewStyle().
			Background(bgColor)

	logoStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Background(bgColor)

	taglineStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Italic(true).
			Background(bgColor)

	menuBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3b4261")).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Padding(1, 3)

	menuTitleStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Bold(true).
			Background(cardBgColor)

	menuItemStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(cardBgColor)

	selectedMenuItemStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Bold(true).
				Background(cardBgColor)

	descriptionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#9CA3AF")).
				Background(cardBgColor).
				Italic(true)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(statusBgColor).
			Padding(0, 2)

	statusItemStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(statusBgColor)

	statusLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#565f89")).
				Background(statusBgColor)

	statusValueStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(statusBgColor)

	helpBarStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(bgColor).
			Padding(0, 2)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Background(bgColor).
			Bold(true)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(bgColor)

	indicatorStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Background(cardBgColor).
			Bold(true)

	selectedIconStyle = lipgloss.NewStyle().
				Foreground(secondaryColor).
				Background(cardBgColor)

	dimIconStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(cardBgColor)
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

type Model struct {
	state       sessionState
	choices     []MenuItem
	cursor      int
	width       int
	height      int
	quitting    bool
	currentTime time.Time
}

func NewModel() Model {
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
	}
}

func tickEvery() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.EnterAltScreen, tea.SetWindowTitle("MineWorker"), tickEvery())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		// m.currentTime = time.Time(msg)
		location, err := time.LoadLocation("Asia/Kolkata")
		if err == nil {
			m.currentTime = time.Now().Local().In(location)
		}
		return m, tickEvery()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}
		case "down", "j":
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

	// Calculate content width (capped at maxWidth)
	contentWidth := m.width
	if contentWidth > maxWidth {
		contentWidth = maxWidth
	}

	// Build main content area
	var content strings.Builder

	// Logo (centered)
	content.WriteString(logoStyle.Render(logo))
	content.WriteString("\n")
	tagline := "Minecraft Server Management Made Simple"
	content.WriteString(taglineStyle.Render(tagline))
	content.WriteString("\n\n")

	// Menu
	menuContent := m.renderMenu(contentWidth - 6)
	content.WriteString(menuContent)
	helpBar := m.renderHelpBar(contentWidth - 6)

	// Calculate heights
	contentStr := content.String() + "\n" + helpBar
	contentHeight := lipgloss.Height(contentStr)

	// Status bar
	statusBar := m.renderStatusBar(m.width)
	bottomBarsHeight := 1 // status

	// Main content area height
	mainAreaHeight := m.height - bottomBarsHeight

	// Center the content in the main area
	centeredContent := lipgloss.Place(
		m.width,
		mainAreaHeight,
		lipgloss.Center,
		lipgloss.Center,
		contentStr,
		lipgloss.WithWhitespaceBackground(cardBgColor),
	)

	// Fill remaining space to push bars to bottom
	_ = contentHeight // suppress unused warning

	// Combine all parts
	fullScreen := centeredContent + "\n" + statusBar

	// Apply background to entire screen
	return baseStyle.Width(m.width).Height(m.height).Render(fullScreen)
}

func (m Model) renderMenu(width int) string {
	var menuItems strings.Builder

	// Title
	titleLine := menuTitleStyle.Render("  Main Menu")
	menuItems.WriteString(titleLine)
	menuItems.WriteString("\n")
	menuItems.WriteString(lipgloss.NewStyle().Background(cardBgColor).Foreground(lipgloss.Color("#3b4261")).Render(strings.Repeat("─", width-6)))
	menuItems.WriteString("\n\n")

	for i, choice := range m.choices {
		isSelected := m.cursor == i
		menuItems.WriteString(m.renderMenuItem(i, choice, isSelected, width-6))
		if i < len(m.choices)-1 {
			menuItems.WriteString("\n\n") // More spacing between items
		}
	}

	return menuBoxStyle.Width(width).Render(menuItems.String())
}

func (m Model) renderMenuItem(index int, item MenuItem, selected bool, width int) string {
	var line strings.Builder

	number := fmt.Sprintf("%d", index+1)

	if selected {
		// Selected item with better indicator
		indicator := indicatorStyle.Render("│▸ ")
		numberStr := indicatorStyle.Render(number + ".")
		icon := selectedIconStyle.Render(" " + item.icon + " ")
		title := selectedMenuItemStyle.Render(item.title)

		line.WriteString(indicator)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
		line.WriteString("\n")

		// Description only shown for selected item
		descLine := indicatorStyle.Render("│  ") +
			descriptionStyle.Render("   └─ "+item.description)
		line.WriteString(descLine)
	} else {
		// Unselected item - no description
		space := lipgloss.NewStyle().Background(cardBgColor).Render("   ")
		numberStr := menuItemStyle.Render(number + ".")
		icon := dimIconStyle.Render(" " + item.icon + " ")
		title := menuItemStyle.Render(item.title)

		line.WriteString(space)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
	}

	return line.String()
}

func (m Model) renderStatusBar(width int) string {
	// Left side items
	javaStatus := statusLabelStyle.Render("Java: ") + statusValueStyle.Render("Not configured")
	separator := statusItemStyle.Render("  │  ")
	memStatus := statusLabelStyle.Render("Memory: ") + statusValueStyle.Render("--")
	cpuStatus := statusLabelStyle.Render("CPU: ") + statusValueStyle.Render("--")
	worldsStatus := statusLabelStyle.Render("Worlds: ") + statusValueStyle.Render("0 running")

	leftContent := javaStatus + separator + memStatus + separator + cpuStatus + separator + worldsStatus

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

func (m Model) renderHelpBar(width int) string {
	helpItems := []struct {
		key  string
		desc string
	}{
		{"↑/↓", "Navigate"},
		{"1-4", "Quick Select"},
		{"Enter", "Confirm"},
		{"q", "Quit"},
	}

	var parts []string
	for _, item := range helpItems {
		part := helpKeyStyle.Render(item.key) + helpDescStyle.Render(" ") + helpDescStyle.Render(item.desc)
		parts = append(parts, part)
	}

	content := strings.Join(parts, helpDescStyle.Render("    "))

	// Center the help bar content
	contentWidth := lipgloss.Width(content)
	leftPad := (width - contentWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}

	return helpBarStyle.Width(width).Render(strings.Repeat(" ", leftPad) + content)
}
