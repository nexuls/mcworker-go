package styles

import "github.com/charmbracelet/lipgloss"

// Color palette - shared across TUI packages
var (
	PrimaryColor   = lipgloss.Color("#f1b467") // Amber/Gold
	SecondaryColor = lipgloss.Color("#81a1c1") // Cool blue
	AccentColor    = lipgloss.Color("#f1b467") // Amber
	BorderColor    = lipgloss.Color("#3b4261") // Border color

	SuccessColor = lipgloss.Color("#10B981") // Emerald green
	WarningColor = lipgloss.Color("#d69f39") // Orange/amber for warnings
	ErrorColor   = lipgloss.Color("#EF4444") // Red for errors

	TextColor    = lipgloss.Color("#F9FAFB") // Light gray
	DimTextColor = lipgloss.Color("#6B7280") // Muted gray

	BgColor       = lipgloss.Color("#1a1b26") // Dark background
	CardBgColor   = lipgloss.Color("#1a1b26") // Card background
	StatusBgColor = lipgloss.Color("#16161e") // Status bar background
)
