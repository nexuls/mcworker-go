package world_management

import (
	"github.com/charmbracelet/lipgloss"
)

// Import colors from parent TUI package pattern
var (
	primaryColor   = lipgloss.Color("#7C3AED") // Vibrant purple
	secondaryColor = lipgloss.Color("#10B981") // Emerald green
	accentColor    = lipgloss.Color("#F59E0B") // Amber
	successColor   = lipgloss.Color("#10B981") // Emerald green
	warningColor   = lipgloss.Color("#EF4444") // Red
	textColor      = lipgloss.Color("#F9FAFB") // Light gray
	dimTextColor   = lipgloss.Color("#6B7280") // Muted gray
	bgColor        = lipgloss.Color("#1a1b26") // Dark background
	cardBgColor    = lipgloss.Color("#1a1b26") // Card background
	borderColor    = lipgloss.Color("#3b4261") // Border color
)

// Sidebar styles
var (
	sidebarStyle = lipgloss.NewStyle().
			Background(cardBgColor).
			Padding(1, 1)

	sidebarBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(borderColor).
				BorderBackground(cardBgColor).
				Background(cardBgColor).
				Padding(0, 1)

	sidebarTitleStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Background(cardBgColor).
				Bold(true).
				Align(lipgloss.Center)

	sidebarItemStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor).
				Padding(0, 0)

	sidebarSelectedStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(cardBgColor).
				Bold(true).
				Padding(0, 0)

	sidebarSelectedIndicator = lipgloss.NewStyle().
					Foreground(secondaryColor).
					Background(cardBgColor).
					Bold(true)

	helpBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Foreground(dimTextColor).
			Padding(0, 1)
)

// Header styles
var (
	headerStyle = lipgloss.NewStyle().
			Background(cardBgColor).
			Padding(0, 1)

	worldNameStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor).
			Bold(true)

	statusOnlineStyle = lipgloss.NewStyle().
				Foreground(successColor).
				Background(cardBgColor)

	statusOfflineStyle = lipgloss.NewStyle().
				Foreground(warningColor).
				Background(cardBgColor)

	descriptionStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor).
				Italic(true)

	infoLabelStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(cardBgColor)

	infoValueStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor)
)

// Button styles
var (
	buttonBaseStyle = lipgloss.NewStyle().
			Background(cardBgColor).
			BorderBackground(cardBgColor).
			Padding(0, 1).
			Align(lipgloss.Center)

	startButtonStyle = buttonBaseStyle.
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#075138")).
				Foreground(lipgloss.Color("#8a8a8a"))

	startButtonFocusedStyle = startButtonStyle.
				BorderForeground(successColor).
				Foreground(textColor).
				Bold(true)

	restartButtonStyle = buttonBaseStyle.
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#774d06ff")).
				Foreground(lipgloss.Color("#8a8a8a"))

	restartButtonFocusedStyle = restartButtonStyle.
					BorderForeground(accentColor).
					Foreground(textColor).
					Bold(true)

	stopButtonStyle = buttonBaseStyle.
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4f1717ff")).
			Foreground(lipgloss.Color("#8a8a8a"))

	stopButtonFocusedStyle = stopButtonStyle.
				BorderForeground(warningColor).
				Foreground(textColor).
				Bold(true)
)

// Logs viewport styles
var (
	logsBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Padding(0, 1)

	logLineStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor)

	logTimestampStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)
)

// Input styles
var (
	inputBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Padding(0, 1)

	inputFocusedBoxStyle = inputBoxStyle.
				BorderForeground(primaryColor)

	inputPromptStyle = lipgloss.NewStyle().
				Foreground(secondaryColor).
				Background(cardBgColor)

	inputTextStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor)

	inputPlaceholderStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor).
				Italic(true)
)

// Content panel style
var (
	contentPanelStyle = lipgloss.NewStyle().
				Background(cardBgColor)

	panelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(borderColor).
				BorderBackground(cardBgColor).
				Background(cardBgColor).
				Padding(0, 1)
)

// Help bar style
var (
	helpKeyStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Background(bgColor).
			Bold(true)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(bgColor)
)
