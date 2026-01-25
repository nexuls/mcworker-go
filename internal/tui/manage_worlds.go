package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
)

// ASCII art title for Manage Worlds
const manageWorldsTitle = `
 █▄ ▄█ ▄▀▄ █▄ █ ▄▀▄ ▄▀  ██▀   █   █ ▄▀▄ █▀▄ █   █▀▄ ▄▀▀
 █ ▀ █ █▀█ █ ▀█ █▀█ ▀▄█ █▄▄   ▀▄▀▄▀ ▀▄▀ █▀▄ █▄▄ █▄▀ ▄█▀`

// ManageWorldsModel handles the manage worlds screen.
type ManageWorldsModel struct {
	worlds       []*world.World
	cfg          *config.Config
	cursor       int
	scrollOffset int
	width        int
	height       int
	errMsg       string
}

// NewManageWorldsModel creates a new ManageWorldsModel and discovers worlds.
func NewManageWorldsModel() ManageWorldsModel {
	m := ManageWorldsModel{}

	// Get config path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		m.errMsg = "Failed to get home directory: " + err.Error()
		return m
	}
	configPath := filepath.Join(homeDir, ".mcworker", "config.json")

	// Load config to get worlds directory
	cfg, err := config.Load(configPath)
	if err != nil {
		m.errMsg = "Failed to load config: " + err.Error()
		return m
	}

	// Discover worlds
	worlds, err := world.DiscoverWorlds(cfg.Base.WorldsDir)
	if err != nil {
		m.errMsg = "Failed to discover worlds: " + err.Error()
		return m
	}

	m.worlds = worlds
	m.cfg = cfg
	return m
}

// Init implements tea.Model.
func (m ManageWorldsModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m ManageWorldsModel) Update(msg tea.Msg) (ManageWorldsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.MouseMsg:
		switch msg.Action {
		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if m.cursor > 0 {
					m.cursor--
					// Adjust scroll offset if cursor goes above visible area
					if m.cursor < m.scrollOffset {
						m.scrollOffset = m.cursor
					}
				}
			case tea.MouseButtonWheelDown:
				if m.cursor < len(m.worlds)-1 {
					m.cursor++
					// Adjust scroll offset if cursor goes below visible area
					visibleItems := m.getVisibleItemCount()
					if m.cursor >= m.scrollOffset+visibleItems {
						m.scrollOffset = m.cursor - visibleItems + 1
					}
				}
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k", "w":
			if m.cursor > 0 {
				m.cursor--
				// Adjust scroll offset if cursor goes above visible area
				if m.cursor < m.scrollOffset {
					m.scrollOffset = m.cursor
				}
			}
		case "down", "j", "s":
			if m.cursor < len(m.worlds)-1 {
				m.cursor++
				// Adjust scroll offset if cursor goes below visible area
				visibleItems := m.getVisibleItemCount()
				if m.cursor >= m.scrollOffset+visibleItems {
					m.scrollOffset = m.cursor - visibleItems + 1
				}
			}
		}
	}

	return m, nil
}

// getVisibleItemCount returns how many items can be displayed.
func (m ManageWorldsModel) getVisibleItemCount() int {
	// Estimate based on height: header ~6 lines, help bar ~2, each item ~4 lines
	available := m.height - 12
	itemsPerScreen := available / 4
	if itemsPerScreen < 1 {
		itemsPerScreen = 1
	}
	return itemsPerScreen
}

// GoBack returns true if the user should go back to main menu.
func (m ManageWorldsModel) GoBack() bool {
	return true // Always allow going back
}

// GetSelectedWorld returns the currently selected world, or nil if no selection.
func (m ManageWorldsModel) GetSelectedWorld() *world.World {
	if len(m.worlds) == 0 || m.cursor >= len(m.worlds) {
		return nil
	}
	return m.worlds[m.cursor]
}

// ViewContent renders the manage worlds screen content.
func (m ManageWorldsModel) ViewContent() string {
	contentWidth := m.width
	if contentWidth > maxWidth {
		contentWidth = maxWidth
	}

	var content strings.Builder

	// Header (matching create_world.go style)
	content.WriteString(m.renderHeader())
	content.WriteString("\n\n")

	// World list
	listContent := m.renderWorldList(contentWidth - 6)
	content.WriteString(listContent)

	// Help bar
	helpBar := m.renderHelpBar(contentWidth - 6)

	return content.String() + "\n" + helpBar
}

// renderHeader renders the ASCII art header similar to create_world.go
func (m ManageWorldsModel) renderHeader() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Background(cardBgColor).
		Bold(true)

	title := titleStyle.Render(manageWorldsTitle)
	subtitle := taglineStyle.Render("View and manage your Minecraft server worlds")

	// Calculate max width for consistent background
	maxWidth := lipgloss.Width(title)
	if w := lipgloss.Width(subtitle); w > maxWidth {
		maxWidth = w
	}

	lineStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Width(maxWidth).
		Align(lipgloss.Center)

	return lipgloss.JoinVertical(lipgloss.Center,
		lineStyle.Render(title),
		lineStyle.Render(subtitle),
	)
}

