// Package session provides session management for running Minecraft servers.
package session

import (
	"errors"

	"github.com/neuronexul/mineworker-go/internal/config"
)

var (
	// ErrSessionNotFound is returned when a session cannot be found.
	ErrSessionNotFound = errors.New("session not found")

	// ErrSessionNotRunning is returned when trying to interact with a non-running session.
	ErrSessionNotRunning = errors.New("session is not running")

	// ErrProviderUnavailable is returned when a session provider is not available on the system.
	ErrProviderUnavailable = errors.New("session provider is not available")
)

// Session represents a running server session.
type Session interface {
	// Name returns the session name.
	Name() string

	// Start starts the session with the given command.
	// cmd is the full command including arguments.
	// workDir is the working directory for the command.
	Start(cmd []string, workDir string) error

	// Stop gracefully stops the session.
	// It sends a "stop" command to Minecraft server if possible.
	Stop() error

	// Kill forcefully terminates the session.
	Kill() error

	// IsRunning returns true if the session is currently running.
	IsRunning() bool

	// SendCommand sends a command to the session's stdin.
	SendCommand(cmd string) error

	// GetLogs returns the last n lines from the session output.
	GetLogs(lines int) ([]string, error)

	// Attach returns a reader for live log streaming.
	// This is optional and may return an error if not supported.
	StreamLogs() (<-chan string, error)
}

// Provider creates sessions of a specific type.
type Provider interface {
	// Name returns the provider name (e.g., "tmux", "screen", "foreground").
	Name() string

	// Available returns true if this provider can be used on the current system.
	Available() bool

	// CreateSession creates a new session with the given name.
	CreateSession(name string) (Session, error)

	// GetSession gets an existing session by name.
	GetSession(name string) (Session, error)

	// ListSessions lists all sessions managed by this provider.
	ListSessions() ([]string, error)
}

// DefaultProvider returns the best available provider for the current system.
// Priority: tmux > screen > foreground
func DefaultProvider(cfg *config.Config) Provider {
	// Try tmux first
	tmux := NewTmuxProvider(cfg)
	if tmux.Available() {
		return tmux
	}

	// Fallback to foreground (always available)
	return NewForegroundProvider()
}
