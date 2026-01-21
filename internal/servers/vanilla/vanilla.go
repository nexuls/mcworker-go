// Package vanilla implements the vanilla Minecraft server type.
package vanilla

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/neuronexul/mineworker-go/internal/domain/server"
)

const (
	// Mojang's version manifest URL
	versionManifestURL = "https://launchermeta.mojang.com/mc/game/version_manifest_v2.json"
)

// versionManifest represents the Mojang version manifest structure.
type versionManifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []versionEntry `json:"versions"`
}

// versionEntry represents a single version in the manifest.
type versionEntry struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	Time        string `json:"time"`
	ReleaseTime string `json:"releaseTime"`
}

// versionDetails represents the detailed version info from individual version URL.
type versionDetails struct {
	ID        string `json:"id"`
	Downloads struct {
		Server struct {
			SHA1 string `json:"sha1"`
			Size int64  `json:"size"`
			URL  string `json:"url"`
		} `json:"server"`
	} `json:"downloads"`
	JavaVersion struct {
		Component    string `json:"component"`
		MajorVersion int    `json:"majorVersion"`
	} `json:"javaVersion"`
}

// VanillaServer implements the Server interface for vanilla Minecraft servers.
type VanillaServer struct {
	httpClient *http.Client
}

// New creates a new VanillaServer instance.
func New() *VanillaServer {
	return &VanillaServer{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the server type identifier.
func (s *VanillaServer) Name() string {
	return "vanilla"
}

// DisplayName returns a human-friendly name.
func (s *VanillaServer) DisplayName() string {
	return "Vanilla"
}

// Description returns a brief description of the server type.
func (s *VanillaServer) Description() string {
	return "Official Minecraft server from Mojang. Pure vanilla experience without modifications."
}

// SupportsModding returns whether this server type supports mods.
func (s *VanillaServer) SupportsModding() bool {
	return false
}

// ModType returns the mod type (empty for vanilla).
func (s *VanillaServer) ModType() string {
	return ""
}

// FetchVersions retrieves available Minecraft versions from Mojang.
func (s *VanillaServer) FetchVersions(ctx context.Context) ([]server.VersionInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionManifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching version manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var manifest versionManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decoding manifest: %w", err)
	}

	versions := make([]server.VersionInfo, 0, len(manifest.Versions))
	for _, v := range manifest.Versions {
		versions = append(versions, server.VersionInfo{
			ID:          v.ID,
			Type:        v.Type,
			ReleaseTime: v.ReleaseTime,
			URL:         v.URL,
		})
	}

	return versions, nil
}

// GetDownloadInfo returns download information for a specific version.
func (s *VanillaServer) GetDownloadInfo(ctx context.Context, version string) (*server.DownloadInfo, error) {
	// First, get the version manifest to find the URL for the specific version
	versions, err := s.FetchVersions(ctx)
	if err != nil {
		return nil, err
	}

	var versionURL string
	for _, v := range versions {
		if v.ID == version {
			versionURL = v.URL
			break
		}
	}

	if versionURL == "" {
		return nil, fmt.Errorf("version %q not found", version)
	}

	// Fetch the version details
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching version details: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var details versionDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		return nil, fmt.Errorf("decoding version details: %w", err)
	}

	if details.Downloads.Server.URL == "" {
		return nil, fmt.Errorf("no server download available for version %q", version)
	}

	return &server.DownloadInfo{
		URL:      details.Downloads.Server.URL,
		SHA1:     details.Downloads.Server.SHA1,
		Size:     details.Downloads.Server.Size,
		Filename: fmt.Sprintf("minecraft_server.%s.jar", version),
	}, nil
}

