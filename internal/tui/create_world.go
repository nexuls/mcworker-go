package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mineworker-go/internal/domain/server"
	_ "github.com/neuronexul/mineworker-go/internal/servers" // Register all servers
)

const title = `
 ▄▀▀ █▀▄ ██▀ ▄▀▄ ▀█▀ ██▀   █▄ █ ██▀ █   █   █   █ ▄▀▄ █▀▄ █   █▀▄
 ▀▄▄ █▀▄ █▄▄ █▀█  █  █▄▄   █ ▀█ █▄▄ ▀▄▀▄▀   ▀▄▀▄▀ ▀▄▀ █▀▄ █▄▄ █▄▀`

// Form step constants
type formStep int

const (
	stepBasicInfo formStep = iota
	stepNetwork
	stepServer
	stepGameSettings
	stepReview
)

// Field focus constants
type fieldFocus int

const (
	focusName fieldFocus = iota
	focusDescription
	focusPort
	focusDNS
	focusMinRAM
	focusMaxRAM
	focusServerType
	focusMCVersion
	focusOnlineMode
	focusDifficulty
	focusGamemode
	focusPVP
	focusAllowFlight
)

// Messages for async operations
type versionsLoadedMsg struct {
	serverType string
	versions   []server.VersionInfo
	err        error
}

// CreateWorldModel is the Bubble Tea model for the Create World form
type CreateWorldModel struct {
	// Form inputs
	nameInput        textinput.Model
	descriptionInput textinput.Model
	portInput        textinput.Model
	dnsInput         textinput.Model
	minRAMInput      textinput.Model
	maxRAMInput      textinput.Model

	// Selection fields
	serverTypes     []server.ServerInfo
	serverTypeIndex int
	versions        []server.VersionInfo
	versionIndex    int
	onlineMode      bool
	showSnapshots   bool

	// Game settings
	difficulties       []string
	difficultyIndex    int
	gamemodes          []string
	gamemodeIndex      int
	pvpEnabled         bool
	allowFlightEnabled bool

	// UI State
	currentStep  formStep
	currentFocus fieldFocus
	width        int
	height       int
	loading      bool
	spinner      spinner.Model
	errMsg       string

	// Cache for versions per server type
	versionCache map[string][]server.VersionInfo
}

