package world_management

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/neuronexul/mcworker/internal/tui/styles"
)

// Import colors from shared styles package
var (
	primaryColor   = styles.PrimaryColor
	secondaryColor = styles.SecondaryColor
	accentColor    = styles.AccentColor
	borderColor    = styles.BorderColor

	successColor = styles.SuccessColor
	warningColor = styles.WarningColor
	errorColor   = styles.ErrorColor

	textColor    = styles.TextColor
	dimTextColor = styles.DimTextColor

	bgColor       = styles.BgColor
	cardBgColor   = styles.CardBgColor
	statusBgColor = styles.StatusBgColor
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
				Foreground(primaryColor).
				Background(cardBgColor).
				Bold(true).
				Padding(0, 0)

	sidebarSelectedIndicator = lipgloss.NewStyle().
					Foreground(primaryColor).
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
				BorderForeground(errorColor).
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

// Player card styles
var (
	playerCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Padding(0, 1).
			MarginRight(1).
			MarginBottom(1)

	playerCardSelectedStyle = playerCardStyle.
				BorderForeground(primaryColor)

	playerNameStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor).
			Bold(true)

	playerOnlineStyle = lipgloss.NewStyle().
				Foreground(successColor).
				Background(cardBgColor)

	playerOfflineStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)

	operatorHeadStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFD700")). // Gold color for operators
				Background(cardBgColor)

	regularHeadStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00CED1")). // Cyan color for regular players
				Background(cardBgColor)

	operatorLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFD700")).
				Background(cardBgColor).
				Bold(true)

	playerInfoLabelStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)

	playerInfoValueStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(cardBgColor)

	healthHeartStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF6B6B")). // Red for hearts
				Background(cardBgColor)

	foodStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DEB887")). // Tan/brown for food
			Background(cardBgColor)

	shortcutKeyStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Background(cardBgColor)

	shortcutDescStyle = lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)
)