// renderWorldList renders the scrollable list of worlds.
func (m ManageWorldsModel) renderWorldList(width int) string {
	var listItems strings.Builder

	// Title
	titleLine := menuTitleStyle.Render("  Available Worlds")
	listItems.WriteString(titleLine)
	listItems.WriteString("\n")
	listItems.WriteString(lipgloss.NewStyle().Background(cardBgColor).Foreground(lipgloss.Color("#3b4261")).Render(strings.Repeat("─", width-6)))
	listItems.WriteString("\n\n")

	// Handle error state
	if m.errMsg != "" {
		errorStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(errorColor).
			Padding(1, 2)
		listItems.WriteString(errorStyle.Render("⚠️  " + m.errMsg))
		return menuBoxStyle.Width(width).Render(listItems.String())
	}

	// Handle empty state
	if len(m.worlds) == 0 {
		emptyStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(dimTextColor).
			Italic(true).
			Padding(1, 2)
		listItems.WriteString(emptyStyle.Render("No worlds found. Create your first world from the main menu!"))
		return menuBoxStyle.Width(width).Render(listItems.String())
	}

	// Render visible worlds
	visibleCount := m.getVisibleItemCount()
	endIndex := m.scrollOffset + visibleCount
	if endIndex > len(m.worlds) {
		endIndex = len(m.worlds)
	}

	for i := m.scrollOffset; i < endIndex; i++ {
		w := m.worlds[i]
		isSelected := i == m.cursor
		listItems.WriteString(m.renderWorldItem(i, w, isSelected, width-6))
		if i < endIndex-1 {
			listItems.WriteString("\n\n")
		}
	}

	// Scroll indicator
	if len(m.worlds) > visibleCount {
		listItems.WriteString("\n\n")
		scrollInfo := fmt.Sprintf("Showing %d-%d of %d worlds", m.scrollOffset+1, endIndex, len(m.worlds))
		scrollStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(dimTextColor).
			Italic(true)
		listItems.WriteString(scrollStyle.Render("  " + scrollInfo))
	}

	return menuBoxStyle.Width(width).Render(listItems.String())
}

// renderWorldItem renders a single world item in the list.
func (m ManageWorldsModel) renderWorldItem(index int, w *world.World, selected bool, _ int) string {
	var line strings.Builder

	number := fmt.Sprintf("%d", index+1)

	// Get display values
	name := w.Name
	if name == "" {
		name = "Unnamed World"
	}

	description := w.Description
	if description == "" {
		description = "No description"
	}
	// Truncate long descriptions
	if len(description) > 40 {
		description = description[:37] + "..."
	}

	serverType := strings.Title(w.ServerType)
	if serverType == "" {
		serverType = "Unknown"
	}

	mcVersion := w.MinecraftVersion
	if mcVersion == "" {
		mcVersion = "?"
	}

	hostPort := fmt.Sprintf("localhost:%d", w.Port)
	if m.cfg != nil && m.cfg.DNS.Cloudflare != nil && m.cfg.DNS.Cloudflare.BaseDomain != "" {
		hostPort = fmt.Sprintf("%s:%d", m.cfg.DNS.Cloudflare.BaseDomain, w.Port)
	}

	if selected {
		// Selected item with indicator
		indicator := indicatorStyle.Render("╭▸ ")
		numberStr := indicatorStyle.Render(number + ".")
		icon := selectedIconStyle.Render(" 🎮 ")
		title := selectedMenuItemStyle.Render(name)

		line.WriteString(indicator)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
		line.WriteString("\n")

		// Details line
		detailStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(lipgloss.Color("#9CA3AF"))

		labelStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(lipgloss.Color("#6B7280"))

		details := indicatorStyle.Render("│     ") +
			labelStyle.Render("Type: ") + detailStyle.Render(serverType) +
			labelStyle.Render("  MC: ") + detailStyle.Render(mcVersion) +
			labelStyle.Render("  Host: ") + detailStyle.Render(hostPort)
		line.WriteString(details)
		line.WriteString("\n")

		// Description line
		descLine := indicatorStyle.Render("╰──────▸") +
			descriptionStyle.Render(" "+description)
		line.WriteString(descLine)
	} else {
		// Unselected item
		space := lipgloss.NewStyle().Background(cardBgColor).Render("   ")
		numberStr := menuItemStyle.Render(number + ".")
		icon := dimIconStyle.Render(" 🎮 ")
		title := menuItemStyle.Render(name)

		infoStyle := lipgloss.NewStyle().
			Background(cardBgColor).
			Foreground(lipgloss.Color("#4a4a5a"))
		info := infoStyle.Render(fmt.Sprintf(" [%s %s]", serverType, mcVersion))

		line.WriteString(space)
		line.WriteString(numberStr)
		line.WriteString(icon)
		line.WriteString(title)
		line.WriteString(info)
	}

	return line.String()
}

// renderHelpBar renders the help bar at the bottom.
func (m ManageWorldsModel) renderHelpBar(width int) string {
	helpItems := []struct {
		key  string
		desc string
	}{
		{"↑/↓", "Navigate"},
		{"Enter", "Select"},
		{"Esc", "Back"},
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
