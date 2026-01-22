// Package java provides Java installation management for MineWorker.
package java

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	utils "github.com/neuronexul/mineworker-go/internal/utils"
)

// Manager handles Java installation resolution and management.
type Manager struct {
	paths     *utils.Paths
	installer *Installer
	mu        sync.Mutex
}

// NewManager creates a new Java manager.
func NewManager(paths *utils.Paths) *Manager {
	return &Manager{
		paths:     paths,
		installer: NewInstaller(paths),
	}
}

// Requirement specifies Java version requirements.
type Requirement struct {
	MinVersion int    // Minimum Java version required (e.g., 8, 17, 21)
	MaxVersion int    // Maximum supported Java version (0 = no maximum)
	Vendor     string // Preferred vendor (e.g., "temurin", "graalvm")
}

// Installation represents an installed Java runtime.
type Installation struct {
	Version    int
	Vendor     string
	Path       string // Absolute path to java binary
	InstallDir string // Directory containing the installation
}

// Resolve finds or installs a Java runtime that satisfies the requirement.
// It returns the absolute path to the java binary.
func (m *Manager) Resolve(ctx context.Context, req Requirement, progress func(msg string)) (*Installation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Default vendor
	if req.Vendor == "" {
		req.Vendor = "temurin"
	}

	// Default version based on requirement
	version := req.MinVersion
	if version == 0 {
		version = 17 // Default to Java 17
	}

	// Check if already installed
	installDir := m.paths.GetJavaInstallDir(req.Vendor, version)
	binaryPath := m.paths.GetJavaBinaryPath(req.Vendor, version)

	if _, err := os.Stat(binaryPath); err == nil {
		if progress != nil {
			progress("Found existing Java installation")
		}
		return &Installation{
			Version:    version,
			Vendor:     req.Vendor,
			Path:       binaryPath,
			InstallDir: installDir,
		}, nil
	}

	// Need to install
	if progress != nil {
		progress("Java not found, downloading...")
	}

	if err := m.installer.Install(ctx, version, req.Vendor, progress); err != nil {
		return nil, err
	}

	// Verify installation
	if _, err := os.Stat(binaryPath); err != nil {
		return nil, errors.New("java installation completed but binary not found")
	}

	return &Installation{
		Version:    version,
		Vendor:     req.Vendor,
		Path:       binaryPath,
		InstallDir: installDir,
	}, nil
}

// ListInstalled returns all installed Java runtimes.
func (m *Manager) ListInstalled() ([]Installation, error) {
	var installations []Installation

	entries, err := os.ReadDir(m.paths.JavaDir)
	if err != nil {
		if os.IsNotExist(err) {
			return installations, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Parse folder name (e.g., "temurin-17")
		vendor, version := parseJavaFolder(entry.Name())
		if vendor == "" {
			continue
		}

		binaryPath := m.paths.GetJavaBinaryPath(vendor, version)
		if _, err := os.Stat(binaryPath); err == nil {
			installations = append(installations, Installation{
				Version:    version,
				Vendor:     vendor,
				Path:       binaryPath,
				InstallDir: filepath.Join(m.paths.JavaDir, entry.Name()),
			})
		}
	}

	return installations, nil
}

// parseJavaFolder parses a folder name like "temurin-17" into vendor and version.
func parseJavaFolder(name string) (string, int) {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '-' {
			vendor := name[:i]
			versionStr := name[i+1:]
			var version int
			for _, c := range versionStr {
				if c >= '0' && c <= '9' {
					version = version*10 + int(c-'0')
				} else {
					return "", 0
				}
			}
			return vendor, version
		}
	}
	return "", 0
}

// GetPlatformInfo returns the current platform information for downloads.
func GetPlatformInfo() (os string, arch string) {
	os = runtime.GOOS
	arch = runtime.GOARCH

	// Map Go arch names to Adoptium names
	switch arch {
	case "amd64":
		arch = "x64"
	case "386":
		arch = "x32"
	case "arm64":
		arch = "aarch64"
	}

	return os, arch
}