// RequiredJava returns the Java requirements for a specific Minecraft version.
func (s *VanillaServer) RequiredJava(version string) server.JavaRequirement {
	// Parse the version to determine Java requirements
	// Minecraft version Java requirements:
	// - 1.20.5+ requires Java 21
	// - 1.18+ requires Java 17
	// - 1.17+ requires Java 16
	// - 1.12+ requires Java 8
	// - Earlier versions require Java 8

	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		// Default to Java 8 for unknown versions
		return server.JavaRequirement{MinVersion: 8, Vendor: "temurin"}
	}

	var majorVersion, minorVersion int
	fmt.Sscanf(parts[0], "%d", &majorVersion)
	fmt.Sscanf(parts[1], "%d", &minorVersion)

	var patchVersion int
	if len(parts) >= 3 {
		fmt.Sscanf(parts[2], "%d", &patchVersion)
	}

	switch {
	case majorVersion >= 2:
		// Future versions, assume Java 21
		return server.JavaRequirement{MinVersion: 21, Vendor: "temurin"}
	case majorVersion == 1 && minorVersion >= 20 && patchVersion >= 5:
		return server.JavaRequirement{MinVersion: 21, Vendor: "temurin"}
	case majorVersion == 1 && minorVersion >= 18:
		return server.JavaRequirement{MinVersion: 17, Vendor: "temurin"}
	case majorVersion == 1 && minorVersion >= 17:
		return server.JavaRequirement{MinVersion: 16, Vendor: "temurin"}
	default:
		return server.JavaRequirement{MinVersion: 8, Vendor: "temurin"}
	}
}

