package world_management

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
)

// Player represents a Minecraft player
type Player struct {
	Username   string
	UUID       string
	IsOperator bool
	IsOnline   bool
	LastOnline string // e.g., "2d ago", "Online"
	Position   string // e.g., "Overworld(-2, 56, 105)"
	GameMode   string // e.g., "Survival", "Creative"
	Health     int    // 0-20 (10 hearts)
	Food       int    // 0-20 (10 drumsticks)
}

// CardPosition tracks card position for mouse interaction
type CardPosition struct {
	X           int
	Y           int
	Width       int
	Height      int
	PlayerIndex int
}

// PlayersModel handles the players screen
type PlayersModel struct {
	world *world.World
	cfg   *config.Config

	// Player data
	players []Player

	// UI components
	playersViewport viewport.Model

	// Selection state
	selectedCard  int
	cardPositions []CardPosition

	// Dimensions
	width  int
	height int

	// Focus state
	focusArea FocusArea
}

// Placeholder variable for player head ASCII art
// The user will replace this with their own creeper head ASCII
var playerHead = `
⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷
⣿⡟⠉⠉⠉⢻⣿⡟⠉⠉⠉⢻⣿
⣿⡇⠀⠀⠀⢸⣿⡇⠀⠀⠀⢸⣿
⣿⣇⣀⣀⣀⡸⠿⢇⣀⣀⣀⣸⣿
⣿⣿⣿⠉⠉⠁⠀⠈⠉⠉⣿⣿⣿
⣿⣿⣿⠀⠀⣶⣶⣶⠀⠀⣿⣿⣿
⢿⣿⣿⣶⣾⣿⣿⣿⣷⣶⣿⣿⡿`

// Dummy player data for development
func getDummyPlayers() []Player {
	return []Player{
		{
			Username:   "Code_Beast",
			UUID:       "2cd4c2ff-8938-39a4-9125-1ff9396b3137",
			IsOperator: true,
			IsOnline:   true,
			LastOnline: "Online",
			Position:   "Overworld(-2, 56, 105)",
			GameMode:   "Survival",
			Health:     20,
			Food:       20,
		},
		{
			Username:   "BeardStone",
			UUID:       "2cd4c2ff-8938-39a4-9125-1ff9396b3137",
			IsOperator: false,
			IsOnline:   false,
			LastOnline: "2d ago",
			Position:   "Overworld(-2, 56, 105)",
			GameMode:   "Survival",
			Health:     18,
			Food:       16,
		},
		{
			Username:   "DiamondMiner",
			UUID:       "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			IsOperator: false,
			IsOnline:   true,
			LastOnline: "Online",
			Position:   "Nether(100, 45, -200)",
			GameMode:   "Survival",
			Health:     14,
			Food:       10,
		},
		{
			Username:   "BuilderPro",
			UUID:       "11223344-5566-7788-99aa-bbccddeeff00",
			IsOperator: true,
			IsOnline:   true,
			LastOnline: "Online",
			Position:   "End(0, 64, 0)",
			GameMode:   "Creative",
			Health:     20,
			Food:       20,
		},
		{
			Username:   "RedstoneWiz",
			UUID:       "fedcba98-7654-3210-fedc-ba9876543210",
			IsOperator: false,
			IsOnline:   false,
			LastOnline: "1w ago",
			Position:   "Overworld(500, 70, -300)",
			GameMode:   "Survival",
			Health:     8,
			Food:       12,
		},
		{
			Username:   "ExplorerX",
			UUID:       "abcdef12-3456-7890-abcd-ef1234567890",
			IsOperator: false,
			IsOnline:   true,
			LastOnline: "Online",
			Position:   "Overworld(-1000, 63, 2000)",
			GameMode:   "Adventure",
			Health:     16,
			Food:       14,
		},
	}
}

// NewPlayersModel creates a new players model
func NewPlayersModel(w *world.World, cfg *config.Config) PlayersModel {
	// Create viewport for scrollable cards
	vp := viewport.New(80, 10)
	vp.Style = lipgloss.NewStyle().Background(cardBgColor)
	vp.MouseWheelEnabled = true

	return PlayersModel{
		world:           w,
		cfg:             cfg,
		players:         getDummyPlayers(),
		playersViewport: vp,
		selectedCard:    0,
		cardPositions:   make([]CardPosition, 0),
		focusArea:       FocusLogs, // Focus on cards by default
	}
}