// NewCreateWorldModel creates a new CreateWorldModel
func NewCreateWorldModel() CreateWorldModel {
	// Common input style - use card background for consistency
	inputStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Background(cardBgColor)

	placeholderStyle := lipgloss.NewStyle().
		Foreground(dimTextColor).
		Background(cardBgColor)

	cursorStyle := lipgloss.NewStyle().
		Foreground(secondaryColor)

	promptStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Background(cardBgColor)

	// Name input
	nameInput := textinput.New()
	nameInput.Placeholder = "my-survival-world"
	nameInput.CharLimit = 32
	nameInput.Width = 40
	nameInput.TextStyle = inputStyle
	nameInput.PlaceholderStyle = placeholderStyle
	nameInput.Cursor.Style = cursorStyle
	nameInput.PromptStyle = promptStyle
	nameInput.Focus()

	// Description input
	descInput := textinput.New()
	descInput.Placeholder = "A friendly survival server"
	descInput.CharLimit = 100
	descInput.Width = 50
	descInput.TextStyle = inputStyle
	descInput.PlaceholderStyle = placeholderStyle
	descInput.Cursor.Style = cursorStyle
	descInput.PromptStyle = promptStyle

	// Port input
	portInput := textinput.New()
	portInput.Placeholder = "25565"
	portInput.SetValue("25565")
	portInput.CharLimit = 5
	portInput.Width = 10
	portInput.TextStyle = inputStyle
	portInput.PlaceholderStyle = placeholderStyle
	portInput.Cursor.Style = cursorStyle
	portInput.PromptStyle = promptStyle

	// DNS input
	dnsInput := textinput.New()
	dnsInput.Placeholder = "mc.example.com (optional)"
	dnsInput.CharLimit = 64
	dnsInput.Width = 40
	dnsInput.TextStyle = inputStyle
	dnsInput.PlaceholderStyle = placeholderStyle
	dnsInput.Cursor.Style = cursorStyle
	dnsInput.PromptStyle = promptStyle

	// Min RAM input
	minRAMInput := textinput.New()
	minRAMInput.Placeholder = "2G"
	minRAMInput.SetValue("2G")
	minRAMInput.CharLimit = 5
	minRAMInput.Width = 8
	minRAMInput.TextStyle = inputStyle
	minRAMInput.PlaceholderStyle = placeholderStyle
	minRAMInput.Cursor.Style = cursorStyle
	minRAMInput.PromptStyle = promptStyle

	// Max RAM input
	maxRAMInput := textinput.New()
	maxRAMInput.Placeholder = "4G"
	maxRAMInput.SetValue("4G")
	maxRAMInput.CharLimit = 5
	maxRAMInput.Width = 8
	maxRAMInput.TextStyle = inputStyle
	maxRAMInput.PlaceholderStyle = placeholderStyle
	maxRAMInput.Cursor.Style = cursorStyle
	maxRAMInput.PromptStyle = promptStyle

	// Spinner for loading
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(primaryColor).Background(cardBgColor)

	return CreateWorldModel{
		nameInput:          nameInput,
		descriptionInput:   descInput,
		portInput:          portInput,
		dnsInput:           dnsInput,
		minRAMInput:        minRAMInput,
		maxRAMInput:        maxRAMInput,
		serverTypes:        server.ListInfo(),
		serverTypeIndex:    0,
		versionIndex:       0,
		onlineMode:         true,
		showSnapshots:      false,
		difficulties:       []string{"peaceful", "easy", "normal", "hard"},
		difficultyIndex:    2, // Default to "normal"
		gamemodes:          []string{"survival", "creative", "adventure", "spectator"},
		gamemodeIndex:      0, // Default to "survival"
		pvpEnabled:         true,
		allowFlightEnabled: false,
		currentStep:        stepBasicInfo,
		currentFocus:       focusName,
		width:              80,
		height:             24,
		spinner:            sp,
		versionCache:       make(map[string][]server.VersionInfo),
	}
}

func (m CreateWorldModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.spinner.Tick,
		m.loadVersions(),
	)
}

// loadVersions fetches versions for the currently selected server type
func (m CreateWorldModel) loadVersions() tea.Cmd {
	if len(m.serverTypes) == 0 {
		return nil
	}

	serverType := m.serverTypes[m.serverTypeIndex].Name

	// Check cache first
	if versions, ok := m.versionCache[serverType]; ok {
		return func() tea.Msg {
			return versionsLoadedMsg{serverType: serverType, versions: versions}
		}
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		srv := server.Get(serverType)
		if srv == nil {
			return versionsLoadedMsg{serverType: serverType, err: fmt.Errorf("server type not found")}
		}

		versions, err := srv.FetchVersions(ctx)
		if err != nil {
			return versionsLoadedMsg{serverType: serverType, err: err}
		}

		return versionsLoadedMsg{serverType: serverType, versions: versions}
	}
}

