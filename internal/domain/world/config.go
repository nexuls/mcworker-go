// Package world provides the core world domain types and operations.
package world

import (
	"encoding/json"
	"os"
)

// WorkerConfig represents the worker.json configuration file.
// This is the contract for each world as specified in plan.md.
type WorkerConfig struct {
	World     WorldSection     `json:"world"`
	Server    ServerSection    `json:"server"`
	Java      JavaSection      `json:"java"`
	Resources ResourcesSection `json:"resources"`
	Network   NetworkSection   `json:"network"`
	Mods      []ModEntry       `json:"mods,omitempty"`
	Backups   BackupsSection   `json:"backups,omitempty"`
}

// WorldSection contains world identification info.
type WorldSection struct {
	Name             string `json:"name"`
	Path             string `json:"path"`
	MinecraftVersion string `json:"minecraft_version"`
	Description      string `json:"description,omitempty"`
}

// ServerSection contains server configuration.
type ServerSection struct {
	Type         string `json:"type"`
	Jar          string `json:"jar"`
	EulaAccepted bool   `json:"eula_accepted"`
}

// JavaSection contains Java configuration.
type JavaSection struct {
	Version string `json:"version"`
	Vendor  string `json:"vendor"`
	Path    string `json:"path,omitempty"` // Resolved absolute path
}

// ResourcesSection contains resource allocation.
type ResourcesSection struct {
	RAM RAMConfig `json:"ram"`
	CPU CPUConfig `json:"cpu,omitempty"`
}

// RAMConfig specifies memory allocation.
type RAMConfig struct {
	Min string `json:"min"`
	Max string `json:"max"`
}

// CPUConfig specifies CPU allocation.
type CPUConfig struct {
	Threads int `json:"threads,omitempty"`
}

// NetworkSection contains network configuration.
type NetworkSection struct {
	Port int    `json:"port"`
	DNS  string `json:"dns,omitempty"`
}

// ModEntry represents a single mod.
type ModEntry struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Loader  string `json:"loader"`
}

// BackupsSection contains backup information.
type BackupsSection struct {
	Last string `json:"last,omitempty"` // ISO 8601 timestamp
}

// GameSettings contains gameplay configuration (stored in server.properties).
type GameSettings struct {
	OnlineMode  bool   `json:"online_mode"`
	Difficulty  string `json:"difficulty"`
	Gamemode    string `json:"gamemode"`
	MaxPlayers  int    `json:"max_players"`
	PVP         bool   `json:"pvp"`
	AllowFlight bool   `json:"allow_flight"`
	MOTD        string `json:"motd"`
}

// ToWorkerConfig converts a World to WorkerConfig for saving.
func (w *World) ToWorkerConfig() *WorkerConfig {
	return &WorkerConfig{
		World: WorldSection{
			Name:             w.Name,
			Path:             "./",
			MinecraftVersion: w.MinecraftVersion,
			Description:      w.Description,
		},
		Server: ServerSection{
			Type:         w.ServerType,
			Jar:          w.ServerJar,
			EulaAccepted: w.IsEulaAccepted(),
		},
		Java: JavaSection{
			Version: w.JavaVersion,
			Vendor:  w.JavaVendor,
			Path:    w.JavaPath,
		},
		Resources: ResourcesSection{
			RAM: RAMConfig{
				Min: w.MinRAM,
				Max: w.MaxRAM,
			},
		},
		Network: NetworkSection{
			Port: w.Port,
			DNS:  w.DNS,
		},
	}
}

// FromWorkerConfig creates a World from WorkerConfig.
func FromWorkerConfig(cfg *WorkerConfig, basePath string) *World {
	return &World{
		Name:             cfg.World.Name,
		Description:      cfg.World.Description,
		Path:             basePath,
		MinecraftVersion: cfg.World.MinecraftVersion,
		ServerType:       cfg.Server.Type,
		ServerJar:        cfg.Server.Jar,
		JavaVersion:      cfg.Java.Version,
		JavaVendor:       cfg.Java.Vendor,
		JavaPath:         cfg.Java.Path,
		MinRAM:           cfg.Resources.RAM.Min,
		MaxRAM:           cfg.Resources.RAM.Max,
		Port:             cfg.Network.Port,
		DNS:              cfg.Network.DNS,
	}
}

// SaveConfig saves the world configuration to worker.json.
func (w *World) SaveConfig() error {
	configPath := w.GetWorkerConfigPath()
	if configPath == "" {
		return os.ErrInvalid
	}

	cfg := w.ToWorkerConfig()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// LoadConfig loads a world configuration from worker.json.
func LoadConfig(worldPath string) (*World, error) {
	configPath := worldPath + "/worker.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg WorkerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return FromWorkerConfig(&cfg, worldPath), nil
}
