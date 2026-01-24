package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/network"
	utils "github.com/neuronexul/mcworker/internal/utils"
)

const setupTitle = `
 ▄▀▀ ▀▄▀ ▄▀▀ ▀█▀ ██▀ █▄ ▄█   ▄▀▀ ██▀ ▀█▀ █ █ █▀▄
 ▄█▀  █  ▄█▀  █  █▄▄ █ ▀ █   ▄█▀ █▄▄  █  ▀▄█ █▀ `

// Setup step constants
type setupFormStep int

const (
	setupStepBase setupFormStep = iota
	setupStepDNS
	setupStepStorage
	setupStepSession
	setupStepReview
)

// Setup field focus constants
type setupFieldFocus int

const (
	// Base settings fields
	setupFocusWorldsDir setupFieldFocus = iota
	setupFocusJavaDir
	setupFocusJavaVendor
	setupFocusServerType
	setupFocusDefaultMinRAM
	setupFocusDefaultMaxRAM

	// DNS settings fields
	setupFocusDNSEnabled
	setupFocusCFAPIToken
	setupFocusCFZoneID
	setupFocusCFBaseDomain
	setupFocusCFRecordType
	setupFocusCFProxied

	// Storage settings fields
	setupFocusStorageProvider
	setupFocusLocalBackupDir
	setupFocusLocalMaxBackups
	setupFocusGDriveCredentials
	setupFocusGDriveFolderID
	setupFocusS3Bucket
	setupFocusS3Region
	setupFocusS3AccessKey
	setupFocusS3SecretKey
	setupFocusS3Endpoint
	setupFocusDropboxToken
	setupFocusDropboxPath

	// Session settings fields
	setupFocusSessionPrefix
)

// SystemSetupModel is the Bubble Tea model for the System Setup form
type SystemSetupModel struct {
	// Base settings inputs
	worldsDirInput     textinput.Model
	javaDirInput       textinput.Model
	defaultMinRAMInput textinput.Model
	defaultMaxRAMInput textinput.Model

	// Base settings selectors
	javaVendors     []string
	javaVendorIndex int
	serverTypes     []string
	serverTypeIndex int

	// DNS settings
	dnsEnabled        bool
	cfAPITokenInput   textinput.Model
	cfZoneIDInput     textinput.Model
	cfBaseDomainInput textinput.Model
	cfRecordTypes     []string
	cfRecordTypeIndex int
	cfProxied         bool

	// Storage settings
	storageProviders     []string
	storageProviderIndex int
	localBackupDirInput  textinput.Model
	localMaxBackupsInput textinput.Model
	gdriveCredInput      textinput.Model
	gdriveFolderIDInput  textinput.Model
	s3BucketInput        textinput.Model
	s3RegionInput        textinput.Model
	s3AccessKeyInput     textinput.Model
	s3SecretKeyInput     textinput.Model
	s3EndpointInput      textinput.Model
	dropboxTokenInput    textinput.Model
	dropboxPathInput     textinput.Model

	// Session settings
	sessionPrefixInput textinput.Model

	// UI State
	currentStep  setupFormStep
	currentFocus setupFieldFocus
	width        int
	height       int
	errMsg       string
	successMsg   string

	// Existing config
	existingConfig *config.Config
}

