// Package world provides the core world domain types and operations.
package world

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// World represents a Minecraft server world configuration.
type World struct {
	// Basic info
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Path        string `json:"path"` // Absolute path to world directory

	// Server configuration
	MinecraftVersion string `json:"minecraft_version"`
	ServerType       string `json:"server_type"`
	ServerJar        string `json:"server_jar,omitempty"`

	// Java configuration
	JavaVersion string `json:"java_version,omitempty"`
	JavaVendor  string `json:"java_vendor,omitempty"`
	JavaPath    string `json:"java_path,omitempty"` // Resolved absolute path to java binary

	// Resource allocation
	MinRAM string `json:"min_ram"`
	MaxRAM string `json:"max_ram"`

	// Network
	Port int    `json:"port"`
	DNS  string `json:"dns,omitempty"`

	// Game settings
	OnlineMode  bool   `json:"online_mode"`
	Difficulty  string `json:"difficulty"` // peaceful, easy, normal, hard
	Gamemode    string `json:"gamemode"`   // survival, creative, adventure, spectator
	MaxPlayers  int    `json:"max_players"`
	PVP         bool   `json:"pvp"`
	AllowFlight bool   `json:"allow_flight"`

	// MOTD (Message of the Day)
	MOTD string `json:"motd,omitempty"`
}

// WorldConfig is used to create a new world with form values.
type WorldConfig struct {
	Name             string
	Description      string
	MinecraftVersion string
	ServerType       string
	Port             int
	DNS              string
	OnlineMode       bool
	Difficulty       string
	Gamemode         string
	PVP              bool
	AllowFlight      bool
}

// DefaultWorld returns a World with sensible defaults.
func DefaultWorld() *World {
	return &World{
		MinRAM:     "2G",
		MaxRAM:     "4G",
		Port:       25565,
		OnlineMode: true,
		Difficulty: "normal",
		Gamemode:   "survival",
		MaxPlayers: 20,
		PVP:        true,
	}
}

// NewWorld creates a new World from configuration.
func NewWorld(cfg WorldConfig) (*World, error) {
	w := DefaultWorld()
	w.Name = cfg.Name
	w.Description = cfg.Description
	w.MinecraftVersion = cfg.MinecraftVersion
	w.ServerType = cfg.ServerType
	w.Port = cfg.Port
	w.DNS = cfg.DNS
	w.OnlineMode = cfg.OnlineMode
	w.Difficulty = cfg.Difficulty
	w.Gamemode = cfg.Gamemode
	w.PVP = cfg.PVP
	w.AllowFlight = cfg.AllowFlight

	// Set default MOTD from description
	if w.Description != "" {
		w.MOTD = w.Description
	} else {
		w.MOTD = fmt.Sprintf("A Minecraft Server - %s", w.Name)
	}

	if err := w.Validate(); err != nil {
		return nil, err
	}

	return w, nil
}

// Validate checks if the world configuration is valid.
func (w *World) Validate() error {
	if w.Name == "" {
		return errors.New("world name is required")
	}

	// Name should be valid for filesystem
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(w.Name) {
		return errors.New("world name can only contain letters, numbers, underscores, and hyphens")
	}

	if w.MinecraftVersion == "" {
		return errors.New("minecraft version is required")
	}

	if w.ServerType == "" {
		return errors.New("server type is required")
	}

	if w.Port < 1024 || w.Port > 65535 {
		return fmt.Errorf("port must be between 1024 and 65535, got %d", w.Port)
	}

	validDifficulties := map[string]bool{"peaceful": true, "easy": true, "normal": true, "hard": true}
	if !validDifficulties[w.Difficulty] {
		return fmt.Errorf("invalid difficulty: %s", w.Difficulty)
	}

	validGamemodes := map[string]bool{"survival": true, "creative": true, "adventure": true, "spectator": true}
	if !validGamemodes[w.Gamemode] {
		return fmt.Errorf("invalid gamemode: %s", w.Gamemode)
	}

	// Validate RAM format (e.g., "2G", "512M")
	if err := validateRAM(w.MinRAM); err != nil {
		return fmt.Errorf("invalid min_ram: %w", err)
	}
	if err := validateRAM(w.MaxRAM); err != nil {
		return fmt.Errorf("invalid max_ram: %w", err)
	}

	return nil
}