func (m CreateWorldModel) Update(msg tea.Msg) (CreateWorldModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case versionsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = fmt.Sprintf("Failed to load versions: %v", msg.err)
		} else {
			m.versions = msg.versions
			m.versionCache[msg.serverType] = msg.versions
			m.versionIndex = 0
			m.errMsg = ""
		}

	case tea.KeyMsg:
		// Clear error on any key
		m.errMsg = ""

		// Check if we're on a text input field
		isTextInputFocused := m.currentFocus == focusName ||
			m.currentFocus == focusDescription ||
			m.currentFocus == focusPort ||
			m.currentFocus == focusDNS ||
			m.currentFocus == focusMinRAM ||
			m.currentFocus == focusMaxRAM

		switch msg.String() {
		case "tab":
			m.nextField()
		case "shift+tab":
			m.prevField()
		case "enter":
			if m.currentStep == stepReview {
				// Would submit the form - for now just return
				return m, nil
			}
			m.nextStep()
			cmds = append(cmds, m.onStepChange())
		case "left":
			if !isTextInputFocused {
				if cmd := m.handleLeftRight(-1); cmd != nil {
					cmds = append(cmds, cmd)
				}
			} else {
				cmds = append(cmds, m.updateFocusedInput(msg))
			}
		case "right":
			if !isTextInputFocused {
				if cmd := m.handleLeftRight(1); cmd != nil {
					cmds = append(cmds, cmd)
				}
			} else {
				cmds = append(cmds, m.updateFocusedInput(msg))
			}
		case "up":
			m.prevField()
		case "down":
			m.nextField()
		case " ":
			// Toggle for boolean fields, otherwise pass to text input
			switch m.currentFocus {
			case focusOnlineMode:
				m.onlineMode = !m.onlineMode
			case focusPVP:
				m.pvpEnabled = !m.pvpEnabled
			case focusAllowFlight:
				m.allowFlightEnabled = !m.allowFlightEnabled
			default:
				if isTextInputFocused {
					cmds = append(cmds, m.updateFocusedInput(msg))
				}
			}
		default:
			// Update focused text input
			cmds = append(cmds, m.updateFocusedInput(msg))
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *CreateWorldModel) updateFocusedInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.currentFocus {
	case focusName:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case focusDescription:
		m.descriptionInput, cmd = m.descriptionInput.Update(msg)
	case focusPort:
		m.portInput, cmd = m.portInput.Update(msg)
	case focusDNS:
		m.dnsInput, cmd = m.dnsInput.Update(msg)
	case focusMinRAM:
		m.minRAMInput, cmd = m.minRAMInput.Update(msg)
	case focusMaxRAM:
		m.maxRAMInput, cmd = m.maxRAMInput.Update(msg)
	}
	return cmd
}

func (m *CreateWorldModel) handleLeftRight(delta int) tea.Cmd {
	switch m.currentFocus {
	case focusServerType:
		m.serverTypeIndex += delta
		if m.serverTypeIndex < 0 {
			m.serverTypeIndex = len(m.serverTypes) - 1
		} else if m.serverTypeIndex >= len(m.serverTypes) {
			m.serverTypeIndex = 0
		}
		// Load versions for new server type
		m.loading = true
		m.versions = nil
		m.versionIndex = 0
		return m.loadVersions()
	case focusMCVersion:
		filteredVersions := m.getFilteredVersions()
		if len(filteredVersions) > 0 {
			m.versionIndex += delta
			if m.versionIndex < 0 {
				m.versionIndex = len(filteredVersions) - 1
			} else if m.versionIndex >= len(filteredVersions) {
				m.versionIndex = 0
			}
		}
	case focusDifficulty:
		m.difficultyIndex += delta
		if m.difficultyIndex < 0 {
			m.difficultyIndex = len(m.difficulties) - 1
		} else if m.difficultyIndex >= len(m.difficulties) {
			m.difficultyIndex = 0
		}
	case focusGamemode:
		m.gamemodeIndex += delta
		if m.gamemodeIndex < 0 {
			m.gamemodeIndex = len(m.gamemodes) - 1
		} else if m.gamemodeIndex >= len(m.gamemodes) {
			m.gamemodeIndex = 0
		}
	case focusOnlineMode:
		m.onlineMode = !m.onlineMode
	case focusPVP:
		m.pvpEnabled = !m.pvpEnabled
	case focusAllowFlight:
		m.allowFlightEnabled = !m.allowFlightEnabled
	}
	return nil
}

