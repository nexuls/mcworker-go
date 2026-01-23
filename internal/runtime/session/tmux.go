// Package session provides session management for running Minecraft servers.
package session

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"github.com/neuronexul/mineworker-go/internal/config"
)

// TmuxProvider manages tmux sessions.
type TmuxProvider struct {
	mu            sync.Mutex
	sessionPrefix string
}

// NewTmuxProvider creates a new tmux provider.
func NewTmuxProvider(cfg *config.Config) *TmuxProvider {
	prefix := "mc-" // default prefix
	if cfg != nil && cfg.Session.SessionPrefix != "" {
		prefix = cfg.Session.SessionPrefix
	}
	return &TmuxProvider{
		sessionPrefix: prefix,
	}
}

// Name returns the provider name.
func (p *TmuxProvider) Name() string {
	return "tmux"
}

// Available checks if tmux is installed.
func (p *TmuxProvider) Available() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

// CreateSession creates a new tmux session.
// The session name will be prefixed with the configured session prefix.
func (p *TmuxProvider) CreateSession(name string) (Session, error) {
	if !p.Available() {
		return nil, ErrProviderUnavailable
	}
	return &TmuxSession{
		name: p.sessionPrefix + name,
	}, nil
}

// GetSession gets an existing tmux session by name.
// The name should be the base name without the prefix.
func (p *TmuxProvider) GetSession(name string) (Session, error) {
	if !p.Available() {
		return nil, ErrProviderUnavailable
	}

	fullName := p.sessionPrefix + name

	// Check if session exists
	cmd := exec.Command("tmux", "has-session", "-t", fullName)
	if err := cmd.Run(); err != nil {
		return nil, ErrSessionNotFound
	}

	return &TmuxSession{
		name:    fullName,
		running: true,
	}, nil
}

// ListSessions lists all tmux sessions managed by this provider.
// Only returns sessions that match the configured prefix.
func (p *TmuxProvider) ListSessions() ([]string, error) {
	if !p.Available() {
		return nil, ErrProviderUnavailable
	}

	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	output, err := cmd.Output()
	if err != nil {
		// No sessions is not an error
		return []string{}, nil
	}

	allSessions := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(allSessions) == 1 && allSessions[0] == "" {
		return []string{}, nil
	}

	// Filter sessions that match our prefix and strip the prefix
	var sessions []string
	for _, s := range allSessions {
		if strings.HasPrefix(s, p.sessionPrefix) {
			sessions = append(sessions, strings.TrimPrefix(s, p.sessionPrefix))
		}
	}
	return sessions, nil
}

// TmuxSession represents a tmux session.
type TmuxSession struct {
	name       string
	running    bool
	mu         sync.Mutex
	logChannel chan string
}

// Name returns the session name.
func (s *TmuxSession) Name() string {
	return s.name
}

// Start starts a command in the tmux session.
func (s *TmuxSession) Start(cmd []string, workDir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create a new tmux session with the command
	// tmux new-session -d -s <name> -c <workdir> <command>
	fullCmd := strings.Join(cmd, " ")

	tmuxArgs := []string{
		"new-session",
		"-d",
		"-s", s.name,
		"-c", workDir,
		fullCmd,
	}

	tmuxCmd := exec.Command("tmux", tmuxArgs...)
	if err := tmuxCmd.Run(); err != nil {
		return fmt.Errorf("failed to create tmux session: %w", err)
	}

	s.running = true
	return nil
}

// Stop gracefully stops the server by sending "stop" command.
func (s *TmuxSession) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	// Send "stop" command to Minecraft server
	if err := s.sendKeys("stop"); err != nil {
		return err
	}

	return nil
}

// Kill forcefully terminates the session.
func (s *TmuxSession) Kill() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cmd := exec.Command("tmux", "kill-session", "-t", s.name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to kill tmux session: %w", err)
	}

	s.running = false
	return nil
}

// IsRunning checks if the session is running.
func (s *TmuxSession) IsRunning() bool {
	cmd := exec.Command("tmux", "has-session", "-t", s.name)
	return cmd.Run() == nil
}

// SendCommand sends a command to the session.
func (s *TmuxSession) SendCommand(command string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sendKeys(command)
}

// sendKeys sends keys to the tmux session (must hold lock).
func (s *TmuxSession) sendKeys(command string) error {
	// tmux send-keys -t <session> "<command>" Enter
	cmd := exec.Command("tmux", "send-keys", "-t", s.name, command, "Enter")
	return cmd.Run()
}

// GetLogs returns the last n lines from the session.
func (s *TmuxSession) GetLogs(lines int) ([]string, error) {
	// Capture pane content
	// tmux capture-pane -t <session> -p -S -<lines>
	cmd := exec.Command("tmux", "capture-pane", "-t", s.name, "-p", "-S", fmt.Sprintf("-%d", lines))
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to capture tmux pane: %w", err)
	}

	logLines := strings.Split(string(output), "\n")
	// Remove empty trailing lines
	for len(logLines) > 0 && logLines[len(logLines)-1] == "" {
		logLines = logLines[:len(logLines)-1]
	}

	return logLines, nil
}

// StreamLogs returns a channel for live log streaming.
func (s *TmuxSession) StreamLogs() (<-chan string, error) {
	if !s.IsRunning() {
		return nil, ErrSessionNotRunning
	}

	logChan := make(chan string, 100)

	go func() {
		defer close(logChan)

		// Use tmux pipe-pane to stream output
		// This is a simplified implementation - a full implementation would use a named pipe
		cmd := exec.Command("tmux", "capture-pane", "-t", s.name, "-p", "-e")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return
		}

		if err := cmd.Start(); err != nil {
			return
		}

		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			logChan <- scanner.Text()
		}

		cmd.Wait()
	}()

	return logChan, nil
}
