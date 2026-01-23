// Package paths provides cross-platform path management for MineWorker.
package paths

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/neuronexul/mineworker-go/internal/config"
)

// Paths holds the resolved paths for the application.
type Paths struct {
	// Base directory: ~/.mcworker on Linux/Mac, %USERPROFILE%\.mcworker on Windows
	BaseDir string

	// Java installations: {BaseDir}/java/
	JavaDir string

	// Worlds directory (default location for new worlds)
	WorldsDir string

	// Logs directory
	LogsDir string

	// Config file: {BaseDir}/config.json
	ConfigFile string
}

// GetPaths returns paths using values from config, falling back to defaults.
func GetPaths() (*Paths, error) {
	defaults, err := defaultPaths()
	if err != nil {
		return nil, err
	}

	// Load config (returns default config if file doesn't exist)
	cfg, err := config.Load(defaults.ConfigFile)
	if err != nil {
		// If config loading fails, just use defaults
		return defaults, nil
	}

	// Apply config values with fallback to defaults
	if cfg.Base.WorldsDir != "" {
		defaults.WorldsDir = cfg.Base.WorldsDir
	}
	if cfg.Base.JavaDir != "" {
		defaults.JavaDir = cfg.Base.JavaDir
	}

	return defaults, nil
}

// DefaultPaths returns the default paths for the current platform.
// Deprecated: Use GetPaths() instead which includes config values.
// func DefaultPaths() (*Paths, error) {
// 	return defaultPaths()
// }

// defaultPaths returns the default paths for the current platform.
func defaultPaths() (*Paths, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	baseDir := filepath.Join(homeDir, ".mcworker")

	return &Paths{
		BaseDir:    baseDir,
		JavaDir:    filepath.Join(baseDir, "java"),
		WorldsDir:  filepath.Join(homeDir, "worlds"),
		LogsDir:    filepath.Join(baseDir, "logs"),
		ConfigFile: filepath.Join(baseDir, "config.json"),
	}, nil
}

// EnsureDirectories creates all required directories.
func (p *Paths) EnsureDirectories() error {
	dirs := []string{
		p.BaseDir,
		p.JavaDir,
		p.WorldsDir,
		p.LogsDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

// GetJavaInstallDir returns the directory for a specific Java installation.
// Format: {JavaDir}/{vendor}-{version}/ (e.g., temurin-17)
func (p *Paths) GetJavaInstallDir(vendor string, version int) string {
	return filepath.Join(p.JavaDir, javaFolderName(vendor, version))
}

// GetJavaBinaryPath returns the path to the java binary for a specific installation.
// On Windows: {install_dir}/bin/java.exe
// On Linux/Mac: {install_dir}/bin/java
func (p *Paths) GetJavaBinaryPath(vendor string, version int) string {
	installDir := p.GetJavaInstallDir(vendor, version)
	binName := "java"
	if runtime.GOOS == "windows" {
		binName = "java.exe"
	}
	return filepath.Join(installDir, "bin", binName)
}

// javaFolderName generates a consistent folder name for Java installations.
func javaFolderName(vendor string, version int) string {
	return filepath.Clean(vendor + "-" + itoa(version))
}

// itoa converts int to string without importing strconv in the simple case.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	return s
}

// IsWindows returns true if running on Windows.
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// IsLinux returns true if running on Linux.
func IsLinux() bool {
	return runtime.GOOS == "linux"
}

// IsMac returns true if running on macOS.
func IsMac() bool {
	return runtime.GOOS == "darwin"
}

// ScriptExtension returns the appropriate script extension for the platform.
func ScriptExtension() string {
	if IsWindows() {
		return ".bat"
	}
	return ".sh"
}

// ExecutableExtension returns the extension for executables on the platform.
func ExecutableExtension() string {
	if IsWindows() {
		return ".exe"
	}
	return ""
}
