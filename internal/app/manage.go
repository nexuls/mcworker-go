// Package app provides application-level orchestration for MineWorker.
package app

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"
	"time"

	"github.com/neuronexul/mcworker/internal/config"
	"github.com/neuronexul/mcworker/internal/domain/world"
	"github.com/neuronexul/mcworker/internal/runtime/session"
	"github.com/neuronexul/mcworker/internal/utils"
)

// ServerStatus represents the current status of the Minecraft server.
type ServerStatus string

const (
	StatusOnline   ServerStatus = "Online"
	StatusOffline  ServerStatus = "Offline"
	StatusStarting ServerStatus = "Starting"
	StatusStopping ServerStatus = "Stopping"
)

// StatusData holds real-time status information about the world.
type StatusData struct {
	Status       ServerStatus
	PlayerCount  int
	MaxPlayers   int
	DiskUsage    string // Human-readable, e.g., "1.2 GB"
	DiskUsageRaw int64  // Bytes
}

// PlayerData holds information about a player.
type PlayerData struct {
	UUID       string
	Name       string
	Online     bool
	GameMode   int
	LastPlayed time.Time
	PosX       float64
	PosY       float64
	PosZ       float64
}

// WorldManager handles all runtime operations for a single world.
type WorldManager struct {
	world   *world.World
	cfg     *config.Config
	session session.Session

	provider session.Provider
	mu       sync.RWMutex

	// Log streaming
	logChan   chan string
	logCancel context.CancelFunc
}

// NewWorldManager creates a new WorldManager for a given world.
func NewWorldManager(w *world.World, cfg *config.Config) *WorldManager {
	return &WorldManager{
		world:    w,
		cfg:      cfg,
		provider: session.DefaultProvider(cfg),
	}
}

// GetWorld returns the managed world.
func (m *WorldManager) GetWorld() *world.World {
	return m.world
}

// StartWorld starts the Minecraft server in a tmux session.
func (m *WorldManager) StartWorld(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already running
	existingSession, err := m.provider.GetSession(m.world.Name)
	if err == nil && existingSession.IsRunning() {
		m.session = existingSession
		return fmt.Errorf("server is already running")
	}

	// Create new session
	sess, err := m.provider.CreateSession(m.world.Name)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	// Build the start command
	cmd := m.buildStartCommand()

	if err := sess.Start(cmd, m.world.Path); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	m.session = sess
	return nil
}

// StopWorld gracefully stops the Minecraft server.
func (m *WorldManager) StopWorld(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.session == nil {
		// Try to get existing session
		sess, err := m.provider.GetSession(m.world.Name)
		if err != nil {
			return fmt.Errorf("server is not running")
		}
		m.session = sess
	}

	if !m.session.IsRunning() {
		m.session = nil
		return fmt.Errorf("server is not running")
	}

	if err := m.session.Stop(); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	// Give it a moment to stop gracefully
	time.Sleep(2 * time.Second)

	// Force kill if still running
	if m.session.IsRunning() {
		if err := m.session.Kill(); err != nil {
			return fmt.Errorf("failed to kill server: %w", err)
		}
	}

	m.session = nil
	return nil
}

// RestartWorld restarts the Minecraft server.
func (m *WorldManager) RestartWorld(ctx context.Context) error {
	if err := m.StopWorld(ctx); err != nil {
		// If stop fails because not running, that's okay for restart
		if err.Error() != "server is not running" {
			return err
		}
	}

	// Wait a bit before restarting
	time.Sleep(1 * time.Second)

	return m.StartWorld(ctx)
}

// SendCommand sends a command to the Minecraft server console.
func (m *WorldManager) SendCommand(cmd string) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.session == nil {
		sess, err := m.provider.GetSession(m.world.Name)
		if err != nil {
			return fmt.Errorf("server is not running")
		}
		m.session = sess
	}

	if !m.session.IsRunning() {
		return fmt.Errorf("server is not running")
	}

	return m.session.SendCommand(cmd)
}