func (m *CreateWorldModel) nextField() {
	m.blurAllInputs()

	switch m.currentStep {
	case stepBasicInfo:
		switch m.currentFocus {
		case focusName:
			m.currentFocus = focusDescription
			m.descriptionInput.Focus()
		case focusDescription:
			m.currentFocus = focusName
			m.nameInput.Focus()
		}
	case stepNetwork:
		switch m.currentFocus {
		case focusPort:
			m.currentFocus = focusDNS
			m.dnsInput.Focus()
		case focusDNS:
			m.currentFocus = focusMinRAM
			m.minRAMInput.Focus()
		case focusMinRAM:
			m.currentFocus = focusMaxRAM
			m.maxRAMInput.Focus()
		case focusMaxRAM:
			m.currentFocus = focusPort
			m.portInput.Focus()
		}
	case stepServer:
		switch m.currentFocus {
		case focusServerType:
			m.currentFocus = focusMCVersion
		case focusMCVersion:
			m.currentFocus = focusServerType
		}
	case stepGameSettings:
		switch m.currentFocus {
		case focusDifficulty:
			m.currentFocus = focusGamemode
		case focusGamemode:
			m.currentFocus = focusPVP
		case focusPVP:
			m.currentFocus = focusAllowFlight
		case focusAllowFlight:
			m.currentFocus = focusOnlineMode
		case focusOnlineMode:
			m.currentFocus = focusDifficulty
		}
	}
}

func (m *CreateWorldModel) prevField() {
	m.blurAllInputs()

	switch m.currentStep {
	case stepBasicInfo:
		switch m.currentFocus {
		case focusDescription:
			m.currentFocus = focusName
			m.nameInput.Focus()
		case focusName:
			m.currentFocus = focusDescription
			m.descriptionInput.Focus()
		}
	case stepNetwork:
		switch m.currentFocus {
		case focusDNS:
			m.currentFocus = focusPort
			m.portInput.Focus()
		case focusPort:
			m.currentFocus = focusMaxRAM
			m.maxRAMInput.Focus()
		case focusMaxRAM:
			m.currentFocus = focusMinRAM
			m.minRAMInput.Focus()
		case focusMinRAM:
			m.currentFocus = focusDNS
			m.dnsInput.Focus()
		}
	case stepServer:
		switch m.currentFocus {
		case focusMCVersion:
			m.currentFocus = focusServerType
		case focusServerType:
			m.currentFocus = focusMCVersion
		}
	case stepGameSettings:
		switch m.currentFocus {
		case focusDifficulty:
			m.currentFocus = focusOnlineMode
		case focusGamemode:
			m.currentFocus = focusDifficulty
		case focusPVP:
			m.currentFocus = focusGamemode
		case focusAllowFlight:
			m.currentFocus = focusPVP
		case focusOnlineMode:
			m.currentFocus = focusAllowFlight
		}
	}
}

func (m *CreateWorldModel) blurAllInputs() {
	m.nameInput.Blur()
	m.descriptionInput.Blur()
	m.portInput.Blur()
	m.dnsInput.Blur()
	m.minRAMInput.Blur()
	m.maxRAMInput.Blur()
}

func (m *CreateWorldModel) nextStep() {
	if m.currentStep < stepReview {
		m.currentStep++
		m.setInitialFocusForStep()
	}
}

func (m *CreateWorldModel) prevStep() {
	if m.currentStep > stepBasicInfo {
		m.currentStep--
		m.setInitialFocusForStep()
	}
}

func (m *CreateWorldModel) setInitialFocusForStep() {
	m.blurAllInputs()
	switch m.currentStep {
	case stepBasicInfo:
		m.currentFocus = focusName
		m.nameInput.Focus()
	case stepNetwork:
		m.currentFocus = focusPort
		m.portInput.Focus()
	case stepServer:
		m.currentFocus = focusServerType
	case stepGameSettings:
		m.currentFocus = focusDifficulty
	case stepReview:
		m.currentFocus = -1
	}
}

func (m CreateWorldModel) onStepChange() tea.Cmd {
	if m.currentStep == stepServer {
		// Load versions when entering server step
		m.loading = true
		return m.loadVersions()
	}
	return nil
}

func (m CreateWorldModel) getFilteredVersions() []server.VersionInfo {
	if m.showSnapshots {
		return m.versions
	}
	var releases []server.VersionInfo
	for _, v := range m.versions {
		if v.Type == "release" {
			releases = append(releases, v)
		}
	}
	return releases
}

