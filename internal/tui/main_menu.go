package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewMainMenuContent() string {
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

	return contentStr
}

func (m Model) renderMenu(width int) string {
	var menuItems strings.Builder

	// Title
	titleLine := menuTitleStyle.Render("  Main Menu")
	menuItems.WriteString(titleLine)
	menuItems.WriteString("\n")
	menuItems.WriteString(lipgloss.NewStyle().Background(cardBgColor).Foreground(lipgloss.Color("#3b4261")).Render(strings.Repeat("─", width-6)))
	menuItems.WriteString("\n")

	// Show warning banner if config is invalid
	if !m.configValid {
		warningStyle := lipgloss.NewStyle().
			Background(lipgloss.Color("#3b2a2a")).
			Foreground(lipgloss.Color("#ff6b6b")).
			Bold(true).
			Padding(0, 1).
			Align(lipgloss.Center).
			Width(width - 6)
		warningIcon := lipgloss.NewStyle().
			Background(lipgloss.Color("#3b2a2a")).
			Foreground(lipgloss.Color("#ff6b6b")).
			Render("⚠️ ")
		warningText := lipgloss.NewStyle().
			Background(lipgloss.Color("#3b2a2a")).
			Foreground(lipgloss.Color("#ff6b6b")).
			Render("System Setup Required")
		warningHint := lipgloss.NewStyle().
			Background(lipgloss.Color("#3b2a2a")).
			Foreground(lipgloss.Color("#888899")).
			Italic(true).
			Render(" - Complete setup to unlock all features")
		menuItems.WriteString(warningStyle.Render(warningIcon + warningText + warningHint))
		menuItems.WriteString("\n")
	}
	menuItems.WriteString("\n")

	for i, choice := range m.choices {
		isSelected := m.cursor == i
		isDisabled := !m.configValid && (i == 0 || i == 1) // Disable Create World and Manage Worlds
		menuItems.WriteString(m.renderMenuItem(i, choice, isSelected, isDisabled, width-6))
		if i < len(m.choices)-1 {
			menuItems.WriteString("\n\n") // More spacing between items
		}
	}

	return menuBoxStyle.Width(width).Render(menuItems.String())
}

func (m Model) renderMenuItem(index int, item MenuItem, selected bool, disabled bool, _ int) string {
	var line strings.Builder

	number := fmt.Sprintf("%d", index+1)

	if disabled {
		// Disabled item - grayed out
		disabledStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(lipgloss.Color("#4a4a5a"))
		lockIcon := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(lipgloss.Color("#5a5a6a")).
			Render(" 🔒 ")

		space := lipgloss.NewStyle().Background(cardBgColor).Render("   ")
		numberStr := disabledStyle.Render(number + ".")
		icon := disabledStyle.Render(" " + item.icon + " ")
		title := disabledStyle.Render(item.title)

		line.WriteString(space)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
		line.WriteString(lockIcon)
	} else if selected {
		// Selected item with better indicator
		indicator := indicatorStyle.Render("╭▸ ")
		numberStr := indicatorStyle.Render(number + ".")
		icon := selectedIconStyle.Render(" " + item.icon + " ")
		title := selectedMenuItemStyle.Render(item.title)

		line.WriteString(indicator)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
		line.WriteString("\n")

		// Description only shown for selected item
		descLine := indicatorStyle.Render("╰──────▸") +
			descriptionStyle.Render(" "+item.description)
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
