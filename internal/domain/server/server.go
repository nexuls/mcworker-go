// Package server provides the core server interface and types for Minecraft server management.
package server

import (
	"context"
)

// JavaRequirement specifies the Java version requirements for a server.
type JavaRequirement struct {
	MinVersion int    // Minimum Java version required (e.g., 8, 17, 21)
	MaxVersion int    // Maximum supported Java version (0 = no maximum)
	Vendor     string // Preferred vendor (e.g., "temurin", "graalvm")
}

// VersionInfo contains information about a specific Minecraft version.
type VersionInfo struct {
	ID          string `json:"id"`            // Version ID (e.g., "1.20.4")
	Type        string `json:"type"`          // Version type: "release", "snapshot"
	ReleaseTime string `json:"releaseTime"`   // ISO 8601 release timestamp
	URL         string `json:"url,omitempty"` // URL to version manifest or download
}

// DownloadInfo contains download details for a server JAR.
type DownloadInfo struct {
	URL      string `json:"url"`
	SHA1     string `json:"sha1,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Size     int64  `json:"size"`
	Filename string `json:"filename"`
}

// World represents a Minecraft world configuration.
// This is a simplified version - the full implementation would be in domain/world.
type World struct {
	Name             string
	Motd             string
	Path             string
	MinecraftVersion string
	ServerType       string
	JavaVersion      string
	JavaVendor       string
	ServerJar        string
	MinRAM           string
	MaxRAM           string
	Port             int
	OnlineMode       bool   // Whether to authenticate players with Mojang servers
	Difficulty       string // peaceful, easy, normal, hard
	Gamemode         string // survival, creative, adventure, spectator
	MaxPlayers       int
	ViewDistance     int
	KeepInventory    bool // Whether players keep inventory on death
	AllowFlight      bool // Whether players can fly (creative/spectator)
	PVP              bool // Whether player vs player is enabled
	SpawnProtection  int  // Radius of spawn protection (0 = disabled)

	// LogCallback is called with log messages during long-running operations.
	// This allows the caller (e.g., TUI) to display progress logs.
	LogCallback func(string)
}

// Server defines the interface that all Minecraft server types must implement.
// Each server type (vanilla, paper, fabric, forge, etc.) implements this interface.
type Server interface {
	// Name returns the server type name (e.g., "vanilla", "paper", "fabric").
	Name() string

	// DisplayName returns a human-friendly name for the server type.
	DisplayName() string

	// Description returns a brief description of the server type.
	Description() string

	// SupportsModding returns whether this server type supports mods/plugins.
	SupportsModding() bool

	// ModType returns the mod/plugin type (e.g., "plugin", "mod", "").
	ModType() string

	// FetchVersions retrieves available Minecraft versions for this server type.
	FetchVersions(ctx context.Context) ([]VersionInfo, error)

	// GetDownloadInfo returns the download information for a specific version.
	GetDownloadInfo(ctx context.Context, version string) (*DownloadInfo, error)

	// RequiredJava returns the Java requirements for a specific Minecraft version.
	RequiredJava(version string) JavaRequirement

	// Download downloads the server JAR for the given world configuration.
	Download(ctx context.Context, w *World) error

	// Setup performs initial setup for the server (first run, EULA, etc.).
	Setup(ctx context.Context, w *World) error

	// Start starts the server for the given world.
	Start(ctx context.Context, w *World) error

	// Stop gracefully stops the server for the given world.
	Stop(ctx context.Context, w *World) error

	// Update updates the server to a new version.
	Update(ctx context.Context, w *World, targetVersion string) error
}