// GetStatus returns the current status of the world.
func (m *WorldManager) GetStatus(ctx context.Context) StatusData {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := StatusData{
		Status:     StatusOffline,
		MaxPlayers: m.world.MaxPlayers,
	}

	// Check session status
	sess, err := m.provider.GetSession(m.world.Name)
	if err == nil && sess.IsRunning() {
		status.Status = StatusOnline

		// Try to get player info via SLP
		slpData, err := utils.ServerListPing(m.world.Port)
		if err == nil {
			status.PlayerCount = slpData.OnlinePlayers
			status.MaxPlayers = slpData.MaxPlayers
		}
	}

	// Calculate disk usage
	diskBytes := m.calculateDiskUsage()
	status.DiskUsageRaw = diskBytes
	status.DiskUsage = formatBytes(diskBytes)

	return status
}

// GetLogs returns the last n lines of server logs.
func (m *WorldManager) GetLogs(lines int) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sess, err := m.provider.GetSession(m.world.Name)
	if err != nil {
		return nil, fmt.Errorf("server is not running")
	}

	return sess.GetLogs(lines)
}

// StreamLogs returns a channel that streams log lines.
func (m *WorldManager) StreamLogs() (<-chan string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, err := m.provider.GetSession(m.world.Name)
	if err != nil {
		return nil, fmt.Errorf("server is not running")
	}

	return sess.StreamLogs()
}

// GetPlayerList returns all known players (online and offline).
func (m *WorldManager) GetPlayerList(ctx context.Context) ([]PlayerData, error) {
	var players []PlayerData

	// Get online players via SLP
	slpData, err := utils.ServerListPing(m.world.Port)
	if err == nil {
		for _, p := range slpData.Players {
			players = append(players, PlayerData{
				UUID:   p.UUID,
				Name:   p.Name,
				Online: true,
			})
		}
	}

	// Get offline player data from NBT files
	playerDataDir := filepath.Join(m.world.Path, "world", "playerdata")
	nbtPlayers, err := utils.ReadAllPlayerData(playerDataDir)
	if err == nil {
		// Merge with online players
		onlineUUIDs := make(map[string]bool)
		for _, p := range players {
			onlineUUIDs[p.UUID] = true
		}

		for _, np := range nbtPlayers {
			if !onlineUUIDs[np.UUID] {
				players = append(players, PlayerData{
					UUID:       np.UUID,
					Name:       np.Name,
					Online:     false,
					GameMode:   np.GameMode,
					LastPlayed: np.LastPlayed,
					PosX:       np.PosX,
					PosY:       np.PosY,
					PosZ:       np.PosZ,
				})
			} else {
				// Update online player with NBT data
				for i, p := range players {
					if p.UUID == np.UUID {
						players[i].GameMode = np.GameMode
						players[i].PosX = np.PosX
						players[i].PosY = np.PosY
						players[i].PosZ = np.PosZ
						break
					}
				}
			}
		}
	}

	return players, nil
}

// IsRunning returns whether the server is currently running.
func (m *WorldManager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sess, err := m.provider.GetSession(m.world.Name)
	if err != nil {
		return false
	}
	return sess.IsRunning()
}

// buildStartCommand builds the Java command to start the server.
func (m *WorldManager) buildStartCommand() []string {
	javaPath := m.world.JavaPath
	if javaPath == "" {
		javaPath = "java" // Fallback to system Java
	}

	return []string{
		javaPath,
		fmt.Sprintf("-Xms%s", m.world.MinRAM),
		fmt.Sprintf("-Xmx%s", m.world.MaxRAM),
		"-jar",
		m.world.ServerJar,
		"nogui",
	}
}

// calculateDiskUsage calculates the total disk space used by the world.
func (m *WorldManager) calculateDiskUsage() int64 {
	var totalSize int64

	filepath.WalkDir(m.world.Path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip errors
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err == nil {
				totalSize += info.Size()
			}
		}
		return nil
	})

	return totalSize
}

// formatBytes converts bytes to a human-readable string.
func formatBytes(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