func (m CreateWorldModel) View() string {
	return m.ViewContent()
}

// ViewContent returns the form content without full-screen wrapping
func (m CreateWorldModel) ViewContent() string {
	contentWidth := m.width
	if contentWidth > maxWidth {
		contentWidth = maxWidth
	}

	var content strings.Builder

	// Header
	content.WriteString(m.renderHeader())
	content.WriteString("\n\n")

	// Step indicator
	content.WriteString(m.renderStepIndicator())
	content.WriteString("\n\n")

	// Form content based on current step
	content.WriteString(m.renderCurrentStep(contentWidth - 10))

	// Error message if any
	if m.errMsg != "" {
		content.WriteString("\n\n")
		content.WriteString(formErrorStyle.Render("⚠ " + m.errMsg))
	}

	// Navigation help
	content.WriteString("\n\n")
	content.WriteString(m.renderFormHelp())

	return content.String()
}

func (m CreateWorldModel) renderHeader() string {
	// Smaller ASCII art for Create World
	asciiTitle := title

	titleStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Background(cardBgColor).
		Bold(true)

	title := titleStyle.Render(asciiTitle)
	subtitle := taglineStyle.Render("Configure your Minecraft server")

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

func (m CreateWorldModel) renderStepIndicator() string {
	steps := []string{"Basic", "Network", "Server", "Settings", "Review"}
	var parts []string

	for i, step := range steps {
		stepNum := fmt.Sprintf(" %d ", i+1)
		if formStep(i) == m.currentStep {
			// Active step
			numStyle := lipgloss.NewStyle().
				Background(secondaryColor).
				Foreground(textColor).
				Bold(true).
				Padding(0, 1)
			labelStyle := lipgloss.NewStyle().
				Foreground(secondaryColor).
				Bold(true).
				Background(cardBgColor)
			parts = append(parts, numStyle.Render(stepNum)+labelStyle.Render(" "+step))
		} else if formStep(i) < m.currentStep {
			// Completed step
			checkStyle := lipgloss.NewStyle().
				Foreground(secondaryColor).
				Background(cardBgColor).
				Bold(true)
			labelStyle := lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)
			parts = append(parts, checkStyle.Render(" ✓ ")+labelStyle.Render(" "+step))
		} else {
			// Future step
			numStyle := lipgloss.NewStyle().
				Foreground(dimTextColor).
				Background(cardBgColor)
			parts = append(parts, numStyle.Render(stepNum)+numStyle.Render(" "+step))
		}
	}

	sep := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  →  ")
	return lipgloss.JoinHorizontal(lipgloss.Center, strings.Join(parts, sep))
}

func (m CreateWorldModel) renderCurrentStep(width int) string {
	switch m.currentStep {
	case stepBasicInfo:
		return m.renderBasicInfoStep(width)
	case stepNetwork:
		return m.renderNetworkStep(width)
	case stepServer:
		return m.renderServerStep(width)
	case stepGameSettings:
		return m.renderGameSettingsStep(width)
	case stepReview:
		return m.renderReviewStep(width)
	default:
		return ""
	}
}