// Init initializes the players model
func (m PlayersModel) Init() tea.Cmd {
	return nil
}

// Update handles players screen input
func (m PlayersModel) Update(msg tea.Msg) (PlayersModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height - 1
		m.updateDimensions()

	case tea.MouseMsg:
		sidebarX := sidebarWidth + 1
		headerY := 0

		switch msg.Action {
		case tea.MouseActionMotion:
			if msg.X > sidebarX && msg.Y > headerY {
				var cmd tea.Cmd
				m.playersViewport, cmd = m.playersViewport.Update(msg)
				cmds = append(cmds, cmd)
			}

		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonLeft:
				m.handleCardClick(msg)

			case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
				if msg.X > sidebarX && msg.Y > headerY {
					var cmd tea.Cmd
					m.playersViewport, cmd = m.playersViewport.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.selectNextCard()
			return m, nil

		case "shift+tab":
			m.selectPrevCard()
			return m, nil

		case "right", "l":
			if m.focusArea == FocusLogs {
				m.selectNextCard()
			}
			return m, nil

		case "left", "h":
			if m.focusArea == FocusLogs {
				m.selectPrevCard()
			}
			return m, nil

		case "down", "j":
			if m.focusArea == FocusLogs {
				m.selectCardBelow()
			}
			return m, nil

		case "up", "k":
			if m.focusArea == FocusLogs {
				m.selectCardAbove()
			}
			return m, nil

		case "ctrl+b":
			m.handleBan()
			return m, nil

		case "ctrl+k":
			m.handleKick()
			return m, nil

		case "ctrl+o":
			m.handleOpToggle()
			return m, nil
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *PlayersModel) selectNextCard() {
	if m.selectedCard < len(m.players)-1 {
		m.selectedCard++
		m.updateViewportContent()
	}
}

func (m *PlayersModel) selectPrevCard() {
	if m.selectedCard > 0 {
		m.selectedCard--
		m.updateViewportContent()
	}
}

func (m *PlayersModel) selectCardBelow() {
	cols := m.calculateColumns()
	nextCard := m.selectedCard + cols
	if nextCard < len(m.players) {
		m.selectedCard = nextCard
		m.updateViewportContent()
	}
}

func (m *PlayersModel) selectCardAbove() {
	cols := m.calculateColumns()
	nextCard := m.selectedCard - cols
	if nextCard >= 0 {
		m.selectedCard = nextCard
		m.updateViewportContent()
	}
}

func (m *PlayersModel) handleCardClick(msg tea.MouseMsg) {
	for _, pos := range m.cardPositions {
		if msg.X >= pos.X && msg.X <= pos.X+pos.Width &&
			msg.Y >= pos.Y && msg.Y <= pos.Y+pos.Height {
			m.selectedCard = pos.PlayerIndex
			m.focusArea = FocusLogs
			m.updateViewportContent()
			return
		}
	}
}

func (m *PlayersModel) handleBan() {
	if m.selectedCard >= 0 && m.selectedCard < len(m.players) {
		// Dummy action - would implement actual ban logic
		_ = m.players[m.selectedCard].Username
	}
}

func (m *PlayersModel) handleKick() {
	if m.selectedCard >= 0 && m.selectedCard < len(m.players) {
		// Dummy action - would implement actual kick logic
		_ = m.players[m.selectedCard].Username
	}
}

func (m *PlayersModel) handleOpToggle() {
	if m.selectedCard >= 0 && m.selectedCard < len(m.players) {
		// Toggle operator status
		m.players[m.selectedCard].IsOperator = !m.players[m.selectedCard].IsOperator
		m.updateViewportContent()
	}
}

func (m *PlayersModel) calculateColumns() int {
	contentWidth := m.width - sidebarWidth - 4
	cardWidth := 60 // Approximate card width
	cols := contentWidth / cardWidth
	if cols < 1 {
		cols = 1
	}
	return cols
}

func (m *PlayersModel) updateDimensions() {
	contentWidth := m.width - sidebarWidth - 4
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Available height = total height - header - status bar - gaps
	availableHeight := m.height - 2

	m.playersViewport.Width = contentWidth
	m.playersViewport.Height = availableHeight
	m.playersViewport.YPosition = 1

	m.updateViewportContent()
}

func (m *PlayersModel) updateViewportContent() {
	content := m.renderPlayerCards()
	m.playersViewport.SetContent(content)
}

// SetSize sets the players model dimensions
func (m *PlayersModel) SetSize(width, height int) {
	m.width = width
	m.height = height - 1
	m.updateDimensions()
}

// View renders the players screen
func (m *PlayersModel) View() string {
	return m.ViewMainContent()
}

// ViewMainContent renders just the main players area (without sidebar)
func (m *PlayersModel) ViewMainContent() string {
	contentWidth := m.width - sidebarWidth - 2
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Render main content area
	return m.renderMainContent(contentWidth)
}

func (m *PlayersModel) renderMainContent(width int) string {
	// Calculate heights
	cardsHeight := m.height - 2

	// Header with world info and buttons (reuse from dashboard pattern)
	// header := m.renderHeader(width)

	// Players cards viewport
	cards := m.renderCardsViewport(width, cardsHeight)

	// Stack vertically
	return lipgloss.JoinVertical(lipgloss.Left, cards)
}

func (m *PlayersModel) renderCardsViewport(width, height int) string {
	boxWidth := width - 2
	activeBorderColor := borderColor
	if m.focusArea == FocusLogs {
		activeBorderColor = primaryColor
	}

	// Update content
	m.updateViewportContent()

	// Check if scrollable
	isScrollable := m.playersViewport.TotalLineCount() > m.playersViewport.VisibleLineCount()

	// Create style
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
	style := lipgloss.NewStyle().
		Border(customBorder, false, true, !isScrollable, true).
		BorderForeground(activeBorderColor).
		BorderBackground(cardBgColor).
		Background(cardBgColor).
		Padding(0, 1).
		Width(boxWidth).
		Height(height)

	if len(m.players) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(dimTextColor).
			Background(cardBgColor).
			Italic(true).
			Render("No players found.")
		return m.buildTopBorder(boxWidth, activeBorderColor, " Players ") + "\n" +
			style.Render(placeholder)
	}

	rendered := m.buildTopBorder(boxWidth, activeBorderColor, " Players ") + "\n" +
		style.Render(m.playersViewport.View())

	// Add custom bottom border with scroll percentage
	if isScrollable {
		scrollPercent := int(m.playersViewport.ScrollPercent() * 100)
		bottomBorder := m.buildBottomBorder(boxWidth, activeBorderColor, scrollPercent)
		rendered = rendered + "\n" + bottomBorder
	}

	return rendered
}

func (m *PlayersModel) renderPlayerCards() string {
	if len(m.players) == 0 {
		return ""
	}

	cols := m.calculateColumns()
	contentWidth := m.width - sidebarWidth - 6
	cardWidth := (contentWidth / cols) - 2
	if cardWidth < 44 {
		cardWidth = 44
	}

	// Clear card positions
	m.cardPositions = make([]CardPosition, 0)

	var rows []string
	var currentRow []string

	for i, player := range m.players {
		card := m.renderPlayerCard(player, i, cardWidth)
		currentRow = append(currentRow, card)

		if len(currentRow) >= cols {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, currentRow...))
			currentRow = nil
		}
	}

	// Add remaining cards
	if len(currentRow) > 0 {
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, currentRow...))
	}

	return strings.Join(rows, "\n")
}