// Download downloads the server JAR for the given world.
func (s *VanillaServer) Download(ctx context.Context, w *server.World) error {
	downloadInfo, err := s.GetDownloadInfo(ctx, w.MinecraftVersion)
	if err != nil {
		return fmt.Errorf("getting download info: %w", err)
	}

	jarPath := filepath.Join(w.Path, downloadInfo.Filename)

	// Check if file already exists
	if _, err := os.Stat(jarPath); err == nil {
		// TODO: Verify checksum before skipping
		return nil
	}

	// Download the server JAR
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadInfo.URL, nil)
	if err != nil {
		return fmt.Errorf("creating download request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("downloading server jar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Create the directory if it doesn't exist
	if err := os.MkdirAll(w.Path, 0755); err != nil {
		return fmt.Errorf("creating world directory: %w", err)
	}

	// Create the file
	file, err := os.Create(jarPath)
	if err != nil {
		return fmt.Errorf("creating jar file: %w", err)
	}
	defer file.Close()

	// Copy the content
	if _, err := io.Copy(file, resp.Body); err != nil {
		os.Remove(jarPath) // Clean up on failure
		return fmt.Errorf("writing jar file: %w", err)
	}

	// Update the world's server JAR path
	w.ServerJar = downloadInfo.Filename

	return nil
}

// Setup performs initial server setup.
func (s *VanillaServer) Setup(ctx context.Context, w *server.World) error {
	if w.ServerJar == "" {
		return fmt.Errorf("server JAR not set - download first")
	}

	jarPath := filepath.Join(w.Path, w.ServerJar)
	if _, err := os.Stat(jarPath); os.IsNotExist(err) {
		return fmt.Errorf("server JAR not found: %s", jarPath)
	}

	// Accept EULA
	eulaPath := filepath.Join(w.Path, "eula.txt")
	eulaContent := "# Generated by mcworker\neula=true\n"
	if err := os.WriteFile(eulaPath, []byte(eulaContent), 0644); err != nil {
		return fmt.Errorf("writing eula.txt: %w", err)
	}

	// Create server.properties if it doesn't exist
	propsPath := filepath.Join(w.Path, "server.properties")
	if _, err := os.Stat(propsPath); os.IsNotExist(err) {
		props := s.defaultServerProperties(w)
		if err := os.WriteFile(propsPath, []byte(props), 0644); err != nil {
			return fmt.Errorf("writing server.properties: %w", err)
		}
	}

	return nil
}

// defaultServerProperties returns default server.properties content.
func (s *VanillaServer) defaultServerProperties(w *server.World) string {
	// Apply defaults
	port := w.Port
	if port == 0 {
		port = 25565
	}
	maxPlayers := w.MaxPlayers
	if maxPlayers == 0 {
		maxPlayers = 20
	}
	viewDistance := w.ViewDistance
	if viewDistance == 0 {
		viewDistance = 10
	}
	difficulty := w.Difficulty
	if difficulty == "" {
		difficulty = "normal"
	}
	gamemode := w.Gamemode
	if gamemode == "" {
		gamemode = "survival"
	}
	motd := w.Motd
	if motd == "" {
		motd = "A Minecraft Server"
	}

	// Boolean conversions
	onlineMode := boolToString(w.OnlineMode)
	pvp := boolToString(w.PVP)
	allowFlight := boolToString(w.AllowFlight)

	return fmt.Sprintf(`# Minecraft server properties
# Generated by mcworker
server-port=%d
motd=%s
max-players=%d
online-mode=%s
difficulty=%s
gamemode=%s
level-name=world
view-distance=%d
simulation-distance=%d
pvp=%s
allow-flight=%s
spawn-protection=%d
`, port, motd, maxPlayers, onlineMode, difficulty, gamemode, viewDistance, viewDistance, pvp, allowFlight, w.SpawnProtection)
}

// boolToString converts a bool to "true" or "false" string.
func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Start starts the server.
func (s *VanillaServer) Start(ctx context.Context, w *server.World) error {
	if w.ServerJar == "" {
		return fmt.Errorf("server JAR not set")
	}

	jarPath := filepath.Join(w.Path, w.ServerJar)
	if _, err := os.Stat(jarPath); os.IsNotExist(err) {
		return fmt.Errorf("server JAR not found: %s", jarPath)
	}

	// Build the command
	javaArgs := s.buildJavaArgs(w)
	args := append(javaArgs, "-jar", w.ServerJar, "nogui")

	cmd := exec.CommandContext(ctx, "java", args...)
	cmd.Dir = w.Path
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Start()
}

// buildJavaArgs builds the Java command-line arguments.
func (s *VanillaServer) buildJavaArgs(w *server.World) []string {
	args := []string{}

	// Memory settings
	minRAM := w.MinRAM
	if minRAM == "" {
		minRAM = "1G"
	}
	maxRAM := w.MaxRAM
	if maxRAM == "" {
		maxRAM = "2G"
	}

	args = append(args, fmt.Sprintf("-Xms%s", minRAM))
	args = append(args, fmt.Sprintf("-Xmx%s", maxRAM))

	// Add performance flags
	args = append(args, "-XX:+UseG1GC")
	args = append(args, "-XX:+ParallelRefProcEnabled")
	args = append(args, "-XX:MaxGCPauseMillis=200")
	args = append(args, "-XX:+UnlockExperimentalVMOptions")
	args = append(args, "-XX:+DisableExplicitGC")
	args = append(args, "-XX:G1NewSizePercent=30")
	args = append(args, "-XX:G1MaxNewSizePercent=40")
	args = append(args, "-XX:G1HeapRegionSize=8M")
	args = append(args, "-XX:G1ReservePercent=20")
	args = append(args, "-XX:G1HeapWastePercent=5")
	args = append(args, "-XX:G1MixedGCCountTarget=4")
	args = append(args, "-XX:InitiatingHeapOccupancyPercent=15")
	args = append(args, "-XX:G1MixedGCLiveThresholdPercent=90")
	args = append(args, "-XX:G1RSetUpdatingPauseTimePercent=5")
	args = append(args, "-XX:SurvivorRatio=32")
	args = append(args, "-XX:+PerfDisableSharedMem")
	args = append(args, "-XX:MaxTenuringThreshold=1")

	return args
}

// Stop gracefully stops the server.
func (s *VanillaServer) Stop(ctx context.Context, w *server.World) error {
	// This is a basic implementation - full implementation would interact with tmux/screen
	// or send the "stop" command to the server's stdin
	return fmt.Errorf("stop not implemented - use tmux/screen session to send 'stop' command")
}

// Update updates the server to a new version.
func (s *VanillaServer) Update(ctx context.Context, w *server.World, targetVersion string) error {
	// Update the world's Minecraft version
	oldVersion := w.MinecraftVersion
	w.MinecraftVersion = targetVersion

	// Download the new version
	if err := s.Download(ctx, w); err != nil {
		w.MinecraftVersion = oldVersion // Rollback
		return fmt.Errorf("downloading new version: %w", err)
	}

	return nil
}

// init registers the vanilla server with the global registry.
func init() {
	server.Register("vanilla", New())
}