// NewSystemSetupModel creates a new SystemSetupModel
func NewSystemSetupModel() SystemSetupModel {
	// Common input style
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

	// Helper to create a styled text input
	createInput := func(placeholder string, charLimit, width int) textinput.Model {
		input := textinput.New()
		input.Placeholder = placeholder
		input.CharLimit = charLimit
		input.Width = width
		input.TextStyle = inputStyle
		input.PlaceholderStyle = placeholderStyle
		input.Cursor.Style = cursorStyle
		input.PromptStyle = promptStyle
		return input
	}

	// Load existing config
	paths, _ := utils.GetPaths()
	existingCfg, _ := config.Load(paths.ConfigFile)

	// Base settings inputs
	worldsDirInput := createInput("~/worlds", 100, 50)
	worldsDirInput.SetValue(existingCfg.Base.WorldsDir)
	worldsDirInput.Focus()

	javaDirInput := createInput("~/.mcworker/java", 100, 50)
	javaDirInput.SetValue(existingCfg.Base.JavaDir)

	defaultMinRAMInput := createInput("2G", 5, 8)
	defaultMinRAMInput.SetValue(existingCfg.Base.DefaultRAM.Min)

	defaultMaxRAMInput := createInput("4G", 5, 8)
	defaultMaxRAMInput.SetValue(existingCfg.Base.DefaultRAM.Max)

	// DNS settings inputs
	cfAPITokenInput := createInput("Your Cloudflare API Token", 100, 50)
	if existingCfg.DNS.Cloudflare != nil {
		cfAPITokenInput.SetValue(existingCfg.DNS.Cloudflare.APIToken)
	}
	cfAPITokenInput.EchoMode = textinput.EchoPassword

	cfZoneIDInput := createInput("Zone ID from Cloudflare", 50, 40)
	if existingCfg.DNS.Cloudflare != nil {
		cfZoneIDInput.SetValue(existingCfg.DNS.Cloudflare.ZoneID)
	}

	cfBaseDomainInput := createInput("example.com", 64, 40)
	if existingCfg.DNS.Cloudflare != nil {
		cfBaseDomainInput.SetValue(existingCfg.DNS.Cloudflare.BaseDomain)
	}

	// Storage settings inputs
	localBackupDirInput := createInput("~/.mcworker/backups", 100, 50)
	if existingCfg.Storage.Local != nil {
		localBackupDirInput.SetValue(existingCfg.Storage.Local.BackupDir)
	}

	localMaxBackupsInput := createInput("5", 3, 5)
	if existingCfg.Storage.Local != nil && existingCfg.Storage.Local.MaxBackups > 0 {
		localMaxBackupsInput.SetValue(fmt.Sprintf("%d", existingCfg.Storage.Local.MaxBackups))
	}

	gdriveCredInput := createInput("path/to/credentials.json", 100, 50)
	if existingCfg.Storage.GDrive != nil {
		gdriveCredInput.SetValue(existingCfg.Storage.GDrive.CredentialsFile)
	}

	gdriveFolderIDInput := createInput("Google Drive Folder ID", 50, 40)
	if existingCfg.Storage.GDrive != nil {
		gdriveFolderIDInput.SetValue(existingCfg.Storage.GDrive.FolderID)
	}

	s3BucketInput := createInput("my-minecraft-backups", 64, 40)
	if existingCfg.Storage.S3 != nil {
		s3BucketInput.SetValue(existingCfg.Storage.S3.Bucket)
	}

	s3RegionInput := createInput("us-east-1", 20, 20)
	if existingCfg.Storage.S3 != nil {
		s3RegionInput.SetValue(existingCfg.Storage.S3.Region)
	}

	s3AccessKeyInput := createInput("AWS Access Key ID", 50, 40)
	if existingCfg.Storage.S3 != nil {
		s3AccessKeyInput.SetValue(existingCfg.Storage.S3.AccessKeyID)
	}

	s3SecretKeyInput := createInput("AWS Secret Access Key", 100, 40)
	s3SecretKeyInput.EchoMode = textinput.EchoPassword
	if existingCfg.Storage.S3 != nil {
		s3SecretKeyInput.SetValue(existingCfg.Storage.S3.SecretAccessKey)
	}

	s3EndpointInput := createInput("(optional) S3-compatible endpoint", 100, 50)
	if existingCfg.Storage.S3 != nil {
		s3EndpointInput.SetValue(existingCfg.Storage.S3.Endpoint)
	}

	dropboxTokenInput := createInput("Dropbox Access Token", 100, 50)
	dropboxTokenInput.EchoMode = textinput.EchoPassword
	if existingCfg.Storage.Dropbox != nil {
		dropboxTokenInput.SetValue(existingCfg.Storage.Dropbox.AccessToken)
	}

	dropboxPathInput := createInput("/minecraft-backups", 100, 50)
	if existingCfg.Storage.Dropbox != nil {
		dropboxPathInput.SetValue(existingCfg.Storage.Dropbox.BasePath)
	}

	// Session settings inputs
	sessionPrefixInput := createInput("mc-", 20, 15)
	sessionPrefixInput.SetValue(existingCfg.Session.SessionPrefix)

	// Determine initial indices from existing config
	javaVendors := []string{"temurin", "corretto", "zulu", "graalvm"}
	javaVendorIndex := 0
	for i, v := range javaVendors {
		if v == existingCfg.Base.DefaultJavaVendor {
			javaVendorIndex = i
			break
		}
	}

	serverTypes := []string{"paper", "vanilla", "fabric", "forge", "neoforge", "quilt"}
	serverTypeIndex := 0
	for i, v := range serverTypes {
		if v == existingCfg.Base.DefaultServerType {
			serverTypeIndex = i
			break
		}
	}

	storageProviders := []string{"local", "gdrive", "s3", "dropbox"}
	storageProviderIndex := 0
	for i, v := range storageProviders {
		if v == existingCfg.Storage.PreferredProvider {
			storageProviderIndex = i
			break
		}
	}

	cfRecordTypes := []string{"A", "AAAA"}
	cfRecordTypeIndex := 0
	if existingCfg.DNS.Cloudflare != nil && existingCfg.DNS.Cloudflare.RecordType == "AAAA" {
		cfRecordTypeIndex = 1
	}

	return SystemSetupModel{
		// Base settings
		worldsDirInput:     worldsDirInput,
		javaDirInput:       javaDirInput,
		defaultMinRAMInput: defaultMinRAMInput,
		defaultMaxRAMInput: defaultMaxRAMInput,
		javaVendors:        javaVendors,
		javaVendorIndex:    javaVendorIndex,
		serverTypes:        serverTypes,
		serverTypeIndex:    serverTypeIndex,

		// DNS settings
		dnsEnabled:        existingCfg.DNS.Provider == "cloudflare",
		cfAPITokenInput:   cfAPITokenInput,
		cfZoneIDInput:     cfZoneIDInput,
		cfBaseDomainInput: cfBaseDomainInput,
		cfRecordTypes:     cfRecordTypes,
		cfRecordTypeIndex: cfRecordTypeIndex,
		cfProxied:         existingCfg.DNS.Cloudflare != nil && existingCfg.DNS.Cloudflare.Proxied,

		// Storage settings
		storageProviders:     storageProviders,
		storageProviderIndex: storageProviderIndex,
		localBackupDirInput:  localBackupDirInput,
		localMaxBackupsInput: localMaxBackupsInput,
		gdriveCredInput:      gdriveCredInput,
		gdriveFolderIDInput:  gdriveFolderIDInput,
		s3BucketInput:        s3BucketInput,
		s3RegionInput:        s3RegionInput,
		s3AccessKeyInput:     s3AccessKeyInput,
		s3SecretKeyInput:     s3SecretKeyInput,
		s3EndpointInput:      s3EndpointInput,
		dropboxTokenInput:    dropboxTokenInput,
		dropboxPathInput:     dropboxPathInput,

		// Session settings
		sessionPrefixInput: sessionPrefixInput,

		// UI State
		currentStep:    setupStepBase,
		currentFocus:   setupFocusWorldsDir,
		width:          80,
		height:         24,
		existingConfig: existingCfg,
	}
}