// validateRAM checks if RAM string is in valid format (e.g., "2G", "512M").
func validateRAM(ram string) error {
	if ram == "" {
		return errors.New("RAM value cannot be empty")
	}

	ram = strings.ToUpper(ram)
	if !strings.HasSuffix(ram, "G") && !strings.HasSuffix(ram, "M") {
		return errors.New("RAM must end with G (gigabytes) or M (megabytes)")
	}

	numStr := ram[:len(ram)-1]
	_, err := strconv.Atoi(numStr)
	if err != nil {
		return fmt.Errorf("invalid RAM number: %s", numStr)
	}

	return nil
}

// GetWorldDir returns the world directory path.
// If Path is not set, it creates a path based on the world name.
func (w *World) GetWorldDir(baseDir string) string {
	if w.Path != "" {
		return w.Path
	}
	return filepath.Join(baseDir, w.Name)
}

// EnsureDirectory creates the world directory if it doesn't exist.
func (w *World) EnsureDirectory() error {
	if w.Path == "" {
		return errors.New("world path is not set")
	}
	return os.MkdirAll(w.Path, 0755)
}

// GetServerJarPath returns the full path to the server JAR file.
func (w *World) GetServerJarPath() string {
	if w.Path == "" || w.ServerJar == "" {
		return ""
	}
	return filepath.Join(w.Path, w.ServerJar)
}

// GetEulaPath returns the path to the eula.txt file.
func (w *World) GetEulaPath() string {
	if w.Path == "" {
		return ""
	}
	return filepath.Join(w.Path, "eula.txt")
}

// GetServerPropertiesPath returns the path to server.properties.
func (w *World) GetServerPropertiesPath() string {
	if w.Path == "" {
		return ""
	}
	return filepath.Join(w.Path, "server.properties")
}

// GetWorkerConfigPath returns the path to worker.json.
func (w *World) GetWorkerConfigPath() string {
	if w.Path == "" {
		return ""
	}
	return filepath.Join(w.Path, "worker.json")
}

// IsEulaAccepted checks if the EULA has been accepted.
func (w *World) IsEulaAccepted() bool {
	eulaPath := w.GetEulaPath()
	if eulaPath == "" {
		return false
	}

	content, err := os.ReadFile(eulaPath)
	if err != nil {
		return false
	}

	return strings.Contains(string(content), "eula=true")
}

// AcceptEula writes eula=true to the eula.txt file.
func (w *World) AcceptEula() error {
	eulaPath := w.GetEulaPath()
	if eulaPath == "" {
		return errors.New("world path is not set")
	}

	content := "# Minecraft EULA\n# https://account.mojang.com/documents/minecraft_eula\n# Auto-accepted by MineWorker\neula=true\n"
	return os.WriteFile(eulaPath, []byte(content), 0644)
}

// DiscoverWorlds scans the worlds directory and returns all valid worlds.
// It reads each subdirectory's worker.json and returns a slice of World pointers.
// Directories without a valid worker.json are skipped.
func DiscoverWorlds(worldsDir string) ([]*World, error) {
	var worlds []*World

	// Check if directory exists
	if _, err := os.Stat(worldsDir); os.IsNotExist(err) {
		return worlds, nil // Return empty slice if directory doesn't exist
	}

	// Read all entries in the worlds directory
	entries, err := os.ReadDir(worldsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read worlds directory: %w", err)
	}

	for _, entry := range entries {
		// Skip non-directories
		if !entry.IsDir() {
			continue
		}

		worldPath := filepath.Join(worldsDir, entry.Name())

		// Try to load the world config
		w, err := LoadConfig(worldPath)
		if err != nil {
			// Skip directories without valid worker.json
			continue
		}

		worlds = append(worlds, w)
	}

	return worlds, nil
}