func (m CreateWorldModel) renderBasicInfoStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8 // Account for formBox padding

	// Name field
	sb.WriteString(m.renderField("World Name", m.nameInput.View(), m.currentFocus == focusName, "A unique identifier for your world", fieldWidth))
	sb.WriteString("\n\n")

	// Description field
	sb.WriteString(m.renderField("Description", m.descriptionInput.View(), m.currentFocus == focusDescription, "Brief description of your server", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m CreateWorldModel) renderNetworkStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8 // Account for formBox padding

	// Port field
	sb.WriteString(m.renderField("Server Port", m.portInput.View(), m.currentFocus == focusPort, "Default Minecraft port is 25565", fieldWidth))
	sb.WriteString("\n\n")

	// DNS field
	sb.WriteString(m.renderField("Custom DNS", m.dnsInput.View(), m.currentFocus == focusDNS, "Optional domain name for your server", fieldWidth))
	sb.WriteString("\n\n")

	// Min RAM field
	sb.WriteString(m.renderField("Min RAM", m.minRAMInput.View(), m.currentFocus == focusMinRAM, "Minimum memory (e.g., 2G or 512M)", fieldWidth))
	sb.WriteString("\n\n")

	// Max RAM field
	sb.WriteString(m.renderField("Max RAM", m.maxRAMInput.View(), m.currentFocus == focusMaxRAM, "Maximum memory (e.g., 4G or 8G)", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m CreateWorldModel) renderServerStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8 // Account for formBox padding

	// Server type selector
	serverTypeDisplay := m.renderServerTypeSelector(m.currentFocus == focusServerType)
	sb.WriteString(m.renderField("Server Type", serverTypeDisplay, m.currentFocus == focusServerType, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	// MC Version selector
	versionDisplay := m.renderVersionSelector()
	sb.WriteString(m.renderField("Minecraft Version", versionDisplay, m.currentFocus == focusMCVersion, "Use ←/→ to change", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m CreateWorldModel) renderServerTypeSelector(focused bool) string {
	if len(m.serverTypes) == 0 {
		return lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("No server types available")
	}

	st := m.serverTypes[m.serverTypeIndex]

	var parts []string
	if m.serverTypeIndex > 0 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render("◀ "))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	displayStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Background(cardBgColor).
		Padding(0, 2).
		Bold(true)
	parts = append(parts, displayStyle.Render(st.DisplayName))

	if m.serverTypeIndex < len(m.serverTypes)-1 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render(" ▶"))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	selector := lipgloss.JoinHorizontal(lipgloss.Center, parts...)

	// Show server description below
	descStyle := lipgloss.NewStyle().
		Foreground(dimTextColor).
		Background(cardBgColor).
		Italic(true).
		Width(70).
		BorderLeft(true).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(textColor).
		BorderBackground(cardBgColor).
		PaddingLeft(5)
	if focused {
		descStyle = descStyle.BorderForeground(secondaryColor)
	}
	desc := descStyle.Render(st.Description)

	return lipgloss.JoinVertical(lipgloss.Left, selector, desc)
}

func (m CreateWorldModel) renderVersionSelector() string {
	if m.loading {
		return m.spinner.View() + " Loading versions..."
	}

	filteredVersions := m.getFilteredVersions()
	if len(filteredVersions) == 0 {
		return lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("No versions available")
	}

	// Ensure index is in bounds
	idx := m.versionIndex
	if idx >= len(filteredVersions) {
		idx = len(filteredVersions) - 1
	}

	version := filteredVersions[idx]

	var parts []string
	if idx > 0 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render("◀ "))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	displayStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Background(cardBgColor).
		Padding(0, 2).
		Bold(true)
	parts = append(parts, displayStyle.Render(version.ID))

	if idx < len(filteredVersions)-1 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render(" ▶"))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	return lipgloss.JoinHorizontal(lipgloss.Center, parts...)
}

func (m CreateWorldModel) renderGameSettingsStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8 // Account for formBox padding

	// Difficulty selector
	difficultyDisplay := m.renderOptionSelector(m.difficulties, m.difficultyIndex)
	sb.WriteString(m.renderField("Difficulty", difficultyDisplay, m.currentFocus == focusDifficulty, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	// Gamemode selector
	gamemodeDisplay := m.renderOptionSelector(m.gamemodes, m.gamemodeIndex)
	sb.WriteString(m.renderField("Gamemode", gamemodeDisplay, m.currentFocus == focusGamemode, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	// PVP toggle
	pvpDisplay := m.renderToggle(m.pvpEnabled, "Enabled", "Disabled")
	sb.WriteString(m.renderField("PVP", pvpDisplay, m.currentFocus == focusPVP, "Use Space or ←/→ to toggle", fieldWidth))
	sb.WriteString("\n\n")

	// Allow Flight toggle
	allowFlightDisplay := m.renderToggle(m.allowFlightEnabled, "Enabled", "Disabled")
	sb.WriteString(m.renderField("Allow Flight", allowFlightDisplay, m.currentFocus == focusAllowFlight, "Use Space or ←/→ to toggle", fieldWidth))
	sb.WriteString("\n\n")

	// Online mode toggle
	onlineModeDisplay := m.renderToggle(m.onlineMode, "Online (Authenticate)", "Offline (Cracked)")
	sb.WriteString(m.renderField("Online Mode", onlineModeDisplay, m.currentFocus == focusOnlineMode, "Use Space or ←/→ to toggle", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

// renderOptionSelector renders a selector for string options (like difficulty, gamemode)
func (m CreateWorldModel) renderOptionSelector(options []string, currentIndex int) string {
	if len(options) == 0 {
		return lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("No options")
	}

	var parts []string
	if currentIndex > 0 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render("◀ "))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	displayStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Background(cardBgColor).
		Padding(0, 2).
		Bold(true)
	parts = append(parts, displayStyle.Render(strings.Title(options[currentIndex])))

	if currentIndex < len(options)-1 {
		parts = append(parts, lipgloss.NewStyle().Foreground(accentColor).Background(cardBgColor).Render(" ▶"))
	} else {
		parts = append(parts, lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  "))
	}

	return lipgloss.JoinHorizontal(lipgloss.Center, parts...)
}

func (m CreateWorldModel) renderToggle(value bool, onLabel, offLabel string) string {
	onStyle := lipgloss.NewStyle().Background(cardBgColor)
	offStyle := lipgloss.NewStyle().Background(cardBgColor)

	if value {
		onStyle = onStyle.Foreground(secondaryColor).Bold(true)
		offStyle = offStyle.Foreground(dimTextColor)
	} else {
		onStyle = onStyle.Foreground(dimTextColor)
		offStyle = offStyle.Foreground(warningColor).Bold(true)
	}

	sep := lipgloss.NewStyle().Foreground(dimTextColor).Background(cardBgColor).Render("  |  ")
	return onStyle.Render(onLabel) + sep + offStyle.Render(offLabel)
}

func (m CreateWorldModel) renderReviewStep(width int) string {
	var sb strings.Builder

	reviewStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(textColor)

	labelStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(dimTextColor).
		Width(15)

	valueStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(textColor).
		Bold(true)

	spaceStyle := lipgloss.NewStyle().
		Background(cardBgColor)

	row := func(label, value string) string {
		return reviewStyle.Render(labelStyle.Render(label+":") + spaceStyle.Render(" ") + valueStyle.Render(value))
	}

	boolToYesNo := func(b bool) string {
		if b {
			return "Yes"
		}
		return "No"
	}

	sb.WriteString(row("Name", m.nameInput.Value()))
	sb.WriteString("\n")
	sb.WriteString(row("Description", m.descriptionInput.Value()))
	sb.WriteString("\n")
	sb.WriteString(row("Port", m.portInput.Value()))
	sb.WriteString("\n")
	dns := m.dnsInput.Value()
	if dns == "" {
		dns = "(none)"
	}
	sb.WriteString(row("DNS", dns))
	sb.WriteString("\n")
	sb.WriteString(row("Memory", m.minRAMInput.Value()+" - "+m.maxRAMInput.Value()))
	sb.WriteString("\n")
	if len(m.serverTypes) > 0 {
		sb.WriteString(row("Server Type", m.serverTypes[m.serverTypeIndex].DisplayName))
	}
	sb.WriteString("\n")
	filteredVersions := m.getFilteredVersions()
	if len(filteredVersions) > 0 && m.versionIndex < len(filteredVersions) {
		sb.WriteString(row("MC Version", filteredVersions[m.versionIndex].ID))
	}
	sb.WriteString("\n")

	// Game settings
	if len(m.difficulties) > 0 {
		sb.WriteString(row("Difficulty", strings.Title(m.difficulties[m.difficultyIndex])))
		sb.WriteString("\n")
	}
	if len(m.gamemodes) > 0 {
		sb.WriteString(row("Gamemode", strings.Title(m.gamemodes[m.gamemodeIndex])))
		sb.WriteString("\n")
	}
	sb.WriteString(row("PVP", boolToYesNo(m.pvpEnabled)))
	sb.WriteString("\n")
	sb.WriteString(row("Allow Flight", boolToYesNo(m.allowFlightEnabled)))
	sb.WriteString("\n")
	sb.WriteString(row("Online Mode", boolToYesNo(m.onlineMode)))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m CreateWorldModel) renderField(label, input string, focused bool, hint string, width int) string {
	labelStyle := formLabelStyle
	fieldIndicatorStyle := indicatorStyle.Foreground(textColor).Bold(true)

	if focused {
		labelStyle = labelStyle.Foreground(secondaryColor).Bold(true)
		fieldIndicatorStyle = indicatorStyle.Foreground(secondaryColor).Bold(true)
	}

	hintStyle := lipgloss.NewStyle().
		Foreground(dimTextColor).
		Background(cardBgColor).
		Italic(true)

	labelLine := fieldIndicatorStyle.Render("╭▸ ") + labelStyle.Render(label)
	inputLine := fieldIndicatorStyle.Render("│  ") + input
	hintLine := fieldIndicatorStyle.Render("╰───▸ ") + hintStyle.Render(hint)

	// Use a style that fills the background for the full available width
	lineStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Width(width)

	return lipgloss.JoinVertical(lipgloss.Left,
		lineStyle.Render(labelLine),
		lineStyle.Render(inputLine),
		lineStyle.Render(hintLine),
	)
}

func (m CreateWorldModel) renderFormHelp() string {
	var items []string

	switch m.currentStep {
	case stepBasicInfo, stepNetwork:
		items = []string{
			helpKeyStyle.Render("Tab") + helpDescStyle.Render(" Next field"),
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Next step"),
		}
	case stepServer, stepGameSettings:
		items = []string{
			helpKeyStyle.Render("←/→") + helpDescStyle.Render(" Change value"),
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Next step"),
		}
	case stepReview:
		items = []string{
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Create World"),
		}
	}

	items = append(items, helpKeyStyle.Render("Esc")+helpDescStyle.Render(" Back"))

	return helpBarStyle.Render(strings.Join(items, helpDescStyle.Render("    ")))
}

// GetWorldConfig returns the current form values as a configuration
func (m CreateWorldModel) GetWorldConfig() map[string]interface{} {
	config := map[string]interface{}{
		"name":        m.nameInput.Value(),
		"description": m.descriptionInput.Value(),
		"port":        m.portInput.Value(),
		"dns":         m.dnsInput.Value(),
		"onlineMode":  m.onlineMode,
		"pvp":         m.pvpEnabled,
		"allowFlight": m.allowFlightEnabled,
		"minRAM":      m.minRAMInput.Value(),
		"maxRAM":      m.maxRAMInput.Value(),
	}

	if len(m.serverTypes) > 0 {
		config["serverType"] = m.serverTypes[m.serverTypeIndex].Name
	}

	filteredVersions := m.getFilteredVersions()
	if len(filteredVersions) > 0 && m.versionIndex < len(filteredVersions) {
		config["mcVersion"] = filteredVersions[m.versionIndex].ID
	}

	// Game settings
	if len(m.difficulties) > 0 && m.difficultyIndex < len(m.difficulties) {
		config["difficulty"] = m.difficulties[m.difficultyIndex]
	}
	if len(m.gamemodes) > 0 && m.gamemodeIndex < len(m.gamemodes) {
		config["gamemode"] = m.gamemodes[m.gamemodeIndex]
	}

	return config
}

// ShouldGoBack returns true if user pressed Escape on first step
func (m CreateWorldModel) ShouldGoBack() bool {
	return m.currentStep == stepBasicInfo
}

// GoBack handles the back action
func (m *CreateWorldModel) GoBack() bool {
	if m.currentStep > stepBasicInfo {
		m.prevStep()
		return false // Don't exit form
	}
	return true // Exit form
}