func (m SystemSetupModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m SystemSetupModel) Update(msg tea.Msg) (SystemSetupModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		m.errMsg = ""
		m.successMsg = ""

		isTextInputFocused := m.isTextInputFocused()

		switch msg.String() {
		case "tab":
			m.nextField()
		case "shift+tab":
			m.prevField()
		case "enter":
			if m.currentStep == setupStepReview {
				if err := m.saveConfig(); err != nil {
					m.errMsg = "Failed to save: " + err.Error()
				} else {
					m.successMsg = "Configuration saved successfully!"
				}
				return m, nil
			}
			m.nextStep()
		case "left":
			if !isTextInputFocused {
				m.handleLeftRight(-1)
			} else {
				cmds = append(cmds, m.updateFocusedInput(msg))
			}
		case "right":
			if !isTextInputFocused {
				m.handleLeftRight(1)
			} else {
				cmds = append(cmds, m.updateFocusedInput(msg))
			}
		case "up":
			m.prevField()
		case "down":
			m.nextField()
		case " ":
			if m.handleSpaceToggle() {
				// Handled toggle
			} else if isTextInputFocused {
				cmds = append(cmds, m.updateFocusedInput(msg))
			}
		default:
			cmds = append(cmds, m.updateFocusedInput(msg))
		}
	}

	return m, tea.Batch(cmds...)
}

func (m SystemSetupModel) isTextInputFocused() bool {
	switch m.currentFocus {
	case setupFocusWorldsDir, setupFocusJavaDir, setupFocusDefaultMinRAM, setupFocusDefaultMaxRAM,
		setupFocusCFAPIToken, setupFocusCFZoneID, setupFocusCFBaseDomain,
		setupFocusLocalBackupDir, setupFocusLocalMaxBackups,
		setupFocusGDriveCredentials, setupFocusGDriveFolderID,
		setupFocusS3Bucket, setupFocusS3Region, setupFocusS3AccessKey, setupFocusS3SecretKey, setupFocusS3Endpoint,
		setupFocusDropboxToken, setupFocusDropboxPath,
		setupFocusSessionPrefix:
		return true
	}
	return false
}

func (m *SystemSetupModel) handleSpaceToggle() bool {
	switch m.currentFocus {
	case setupFocusDNSEnabled:
		m.dnsEnabled = !m.dnsEnabled
		return true
	case setupFocusCFProxied:
		m.cfProxied = !m.cfProxied
		return true
	}
	return false
}

func (m *SystemSetupModel) updateFocusedInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.currentFocus {
	case setupFocusWorldsDir:
		m.worldsDirInput, cmd = m.worldsDirInput.Update(msg)
	case setupFocusJavaDir:
		m.javaDirInput, cmd = m.javaDirInput.Update(msg)
	case setupFocusDefaultMinRAM:
		m.defaultMinRAMInput, cmd = m.defaultMinRAMInput.Update(msg)
	case setupFocusDefaultMaxRAM:
		m.defaultMaxRAMInput, cmd = m.defaultMaxRAMInput.Update(msg)
	case setupFocusCFAPIToken:
		m.cfAPITokenInput, cmd = m.cfAPITokenInput.Update(msg)
	case setupFocusCFZoneID:
		m.cfZoneIDInput, cmd = m.cfZoneIDInput.Update(msg)
	case setupFocusCFBaseDomain:
		m.cfBaseDomainInput, cmd = m.cfBaseDomainInput.Update(msg)
	case setupFocusLocalBackupDir:
		m.localBackupDirInput, cmd = m.localBackupDirInput.Update(msg)
	case setupFocusLocalMaxBackups:
		m.localMaxBackupsInput, cmd = m.localMaxBackupsInput.Update(msg)
	case setupFocusGDriveCredentials:
		m.gdriveCredInput, cmd = m.gdriveCredInput.Update(msg)
	case setupFocusGDriveFolderID:
		m.gdriveFolderIDInput, cmd = m.gdriveFolderIDInput.Update(msg)
	case setupFocusS3Bucket:
		m.s3BucketInput, cmd = m.s3BucketInput.Update(msg)
	case setupFocusS3Region:
		m.s3RegionInput, cmd = m.s3RegionInput.Update(msg)
	case setupFocusS3AccessKey:
		m.s3AccessKeyInput, cmd = m.s3AccessKeyInput.Update(msg)
	case setupFocusS3SecretKey:
		m.s3SecretKeyInput, cmd = m.s3SecretKeyInput.Update(msg)
	case setupFocusS3Endpoint:
		m.s3EndpointInput, cmd = m.s3EndpointInput.Update(msg)
	case setupFocusDropboxToken:
		m.dropboxTokenInput, cmd = m.dropboxTokenInput.Update(msg)
	case setupFocusDropboxPath:
		m.dropboxPathInput, cmd = m.dropboxPathInput.Update(msg)
	case setupFocusSessionPrefix:
		m.sessionPrefixInput, cmd = m.sessionPrefixInput.Update(msg)
	}
	return cmd
}

