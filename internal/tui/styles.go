package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	primaryColor   = lipgloss.Color("#7C3AED") // Vibrant purple
	secondaryColor = lipgloss.Color("#10B981") // Emerald green
	accentColor    = lipgloss.Color("#F59E0B") // Amber
	successColor   = lipgloss.Color("#10B981") // Emerald green
	warningColor   = lipgloss.Color("#EF4444") // Red for high usage
	errorColor     = lipgloss.Color("#EF4444") // Red for high usage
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
			Padding(0, 3, 1)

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
	statusValueGoodStyle = lipgloss.NewStyle().
				Foreground(secondaryColor).
				Background(statusBgColor)

	statusValueWarnStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Background(statusBgColor)

	statusValueCritStyle = lipgloss.NewStyle().
				Foreground(warningColor).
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

	// Form styles
	formBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3b4261")).
			BorderBackground(cardBgColor).
			Background(cardBgColor).
			Padding(1, 3)

	formLabelStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor)

	formInputStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(cardBgColor).
			Padding(0, 1)

	formInputFocusedStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(cardBgColor).
				BorderForeground(primaryColor).
				Padding(0, 1)

	formErrorStyle = lipgloss.NewStyle().
			Foreground(warningColor).
			Background(cardBgColor).
			Bold(true)
)