func (m *PlayersModel) renderPlayerCard(player Player, index int, width int) string {
	isSelected := index == m.selectedCard

	// Choose head color based on operator status
	var headStyle lipgloss.Style
	if player.IsOperator {
		headStyle = operatorHeadStyle
	} else {
		headStyle = regularHeadStyle
	}

	// Render player head
	headLines := strings.Split(playerHead, "\n")
	var renderedHead []string
	for _, line := range headLines {
		renderedHead = append(renderedHead, headStyle.Render(line))
	}

	// Player info
	var statusStr string
	if player.IsOnline {
		statusStr = playerOnlineStyle.Render("● Online")
	} else {
		statusStr = playerOfflineStyle.Render("● Last Online: " + player.LastOnline)
	}

	opLabel := ""
	if player.IsOperator {
		opLabel = operatorLabelStyle.Render(" OP")
	}

	nameAndStatus := playerNameStyle.Render(player.Username) + " " + statusStr + opLabel

	// UUID (truncated)
	uuid := player.UUID
	if len(uuid) > 28 {
		uuid = uuid[:28] + "..."
	}
	uuidLine := playerInfoLabelStyle.Render("UUID: ") + playerInfoValueStyle.Render(uuid)

	// Position (truncated)
	pos := player.Position
	if len(pos) > 24 {
		pos = pos[:24] + "..."
	}
	posLine := playerInfoLabelStyle.Render("Last Position: ") + playerInfoValueStyle.Render(pos)

	// GameMode
	gameModeLine := playerInfoLabelStyle.Render("GameMode: ") + playerInfoValueStyle.Render(player.GameMode)

	// Health bar (hearts)
	hearts := player.Health / 2
	halfHeart := player.Health % 2
	var healthStr string
	for i := 0; i < hearts; i++ {
		healthStr += "❤"
	}
	if halfHeart > 0 {
		healthStr += "♡"
	}
	for i := hearts + halfHeart; i < 10; i++ {
		healthStr += "♡"
	}
	healthLine := playerInfoLabelStyle.Render("Health: ") + healthHeartStyle.Render(healthStr)

	// Food bar
	foodFull := player.Food / 2
	foodHalf := player.Food % 2
	var foodStr string
	for i := 0; i < foodFull; i++ {
		foodStr += "🍗"
	}
	if foodHalf > 0 {
		foodStr += "🍖"
	}
	for i := foodFull + foodHalf; i < 10; i++ {
		foodStr += "○"
	}
	foodLine := playerInfoLabelStyle.Render("Food: ") + foodStyle.Render(foodStr)

	// Keyboard shortcuts (only on selected card)
	shortcutsLine := ""
	if isSelected {
		shortcutsLine = shortcutKeyStyle.Render("Ctrl+B") + shortcutDescStyle.Render(": Ban  ") +
			shortcutKeyStyle.Render("Ctrl+K") + shortcutDescStyle.Render(": Kick  ") +
			shortcutKeyStyle.Render("Ctrl+O") + shortcutDescStyle.Render(": OP/DeOP")
	}

	// Build info section
	infoLines := []string{
		nameAndStatus,
		uuidLine,
		posLine,
		gameModeLine,
		healthLine,
		foodLine,
		shortcutsLine,
	}

	// Combine head and info side by side
	headHeight := len(renderedHead)
	infoHeight := len(infoLines)
	maxHeight := headHeight
	if infoHeight > maxHeight {
		maxHeight = infoHeight
	}

	// Pad head and info to same height
	for len(renderedHead) < maxHeight {
		renderedHead = append(renderedHead, headStyle.Render(strings.Repeat(" ", 9)))
	}
	for len(infoLines) < maxHeight {
		infoLines = append(infoLines, "")
	}

	// Join head and info horizontally for each line
	var cardLines []string
	for i := 0; i < maxHeight; i++ {
		line := renderedHead[i] + "  " + infoLines[i]
		cardLines = append(cardLines, line)
	}

	cardContent := strings.Join(cardLines, "\n")

	// Apply card style
	var cardStyle lipgloss.Style
	if isSelected {
		cardStyle = playerCardSelectedStyle.Width(width)
	} else {
		cardStyle = playerCardStyle.Width(width)
	}

	return cardStyle.Render(cardContent)
}

// buildTopBorder creates a top border with title
func (m PlayersModel) buildTopBorder(width int, borderColorVal lipgloss.Color, title string) string {
	const topLeft = "╭"
	const topRight = "╮"
	const horizontal = "─"

	labelLen := len(title)
	innerWidth := width - 2
	if innerWidth < labelLen+4 {
		borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
		return borderStyle.Render(topLeft + strings.Repeat(horizontal, innerWidth) + topRight)
	}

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
func (m PlayersModel) buildBottomBorder(width int, borderColorVal lipgloss.Color, scrollPercent int) string {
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

	innerWidth := width - 2
	if innerWidth < labelLen+4 {
		borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
		return borderStyle.Render(bottomLeft + strings.Repeat(horizontal, innerWidth) + bottomRight)
	}

	rightPadding := 1
	leftBorderLen := innerWidth - labelLen - rightPadding + 2

	borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)
	labelStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(cardBgColor)

	leftPart := borderStyle.Render(bottomLeft + strings.Repeat(horizontal, leftBorderLen))
	labelPart := labelStyle.Render(scrollLabel)
	rightPart := borderStyle.Render(strings.Repeat(horizontal, rightPadding) + bottomRight)

	return leftPart + labelPart + rightPart
}