func (m *SystemSetupModel) handleLeftRight(delta int) {
	switch m.currentFocus {
	case setupFocusJavaVendor:
		m.javaVendorIndex = (m.javaVendorIndex + delta + len(m.javaVendors)) % len(m.javaVendors)
	case setupFocusServerType:
		m.serverTypeIndex = (m.serverTypeIndex + delta + len(m.serverTypes)) % len(m.serverTypes)
	case setupFocusDNSEnabled:
		m.dnsEnabled = !m.dnsEnabled
	case setupFocusCFRecordType:
		m.cfRecordTypeIndex = (m.cfRecordTypeIndex + delta + len(m.cfRecordTypes)) % len(m.cfRecordTypes)
	case setupFocusCFProxied:
		m.cfProxied = !m.cfProxied
	case setupFocusStorageProvider:
		m.storageProviderIndex = (m.storageProviderIndex + delta + len(m.storageProviders)) % len(m.storageProviders)
	}
}

func (m *SystemSetupModel) blurAllInputs() {
	m.worldsDirInput.Blur()
	m.javaDirInput.Blur()
	m.defaultMinRAMInput.Blur()
	m.defaultMaxRAMInput.Blur()
	m.cfAPITokenInput.Blur()
	m.cfZoneIDInput.Blur()
	m.cfBaseDomainInput.Blur()
	m.localBackupDirInput.Blur()
	m.localMaxBackupsInput.Blur()
	m.gdriveCredInput.Blur()
	m.gdriveFolderIDInput.Blur()
	m.s3BucketInput.Blur()
	m.s3RegionInput.Blur()
	m.s3AccessKeyInput.Blur()
	m.s3SecretKeyInput.Blur()
	m.s3EndpointInput.Blur()
	m.dropboxTokenInput.Blur()
	m.dropboxPathInput.Blur()
	m.sessionPrefixInput.Blur()
}

func (m *SystemSetupModel) nextField() {
	m.blurAllInputs()

	switch m.currentStep {
	case setupStepBase:
		switch m.currentFocus {
		case setupFocusWorldsDir:
			m.currentFocus = setupFocusJavaDir
			m.javaDirInput.Focus()
		case setupFocusJavaDir:
			m.currentFocus = setupFocusJavaVendor
		case setupFocusJavaVendor:
			m.currentFocus = setupFocusServerType
		case setupFocusServerType:
			m.currentFocus = setupFocusDefaultMinRAM
			m.defaultMinRAMInput.Focus()
		case setupFocusDefaultMinRAM:
			m.currentFocus = setupFocusDefaultMaxRAM
			m.defaultMaxRAMInput.Focus()
		case setupFocusDefaultMaxRAM:
			m.currentFocus = setupFocusWorldsDir
			m.worldsDirInput.Focus()
		}

	case setupStepDNS:
		switch m.currentFocus {
		case setupFocusDNSEnabled:
			if m.dnsEnabled {
				m.currentFocus = setupFocusCFAPIToken
				m.cfAPITokenInput.Focus()
			}
		case setupFocusCFAPIToken:
			m.currentFocus = setupFocusCFZoneID
			m.cfZoneIDInput.Focus()
		case setupFocusCFZoneID:
			m.currentFocus = setupFocusCFBaseDomain
			m.cfBaseDomainInput.Focus()
		case setupFocusCFBaseDomain:
			m.currentFocus = setupFocusCFRecordType
		case setupFocusCFRecordType:
			m.currentFocus = setupFocusCFProxied
		case setupFocusCFProxied:
			m.currentFocus = setupFocusDNSEnabled
		}

	case setupStepStorage:
		m.nextStorageField()

	case setupStepSession:
		// Only one field - session prefix loops to itself
		m.currentFocus = setupFocusSessionPrefix
		m.sessionPrefixInput.Focus()
	}
}

func (m *SystemSetupModel) nextStorageField() {
	provider := m.storageProviders[m.storageProviderIndex]

	switch m.currentFocus {
	case setupFocusStorageProvider:
		switch provider {
		case "local":
			m.currentFocus = setupFocusLocalBackupDir
			m.localBackupDirInput.Focus()
		case "gdrive":
			m.currentFocus = setupFocusGDriveCredentials
			m.gdriveCredInput.Focus()
		case "s3":
			m.currentFocus = setupFocusS3Bucket
			m.s3BucketInput.Focus()
		case "dropbox":
			m.currentFocus = setupFocusDropboxToken
			m.dropboxTokenInput.Focus()
		}

	// Local storage fields
	case setupFocusLocalBackupDir:
		m.currentFocus = setupFocusLocalMaxBackups
		m.localMaxBackupsInput.Focus()
	case setupFocusLocalMaxBackups:
		m.currentFocus = setupFocusStorageProvider

	// GDrive fields
	case setupFocusGDriveCredentials:
		m.currentFocus = setupFocusGDriveFolderID
		m.gdriveFolderIDInput.Focus()
	case setupFocusGDriveFolderID:
		m.currentFocus = setupFocusStorageProvider

	// S3 fields
	case setupFocusS3Bucket:
		m.currentFocus = setupFocusS3Region
		m.s3RegionInput.Focus()
	case setupFocusS3Region:
		m.currentFocus = setupFocusS3AccessKey
		m.s3AccessKeyInput.Focus()
	case setupFocusS3AccessKey:
		m.currentFocus = setupFocusS3SecretKey
		m.s3SecretKeyInput.Focus()
	case setupFocusS3SecretKey:
		m.currentFocus = setupFocusS3Endpoint
		m.s3EndpointInput.Focus()
	case setupFocusS3Endpoint:
		m.currentFocus = setupFocusStorageProvider

	// Dropbox fields
	case setupFocusDropboxToken:
		m.currentFocus = setupFocusDropboxPath
		m.dropboxPathInput.Focus()
	case setupFocusDropboxPath:
		m.currentFocus = setupFocusStorageProvider
	}
}

