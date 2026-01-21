// Package fabric implements the Fabric mod loader server type.
package fabric

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/neuronexul/mineworker-go/internal/domain/server"
)

const (
	// Fabric Meta API endpoints
	fabricMetaURL      = "https://meta.fabricmc.net/v2"
	fabricVersionsURL  = fabricMetaURL + "/versions"
	fabricGameURL      = fabricMetaURL + "/versions/game"
	fabricLoaderURL    = fabricMetaURL + "/versions/loader"
	fabricInstallerURL = fabricMetaURL + "/versions/installer"
)

// gameVersion represents a Minecraft game version from Fabric Meta.
type gameVersion struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

// loaderVersion represents a Fabric loader version.
type loaderVersion struct {
	Separator string `json:"separator"`
	Build     int    `json:"build"`
	Maven     string `json:"maven"`
	Version   string `json:"version"`
	Stable    bool   `json:"stable"`
}

// installerVersion represents a Fabric installer version.
type installerVersion struct {
	URL     string `json:"url"`
	Maven   string `json:"maven"`
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

// serverLauncherInfo represents the server launcher download info.
type serverLauncherInfo struct {
	URL     string `json:"url"`
	Version string `json:"version"`
}

// FabricServer implements the Server interface for Fabric mod loader.
type FabricServer struct {
	httpClient *http.Client
}

// New creates a new FabricServer instance.
func New() *FabricServer {
	return &FabricServer{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the server type identifier.
func (s *FabricServer) Name() string {
	return "fabric"
}

// DisplayName returns a human-friendly name.
func (s *FabricServer) DisplayName() string {
	return "Fabric"
}

// Description returns a brief description of the server type.
func (s *FabricServer) Description() string {
	return "Lightweight mod loader focused on performance and compatibility. Ideal for client-side and optimization mods."
}

// SupportsModding returns whether this server type supports mods.
func (s *FabricServer) SupportsModding() bool {
	return true
}

// ModType returns the mod type.
func (s *FabricServer) ModType() string {
	return "mod"
}

// FetchVersions retrieves available Minecraft versions supported by Fabric.
func (s *FabricServer) FetchVersions(ctx context.Context) ([]server.VersionInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fabricGameURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching game versions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var gameVersions []gameVersion
	if err := json.NewDecoder(resp.Body).Decode(&gameVersions); err != nil {
		return nil, fmt.Errorf("decoding game versions: %w", err)
	}

	versions := make([]server.VersionInfo, 0, len(gameVersions))
	for _, v := range gameVersions {
		vType := "snapshot"
		if v.Stable {
			vType = "release"
		}
		versions = append(versions, server.VersionInfo{
			ID:   v.Version,
			Type: vType,
		})
	}

	return versions, nil
}

// getLatestLoader retrieves the latest stable Fabric loader version.
func (s *FabricServer) getLatestLoader(ctx context.Context) (*loaderVersion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fabricLoaderURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching loader versions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var loaders []loaderVersion
	if err := json.NewDecoder(resp.Body).Decode(&loaders); err != nil {
		return nil, fmt.Errorf("decoding loader versions: %w", err)
	}

	// Find the latest stable loader
	for _, loader := range loaders {
		if loader.Stable {
			return &loader, nil
		}
	}

	// If no stable version, return the latest
	if len(loaders) > 0 {
		return &loaders[0], nil
	}

	return nil, fmt.Errorf("no loader versions available")
}

// getLatestInstaller retrieves the latest stable Fabric installer version.
func (s *FabricServer) getLatestInstaller(ctx context.Context) (*installerVersion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fabricInstallerURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching installer versions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var installers []installerVersion
	if err := json.NewDecoder(resp.Body).Decode(&installers); err != nil {
		return nil, fmt.Errorf("decoding installer versions: %w", err)
	}

	// Find the latest stable installer
	for _, installer := range installers {
		if installer.Stable {
			return &installer, nil
		}
	}

	// If no stable version, return the latest
	if len(installers) > 0 {
		return &installers[0], nil
	}

	return nil, fmt.Errorf("no installer versions available")
}

// GetDownloadInfo returns download information for a specific version.
func (s *FabricServer) GetDownloadInfo(ctx context.Context, version string) (*server.DownloadInfo, error) {
	// Get the latest loader version
	loader, err := s.getLatestLoader(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting loader version: %w", err)
	}

	// Get the latest installer version
	installer, err := s.getLatestInstaller(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting installer version: %w", err)
	}

	// Fabric provides a server launcher JAR URL
	// Format: https://meta.fabricmc.net/v2/versions/loader/{game_version}/{loader_version}/{installer_version}/server/jar
	downloadURL := fmt.Sprintf("%s/versions/loader/%s/%s/%s/server/jar",
		fabricMetaURL, version, loader.Version, installer.Version)

	return &server.DownloadInfo{
		URL:      downloadURL,
		Filename: fmt.Sprintf("fabric-server-%s-%s.jar", version, loader.Version),
	}, nil
}

// RequiredJava returns the Java requirements for a specific Minecraft version.
func (s *FabricServer) RequiredJava(version string) server.JavaRequirement {
	// Fabric follows the same Java requirements as vanilla Minecraft
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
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

// Download downloads the Fabric server JAR for the given world.
func (s *FabricServer) Download(ctx context.Context, w *server.World) error {
	downloadInfo, err := s.GetDownloadInfo(ctx, w.MinecraftVersion)
	if err != nil {
		return fmt.Errorf("getting download info: %w", err)
	}

	jarPath := filepath.Join(w.Path, downloadInfo.Filename)

	// Check if file already exists
	if _, err := os.Stat(jarPath); err == nil {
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

	// Create the mods directory
	modsDir := filepath.Join(w.Path, "mods")
	if err := os.MkdirAll(modsDir, 0755); err != nil {
		return fmt.Errorf("creating mods directory: %w", err)
	}

	// Create the file
	file, err := os.Create(jarPath)
	if err != nil {
		return fmt.Errorf("creating jar file: %w", err)
	}
	defer file.Close()

	// Copy the content
	if _, err := io.Copy(file, resp.Body); err != nil {
		os.Remove(jarPath)
		return fmt.Errorf("writing jar file: %w", err)
	}

	w.ServerJar = downloadInfo.Filename
	return nil
}

// Setup performs initial server setup.
func (s *FabricServer) Setup(ctx context.Context, w *server.World) error {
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
func (s *FabricServer) defaultServerProperties(w *server.World) string {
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
		motd = "A Fabric Minecraft Server"
	}

	// Boolean conversions
	onlineMode := boolToString(w.OnlineMode)
	pvp := boolToString(w.PVP)
	allowFlight := boolToString(w.AllowFlight)

	return fmt.Sprintf(`# Minecraft server properties
# Generated by mcworker (Fabric)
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

// Start starts the Fabric server.
func (s *FabricServer) Start(ctx context.Context, w *server.World) error {
	if w.ServerJar == "" {
		return fmt.Errorf("server JAR not set")
	}

	jarPath := filepath.Join(w.Path, w.ServerJar)
	if _, err := os.Stat(jarPath); os.IsNotExist(err) {
		return fmt.Errorf("server JAR not found: %s", jarPath)
	}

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
func (s *FabricServer) buildJavaArgs(w *server.World) []string {
	args := []string{}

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

	// Add Fabric-optimized JVM flags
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
func (s *FabricServer) Stop(ctx context.Context, w *server.World) error {
	return fmt.Errorf("stop not implemented - use tmux/screen session to send 'stop' command")
}

// Update updates the server to a new version.
func (s *FabricServer) Update(ctx context.Context, w *server.World, targetVersion string) error {
	oldVersion := w.MinecraftVersion
	oldJar := w.ServerJar

	w.MinecraftVersion = targetVersion

	if err := s.Download(ctx, w); err != nil {
		w.MinecraftVersion = oldVersion
		w.ServerJar = oldJar
		return fmt.Errorf("downloading new version: %w", err)
	}

	// Remove old JAR if different
	if oldJar != "" && oldJar != w.ServerJar {
		oldJarPath := filepath.Join(w.Path, oldJar)
		os.Remove(oldJarPath) // Ignore error - old JAR might not exist
	}

	return nil
}

// ListAvailableMods returns a placeholder for available mods.
// TODO: Integrate with Modrinth or CurseForge API for mod discovery.
func (s *FabricServer) ListAvailableMods(ctx context.Context, gameVersion string) ([]ModInfo, error) {
	// This is a placeholder - real implementation would query Modrinth/CurseForge
	return []ModInfo{}, nil
}

// ModInfo represents information about a Fabric mod.
type ModInfo struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Author       string   `json:"author"`
	Version      string   `json:"version"`
	GameVersions []string `json:"gameVersions"`
	DownloadURL  string   `json:"downloadUrl"`
	Dependencies []string `json:"dependencies"`
}

// RecommendedMods returns a list of commonly recommended performance mods.
func (s *FabricServer) RecommendedMods() []string {
	return []string{
		"lithium",     // General-purpose optimization mod
		"phosphor",    // Lighting engine optimization
		"ferritecore", // Memory usage optimization
		"krypton",     // Network optimization
		"starlight",   // Lighting engine rewrite
		"c2me",        // Chunk generation optimization
	}
}

// GetInstalledMods scans the mods directory and returns installed mod files.
func (s *FabricServer) GetInstalledMods(worldPath string) ([]string, error) {
	modsDir := filepath.Join(worldPath, "mods")

	entries, err := os.ReadDir(modsDir)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading mods directory: %w", err)
	}

	mods := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".jar") {
			mods = append(mods, entry.Name())
		}
	}

	sort.Strings(mods)
	return mods, nil
}

// init registers the Fabric server with the global registry.
func init() {
	server.Register("fabric", New())
}
