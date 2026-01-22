// Package session provides session management for running Minecraft servers.
package session

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

// ForegroundProvider runs servers in the foreground (or as child processes).
// This is the fallback provider when tmux/screen are not available.
type ForegroundProvider struct {
	sessions map[string]*ForegroundSession
	mu       sync.Mutex
}

// NewForegroundProvider creates a new foreground provider.
func NewForegroundProvider() *ForegroundProvider {
	return &ForegroundProvider{
		sessions: make(map[string]*ForegroundSession),
	}
}

// Name returns the provider name.
func (p *ForegroundProvider) Name() string {
	return "foreground"
}

// Available always returns true - foreground sessions are always available.
func (p *ForegroundProvider) Available() bool {
	return true
}

// CreateSession creates a new foreground session.
func (p *ForegroundProvider) CreateSession(name string) (Session, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.sessions[name]; exists {
		return nil, fmt.Errorf("session %s already exists", name)
	}

	session := &ForegroundSession{
		name:     name,
		provider: p,
		logs:     make([]string, 0, 1000),
		logChan:  make(chan string, 100),
	}
	p.sessions[name] = session

	return session, nil
}

// GetSession gets an existing foreground session by name.
func (p *ForegroundProvider) GetSession(name string) (Session, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	session, exists := p.sessions[name]
	if !exists {
		return nil, ErrSessionNotFound
	}
	return session, nil
}

// ListSessions lists all foreground sessions.
func (p *ForegroundProvider) ListSessions() ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	names := make([]string, 0, len(p.sessions))
	for name := range p.sessions {
		names = append(names, name)
	}
	return names, nil
}

func (p *ForegroundProvider) removeSession(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.sessions, name)
}

// ForegroundSession runs a server as a child process.
type ForegroundSession struct {
	name     string
	provider *ForegroundProvider
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	running  bool
	logs     []string
	logChan  chan string
	mu       sync.Mutex
}

// Name returns the session name.
func (s *ForegroundSession) Name() string {
	return s.name
}

// Start starts the command in the foreground.
func (s *ForegroundSession) Start(cmd []string, workDir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("session already running")
	}

	if len(cmd) == 0 {
		return fmt.Errorf("no command specified")
	}

	s.cmd = exec.Command(cmd[0], cmd[1:]...)
	s.cmd.Dir = workDir

	// Get stdin pipe
	stdin, err := s.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdin pipe: %w", err)
	}
	s.stdin = stdin

	// Get stdout and stderr pipes
	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	stderr, err := s.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Start the process
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start process: %w", err)
	}

	s.running = true

	// Read stdout
	go s.readOutput(stdout)
	go s.readOutput(stderr)

	// Wait for process to exit
	go func() {
		s.cmd.Wait()
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
		close(s.logChan)
	}()

	return nil
}

// readOutput reads from a reader and appends to logs.
func (s *ForegroundSession) readOutput(r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		s.mu.Lock()
		s.logs = append(s.logs, line)
		// Keep last 1000 lines
		if len(s.logs) > 1000 {
			s.logs = s.logs[len(s.logs)-1000:]
		}
		s.mu.Unlock()

		// Try to send to channel (non-blocking)
		select {
		case s.logChan <- line:
		default:
		}

		// Also print to stdout for debugging
		fmt.Fprintln(os.Stderr, "["+s.name+"]", line)
	}
}

// Stop gracefully stops the server.
func (s *ForegroundSession) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.stdin == nil {
		return nil
	}

	// Send "stop" command to Minecraft
	_, err := s.stdin.Write([]byte("stop\n"))
	return err
}

// Kill forcefully terminates the session.
func (s *ForegroundSession) Kill() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd == nil || s.cmd.Process == nil {
		return nil
	}

	err := s.cmd.Process.Kill()
	s.running = false
	s.provider.removeSession(s.name)
	return err
}

// IsRunning checks if the session is running.
func (s *ForegroundSession) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// SendCommand sends a command to the session.
func (s *ForegroundSession) SendCommand(command string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.stdin == nil {
		return ErrSessionNotRunning
	}

	_, err := s.stdin.Write([]byte(command + "\n"))
	return err
}

// GetLogs returns the last n lines from the session.
func (s *ForegroundSession) GetLogs(lines int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if lines <= 0 || lines > len(s.logs) {
		lines = len(s.logs)
	}

	start := len(s.logs) - lines
	result := make([]string, lines)
	copy(result, s.logs[start:])
	return result, nil
}

// StreamLogs returns a channel for live log streaming.
func (s *ForegroundSession) StreamLogs() (<-chan string, error) {
	// Return a new channel that receives from the main log channel
	out := make(chan string, 100)
	go func() {
		for line := range s.logChan {
			out <- line
		}
		close(out)
	}()
	return out, nil
}