func (m *SystemSetupModel) prevField() {
	m.blurAllInputs()

	switch m.currentStep {
	case setupStepBase:
		switch m.currentFocus {
		case setupFocusWorldsDir:
			m.currentFocus = setupFocusDefaultMaxRAM
			m.defaultMaxRAMInput.Focus()
		case setupFocusJavaDir:
			m.currentFocus = setupFocusWorldsDir
			m.worldsDirInput.Focus()
		case setupFocusJavaVendor:
			m.currentFocus = setupFocusJavaDir
			m.javaDirInput.Focus()
		case setupFocusServerType:
			m.currentFocus = setupFocusJavaVendor
		case setupFocusDefaultMinRAM:
			m.currentFocus = setupFocusServerType
		case setupFocusDefaultMaxRAM:
			m.currentFocus = setupFocusDefaultMinRAM
			m.defaultMinRAMInput.Focus()
		}

	case setupStepDNS:
		switch m.currentFocus {
		case setupFocusDNSEnabled:
			if m.dnsEnabled {
				m.currentFocus = setupFocusCFProxied
			}
		case setupFocusCFAPIToken:
			m.currentFocus = setupFocusDNSEnabled
		case setupFocusCFZoneID:
			m.currentFocus = setupFocusCFAPIToken
			m.cfAPITokenInput.Focus()
		case setupFocusCFBaseDomain:
			m.currentFocus = setupFocusCFZoneID
			m.cfZoneIDInput.Focus()
		case setupFocusCFRecordType:
			m.currentFocus = setupFocusCFBaseDomain
			m.cfBaseDomainInput.Focus()
		case setupFocusCFProxied:
			m.currentFocus = setupFocusCFRecordType
		}

	case setupStepStorage:
		m.prevStorageField()

	case setupStepSession:
		// Only one field - session prefix loops to itself
		m.currentFocus = setupFocusSessionPrefix
		m.sessionPrefixInput.Focus()
	}
}

func (m *SystemSetupModel) prevStorageField() {
	provider := m.storageProviders[m.storageProviderIndex]

	switch m.currentFocus {
	case setupFocusStorageProvider:
		switch provider {
		case "local":
			m.currentFocus = setupFocusLocalMaxBackups
			m.localMaxBackupsInput.Focus()
		case "gdrive":
			m.currentFocus = setupFocusGDriveFolderID
			m.gdriveFolderIDInput.Focus()
		case "s3":
			m.currentFocus = setupFocusS3Endpoint
			m.s3EndpointInput.Focus()
		case "dropbox":
			m.currentFocus = setupFocusDropboxPath
			m.dropboxPathInput.Focus()
		}

	// Local storage fields
	case setupFocusLocalBackupDir:
		m.currentFocus = setupFocusStorageProvider
	case setupFocusLocalMaxBackups:
		m.currentFocus = setupFocusLocalBackupDir
		m.localBackupDirInput.Focus()

	// GDrive fields
	case setupFocusGDriveCredentials:
		m.currentFocus = setupFocusStorageProvider
	case setupFocusGDriveFolderID:
		m.currentFocus = setupFocusGDriveCredentials
		m.gdriveCredInput.Focus()

	// S3 fields
	case setupFocusS3Bucket:
		m.currentFocus = setupFocusStorageProvider
	case setupFocusS3Region:
		m.currentFocus = setupFocusS3Bucket
		m.s3BucketInput.Focus()
	case setupFocusS3AccessKey:
		m.currentFocus = setupFocusS3Region
		m.s3RegionInput.Focus()
	case setupFocusS3SecretKey:
		m.currentFocus = setupFocusS3AccessKey
		m.s3AccessKeyInput.Focus()
	case setupFocusS3Endpoint:
		m.currentFocus = setupFocusS3SecretKey
		m.s3SecretKeyInput.Focus()

	// Dropbox fields
	case setupFocusDropboxToken:
		m.currentFocus = setupFocusStorageProvider
	case setupFocusDropboxPath:
		m.currentFocus = setupFocusDropboxToken
		m.dropboxTokenInput.Focus()
	}
}

func (m *SystemSetupModel) nextStep() {
	if m.currentStep < setupStepReview {
		m.currentStep++
		m.setInitialFocusForStep()
	}
}

func (m *SystemSetupModel) prevStep() {
	if m.currentStep > setupStepBase {
		m.currentStep--
		m.setInitialFocusForStep()
	}
}

func (m *SystemSetupModel) setInitialFocusForStep() {
	m.blurAllInputs()
	switch m.currentStep {
	case setupStepBase:
		m.currentFocus = setupFocusWorldsDir
		m.worldsDirInput.Focus()
	case setupStepDNS:
		m.currentFocus = setupFocusDNSEnabled
	case setupStepStorage:
		m.currentFocus = setupFocusStorageProvider
	case setupStepSession:
		m.currentFocus = setupFocusSessionPrefix
		m.sessionPrefixInput.Focus()
	case setupStepReview:
		m.currentFocus = -1
	}
}

// GoBack handles the back action - returns true if should exit to main menu
func (m *SystemSetupModel) GoBack() bool {
	if m.currentStep > setupStepBase {
		m.prevStep()
		return false
	}
	return true
}

func (m SystemSetupModel) View() string {
	return m.ViewContent()
}

