package world_management

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neuronexul/mcworker/internal/tui/styles"
)

// SidebarItem represents a menu item in the sidebar
type SidebarItem struct {
	Icon  string
	Label string
	Key   string // Keyboard shortcut display
}

// SidebarModel handles the sidebar navigation
type SidebarModel struct {
	items        []SidebarItem
	cursor       int
	selected     int
	scrollOffset int
	width        int
	height       int
	focused      bool
}

// NewSidebarModel creates a new sidebar model with default items
func NewSidebarModel() SidebarModel {
	return SidebarModel{
		items: []SidebarItem{
			{Icon: "💻", Label: "Console", Key: "F1"},
			{Icon: "👥", Label: "Players", Key: "F2"},
			{Icon: "🧩", Label: "Mods / Plugins", Key: "F3"},
			{Icon: "📁", Label: "Files", Key: "F4"},
			{Icon: "💾", Label: "Backup", Key: "F5"},
			{Icon: "⚙️", Label: "Settings", Key: "F6"},
		},
		cursor:  0,
		focused: true,
	}
}

// Init initializes the sidebar
func (m SidebarModel) Init() tea.Cmd {
	return nil
}

// Update handles sidebar input
func (m SidebarModel) Update(msg tea.Msg) (SidebarModel, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.MouseMsg:
		switch msg.Action {
		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if m.cursor > 0 {
					m.cursor--
				}

			case tea.MouseButtonWheelDown:
				if m.cursor < len(m.items)-1 {
					m.cursor++
				}

			case tea.MouseButtonLeft:
				m.handleEnter()
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		// case "up", "k":
		// 	if m.cursor > 0 {
		// 		m.cursor--
		// 	}
		// case "down", "j":
		// 	if m.cursor < len(m.items)-1 {
		// 		m.cursor++
		// 	}
		case "f1":
			m.cursor = 0
			m.handleEnter()
		case "f2":
			m.cursor = 1
			m.handleEnter()
		case "f3":
			m.cursor = 2
			m.handleEnter()
		case "f4":
			m.cursor = 3
			m.handleEnter()
		case "f5":
			m.cursor = 4
			m.handleEnter()
		case "f6":
			m.cursor = 5
			m.handleEnter()
		case "enter":
			m.handleEnter()
		}
	}
	return m, nil
}

// handleEnter handles the enter key press
func (m *SidebarModel) handleEnter() {
	m.selected = m.cursor
}

// SetSize sets the sidebar dimensions
func (m *SidebarModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets the focus state
func (m *SidebarModel) SetFocused(focused bool) {
	m.focused = focused
}

func (m SidebarModel) GetSelected() int {
	return m.selected
}

// SetSelected sets the selected item
func (m *SidebarModel) SetSelected(index int) {
	if index >= 0 && index < len(m.items) {
		m.selected = index
		m.cursor = index
	}
}

// GetCursor returns the current cursor position
func (m SidebarModel) GetCursor() int {
	return m.cursor
}

// View renders the sidebar
func (m SidebarModel) View() string {
	var lines []string

	// Title
	title := "MC Worker"
	titleRendered := sidebarTitleStyle.Width(m.width - 4).Render(title)
	lines = append(lines, titleRendered)
	lines = append(lines, "") // spacing

	// Menu items
	for i, item := range m.items {
		var line string
		if i == m.cursor {
			indicator := sidebarSelectedIndicator.Render("▶ ")
			icon := sidebarSelectedStyle.Render(item.Icon + " ")
			label := sidebarSelectedStyle.Render(item.Label) + sidebarSelectedStyle.Foreground(secondaryColor).Render(" "+item.Key)
			line = indicator + icon + label
		} else {
			space := lipgloss.NewStyle().Background(cardBgColor).Render("  ")
			icon := sidebarItemStyle.Render(item.Icon + " ")
			label := sidebarItemStyle.Render(item.Label) + sidebarItemStyle.Foreground(secondaryColor).Render(" "+item.Key)
			line = space + icon + label
		}
		lines = append(lines, line)
	}

	// Calculate space needed for help box
	helpBoxLines := 5
	menuContentLines := len(lines)
	spacerLines := m.height - menuContentLines - helpBoxLines

	// Add spacer
	if spacerLines > 0 {
		for i := 0; i < spacerLines; i++ {
			lines = append(lines, "")
		}
	}

	// Help box
	helpLines := m.renderHelpBox(m.focused)
	lines = append(lines, helpLines...)

	content := strings.Join(lines, "\n")

	// Apply border based on focus
	style := sidebarBorderStyle.Width(m.width).Height(m.height)
	if m.focused {
		style = style.BorderForeground(primaryColor)
	}

	return style.Render(content)
}

// renderHelpBox renders context-sensitive help
func (m SidebarModel) renderHelpBox(focused bool) []string {
	keyStyle := lipgloss.NewStyle().Foreground(primaryColor).Background(cardBgColor)
	itemStyle := lipgloss.NewStyle().Background(cardBgColor).Foreground(dimTextColor)

	lines := []string{
		keyStyle.Render("Tab") + itemStyle.Render(" to switch"),
		keyStyle.Render("F*") + itemStyle.Render(" to navigate"),
		keyStyle.Render("Esc") + itemStyle.Render(" to go back"),
	}

	helpText := strings.Join(lines, "\n")

	// rendered := boxStyle.Render(helpText)

	rendered := styles.CustomTopBorder(m.width-4, borderColor, " Help ", helpText)
	if focused {
		rendered = styles.CustomTopBorder(m.width-4, primaryColor, " Help ", helpText)
	}

	return strings.Split(rendered, "\n")
}