// ViewContent returns the form content without full-screen wrapping
func (m SystemSetupModel) ViewContent() string {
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

	// Error/success message if any
	if m.errMsg != "" {
		content.WriteString("\n\n")
		content.WriteString(formErrorStyle.Render("⚠ " + m.errMsg))
	}
	if m.successMsg != "" {
		content.WriteString("\n\n")
		successStyle := lipgloss.NewStyle().
			Foreground(successColor).
			Background(cardBgColor).
			Bold(true)
		content.WriteString(successStyle.Render("✓ " + m.successMsg))
	}

	// Navigation help
	content.WriteString("\n\n")
	content.WriteString(m.renderFormHelp())

	return content.String()
}

func (m SystemSetupModel) renderHeader() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Background(cardBgColor).
		Bold(true)

	title := titleStyle.Render(setupTitle)
	subtitle := taglineStyle.Render("Configure your MineWorker installation")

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

func (m SystemSetupModel) renderStepIndicator() string {
	steps := []string{"Base", "DNS", "Storage", "Session", "Review"}
	var parts []string

	for i, step := range steps {
		stepNum := fmt.Sprintf(" %d ", i+1)
		if setupFormStep(i) == m.currentStep {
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
		} else if setupFormStep(i) < m.currentStep {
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

func (m SystemSetupModel) renderCurrentStep(width int) string {
	switch m.currentStep {
	case setupStepBase:
		return m.renderBaseStep(width)
	case setupStepDNS:
		return m.renderDNSStep(width)
	case setupStepStorage:
		return m.renderStorageStep(width)
	case setupStepSession:
		return m.renderSessionStep(width)
	case setupStepReview:
		return m.renderReviewStep(width)
	default:
		return ""
	}
}

func (m SystemSetupModel) renderBaseStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8

	sb.WriteString(m.renderField("Worlds Directory", m.worldsDirInput.View(), m.currentFocus == setupFocusWorldsDir, "Directory to store all Minecraft worlds", fieldWidth))
	sb.WriteString("\n\n")

	sb.WriteString(m.renderField("Java Directory", m.javaDirInput.View(), m.currentFocus == setupFocusJavaDir, "Directory for Java installations", fieldWidth))
	sb.WriteString("\n\n")

	javaVendorDisplay := m.renderOptionSelector(m.javaVendors, m.javaVendorIndex)
	sb.WriteString(m.renderField("Default Java Vendor", javaVendorDisplay, m.currentFocus == setupFocusJavaVendor, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	serverTypeDisplay := m.renderOptionSelector(m.serverTypes, m.serverTypeIndex)
	sb.WriteString(m.renderField("Default Server Type", serverTypeDisplay, m.currentFocus == setupFocusServerType, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	sb.WriteString(m.renderField("Default Min RAM", m.defaultMinRAMInput.View(), m.currentFocus == setupFocusDefaultMinRAM, "Minimum memory for new worlds (e.g., 2G)", fieldWidth))
	sb.WriteString("\n\n")

	sb.WriteString(m.renderField("Default Max RAM", m.defaultMaxRAMInput.View(), m.currentFocus == setupFocusDefaultMaxRAM, "Maximum memory for new worlds (e.g., 4G)", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m SystemSetupModel) renderDNSStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8

	dnsToggle := m.renderToggle(m.dnsEnabled, "Enabled", "Disabled")
	sb.WriteString(m.renderField("Cloudflare DNS", dnsToggle, m.currentFocus == setupFocusDNSEnabled, "Use Space or ←/→ to toggle", fieldWidth))

	if m.dnsEnabled {
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("API Token", m.cfAPITokenInput.View(), m.currentFocus == setupFocusCFAPIToken, "Cloudflare API token with DNS edit permissions", fieldWidth))
		sb.WriteString("\n\n")

		sb.WriteString(m.renderField("Zone ID", m.cfZoneIDInput.View(), m.currentFocus == setupFocusCFZoneID, "Zone ID from Cloudflare dashboard", fieldWidth))
		sb.WriteString("\n\n")

		sb.WriteString(m.renderField("Base Domain", m.cfBaseDomainInput.View(), m.currentFocus == setupFocusCFBaseDomain, "Your domain (e.g., example.com)", fieldWidth))
		sb.WriteString("\n\n")

		recordTypeDisplay := m.renderOptionSelector(m.cfRecordTypes, m.cfRecordTypeIndex)
		sb.WriteString(m.renderField("Record Type", recordTypeDisplay, m.currentFocus == setupFocusCFRecordType, "A for IPv4, AAAA for IPv6", fieldWidth))
		sb.WriteString("\n\n")

		proxiedToggle := m.renderToggle(m.cfProxied, "Proxied", "DNS Only")
		sb.WriteString(m.renderField("Cloudflare Proxy", proxiedToggle, m.currentFocus == setupFocusCFProxied, "Proxy traffic through Cloudflare", fieldWidth))
	}

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m SystemSetupModel) renderStorageStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8

	providerDisplay := m.renderOptionSelector(m.storageProviders, m.storageProviderIndex)
	sb.WriteString(m.renderField("Storage Provider", providerDisplay, m.currentFocus == setupFocusStorageProvider, "Use ←/→ to change", fieldWidth))
	sb.WriteString("\n\n")

	provider := m.storageProviders[m.storageProviderIndex]
	switch provider {
	case "local":
		sb.WriteString(m.renderField("Backup Directory", m.localBackupDirInput.View(), m.currentFocus == setupFocusLocalBackupDir, "Directory for local backups", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Max Backups", m.localMaxBackupsInput.View(), m.currentFocus == setupFocusLocalMaxBackups, "Maximum number of backups to keep", fieldWidth))

	case "gdrive":
		sb.WriteString(m.renderField("Credentials File", m.gdriveCredInput.View(), m.currentFocus == setupFocusGDriveCredentials, "Path to OAuth credentials JSON", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Folder ID", m.gdriveFolderIDInput.View(), m.currentFocus == setupFocusGDriveFolderID, "Google Drive folder ID for backups", fieldWidth))

	case "s3":
		sb.WriteString(m.renderField("Bucket", m.s3BucketInput.View(), m.currentFocus == setupFocusS3Bucket, "S3 bucket name", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Region", m.s3RegionInput.View(), m.currentFocus == setupFocusS3Region, "AWS region (e.g., us-east-1)", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Access Key ID", m.s3AccessKeyInput.View(), m.currentFocus == setupFocusS3AccessKey, "AWS Access Key ID", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Secret Access Key", m.s3SecretKeyInput.View(), m.currentFocus == setupFocusS3SecretKey, "AWS Secret Access Key", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Endpoint (Optional)", m.s3EndpointInput.View(), m.currentFocus == setupFocusS3Endpoint, "Custom S3-compatible endpoint", fieldWidth))

	case "dropbox":
		sb.WriteString(m.renderField("Access Token", m.dropboxTokenInput.View(), m.currentFocus == setupFocusDropboxToken, "Dropbox API access token", fieldWidth))
		sb.WriteString("\n\n")
		sb.WriteString(m.renderField("Base Path", m.dropboxPathInput.View(), m.currentFocus == setupFocusDropboxPath, "Path within Dropbox for backups", fieldWidth))
	}

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m SystemSetupModel) renderSessionStep(width int) string {
	var sb strings.Builder
	fieldWidth := width - 8

	// Display that tmux is the only supported session manager
	tmuxInfo := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Background(cardBgColor).
		Bold(true).
		Render("tmux (only supported)")
	sb.WriteString(m.renderField("Session Manager", tmuxInfo, false, "Only tmux is supported for session management", fieldWidth))
	sb.WriteString("\n\n")

	sb.WriteString(m.renderField("Session Prefix", m.sessionPrefixInput.View(), m.currentFocus == setupFocusSessionPrefix, "Prefix for session names (e.g., mc-)", fieldWidth))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m SystemSetupModel) renderReviewStep(width int) string {
	var sb strings.Builder

	reviewStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(textColor)

	labelStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(dimTextColor).
		Width(20)

	valueStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(textColor).
		Bold(true)

	sectionStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Foreground(secondaryColor).
		Bold(true).
		MarginTop(1)

	spaceStyle := lipgloss.NewStyle().Background(cardBgColor)

	row := func(label, value string) string {
		return reviewStyle.Render(labelStyle.Render(label+":") + spaceStyle.Render(" ") + valueStyle.Render(value))
	}

	boolToStr := func(b bool, onLabel, offLabel string) string {
		if b {
			return onLabel
		}
		return offLabel
	}

	// Base settings
	sb.WriteString(sectionStyle.Render("▸ Base Settings"))
	sb.WriteString("\n")
	sb.WriteString(row("Worlds Directory", m.worldsDirInput.Value()))
	sb.WriteString("\n")
	sb.WriteString(row("Java Directory", m.javaDirInput.Value()))
	sb.WriteString("\n")
	sb.WriteString(row("Default Java Vendor", m.javaVendors[m.javaVendorIndex]))
	sb.WriteString("\n")
	sb.WriteString(row("Default Server Type", m.serverTypes[m.serverTypeIndex]))
	sb.WriteString("\n")
	sb.WriteString(row("Default RAM", m.defaultMinRAMInput.Value()+" - "+m.defaultMaxRAMInput.Value()))
	sb.WriteString("\n\n")

	// DNS settings
	sb.WriteString(sectionStyle.Render("▸ DNS Settings"))
	sb.WriteString("\n")
	sb.WriteString(row("Cloudflare DNS", boolToStr(m.dnsEnabled, "Enabled", "Disabled")))
	if m.dnsEnabled {
		sb.WriteString("\n")
		sb.WriteString(row("Base Domain", m.cfBaseDomainInput.Value()))
		sb.WriteString("\n")
		sb.WriteString(row("Record Type", m.cfRecordTypes[m.cfRecordTypeIndex]))
		sb.WriteString("\n")
		sb.WriteString(row("Proxied", boolToStr(m.cfProxied, "Yes", "No")))
	}
	sb.WriteString("\n\n")

	// Storage settings
	sb.WriteString(sectionStyle.Render("▸ Storage Settings"))
	sb.WriteString("\n")
	provider := m.storageProviders[m.storageProviderIndex]
	sb.WriteString(row("Provider", strings.Title(provider)))
	switch provider {
	case "local":
		sb.WriteString("\n")
		sb.WriteString(row("Backup Directory", m.localBackupDirInput.Value()))
		sb.WriteString("\n")
		sb.WriteString(row("Max Backups", m.localMaxBackupsInput.Value()))
	case "gdrive":
		sb.WriteString("\n")
		sb.WriteString(row("Folder ID", m.gdriveFolderIDInput.Value()))
	case "s3":
		sb.WriteString("\n")
		sb.WriteString(row("Bucket", m.s3BucketInput.Value()))
		sb.WriteString("\n")
		sb.WriteString(row("Region", m.s3RegionInput.Value()))
	case "dropbox":
		sb.WriteString("\n")
		sb.WriteString(row("Base Path", m.dropboxPathInput.Value()))
	}
	sb.WriteString("\n\n")

	// Session settings
	sb.WriteString(sectionStyle.Render("▸ Session Settings"))
	sb.WriteString("\n")
	sb.WriteString(row("Session Manager", "tmux"))
	sb.WriteString("\n")
	sb.WriteString(row("Session Prefix", m.sessionPrefixInput.Value()))

	return formBoxStyle.Width(width).Render(sb.String())
}

func (m SystemSetupModel) renderField(label, input string, focused bool, hint string, width int) string {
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

	lineStyle := lipgloss.NewStyle().
		Background(cardBgColor).
		Width(width)

	return lipgloss.JoinVertical(lipgloss.Left,
		lineStyle.Render(labelLine),
		lineStyle.Render(inputLine),
		lineStyle.Render(hintLine),
	)
}

func (m SystemSetupModel) renderOptionSelector(options []string, currentIndex int) string {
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

func (m SystemSetupModel) renderToggle(value bool, onLabel, offLabel string) string {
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

func (m SystemSetupModel) renderFormHelp() string {
	var items []string

	switch m.currentStep {
	case setupStepBase, setupStepSession:
		items = []string{
			helpKeyStyle.Render("Tab") + helpDescStyle.Render(" Next field"),
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Next step"),
		}
	case setupStepDNS, setupStepStorage:
		items = []string{
			helpKeyStyle.Render("←/→") + helpDescStyle.Render(" Change value"),
			helpKeyStyle.Render("Tab") + helpDescStyle.Render(" Next field"),
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Next step"),
		}
	case setupStepReview:
		items = []string{
			helpKeyStyle.Render("Enter") + helpDescStyle.Render(" Save Configuration"),
		}
	}

	items = append(items, helpKeyStyle.Render("Esc")+helpDescStyle.Render(" Back"))

	return helpBarStyle.Render(strings.Join(items, helpDescStyle.Render("    ")))
}

func (m SystemSetupModel) saveConfig() error {
	cfg := m.buildConfig()

	paths, err := utils.GetPaths()
	if err != nil {
		return err
	}

	// If DNS is enabled, get public IP and configure Cloudflare
	if m.dnsEnabled && cfg.DNS.Cloudflare != nil {
		// Get the server's public IP address
		publicIP, err := network.GetPublicIP()
		if err != nil {
			return fmt.Errorf("failed to get public IP: %w", err)
		}

		// Configure and create DNS record
		dns := network.NewDNS()
		dns.Configure(
			cfg.DNS.Cloudflare.APIToken,
			cfg.DNS.Cloudflare.ZoneID,
			cfg.DNS.Cloudflare.BaseDomain,
			cfg.DNS.Cloudflare.RecordType,
			cfg.DNS.Cloudflare.Proxied,
		)

		// Create a root record for the base domain pointing to the public IP
		if err := dns.CreateRecord("", publicIP); err != nil {
			return fmt.Errorf("failed to configure Cloudflare DNS: %w", err)
		}
	}

	return cfg.Save(paths.ConfigFile)
}

func (m SystemSetupModel) buildConfig() *config.Config {
	cfg := config.DefaultConfig()

	// Base settings
	cfg.Base.WorldsDir = m.worldsDirInput.Value()
	cfg.Base.JavaDir = m.javaDirInput.Value()
	cfg.Base.DefaultJavaVendor = m.javaVendors[m.javaVendorIndex]
	cfg.Base.DefaultServerType = m.serverTypes[m.serverTypeIndex]
	cfg.Base.DefaultRAM.Min = m.defaultMinRAMInput.Value()
	cfg.Base.DefaultRAM.Max = m.defaultMaxRAMInput.Value()

	// DNS settings
	if m.dnsEnabled {
		cfg.DNS.Provider = "cloudflare"
		cfg.DNS.Cloudflare = &config.CloudflareConfig{
			APIToken:   m.cfAPITokenInput.Value(),
			ZoneID:     m.cfZoneIDInput.Value(),
			BaseDomain: m.cfBaseDomainInput.Value(),
			RecordType: m.cfRecordTypes[m.cfRecordTypeIndex],
			Proxied:    m.cfProxied,
		}
	} else {
		cfg.DNS.Provider = ""
		cfg.DNS.Cloudflare = nil
	}

	// Storage settings
	cfg.Storage.PreferredProvider = m.storageProviders[m.storageProviderIndex]
	switch cfg.Storage.PreferredProvider {
	case "local":
		maxBackups := 5
		if v := m.localMaxBackupsInput.Value(); v != "" {
			fmt.Sscanf(v, "%d", &maxBackups)
		}
		cfg.Storage.Local = &config.LocalStorageConfig{
			BackupDir:  m.localBackupDirInput.Value(),
			MaxBackups: maxBackups,
		}
	case "gdrive":
		cfg.Storage.GDrive = &config.GDriveConfig{
			CredentialsFile: m.gdriveCredInput.Value(),
			FolderID:        m.gdriveFolderIDInput.Value(),
		}
	case "s3":
		cfg.Storage.S3 = &config.S3Config{
			Bucket:          m.s3BucketInput.Value(),
			Region:          m.s3RegionInput.Value(),
			AccessKeyID:     m.s3AccessKeyInput.Value(),
			SecretAccessKey: m.s3SecretKeyInput.Value(),
			Endpoint:        m.s3EndpointInput.Value(),
		}
	case "dropbox":
		cfg.Storage.Dropbox = &config.DropboxConfig{
			AccessToken: m.dropboxTokenInput.Value(),
			BasePath:    m.dropboxPathInput.Value(),
		}
	}

	// Session settings - tmux is the only supported manager
	cfg.Session.SessionPrefix = m.sessionPrefixInput.Value()

	return cfg
}

// IsComplete returns true if setup has been saved successfully
func (m SystemSetupModel) IsComplete() bool {
	return m.successMsg != ""
}
