// Package forge implements the Minecraft Forge mod loader server type.
package forge

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/neuronexul/mineworker-go/internal/domain/server"
)

const (
	// Forge Maven/API endpoints
	forgePromosURL = "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json"
	forgeMavenURL  = "https://maven.minecraftforge.net/net/minecraftforge/forge"
)

// forgePromos represents the Forge promotions response.
type forgePromos struct {
	Homepage string            `json:"homepage"`
	Promos   map[string]string `json:"promos"`
}

// ForgeServer implements the Server interface for Minecraft Forge.
type ForgeServer struct {
	httpClient *http.Client
}

// New creates a new ForgeServer instance.
func New() *ForgeServer {
	return &ForgeServer{
		httpClient: &http.Client{
			Timeout: 60 * time.Second, // Forge downloads can be slow
		},
	}
}

// Name returns the server type identifier.
func (s *ForgeServer) Name() string {
	return "forge"
}

// DisplayName returns a human-friendly name.
func (s *ForgeServer) DisplayName() string {
	return "Forge"
}

// Description returns a brief description of the server type.
func (s *ForgeServer) Description() string {
	return "The original Minecraft mod loader. Extensive mod library with broad compatibility. Best for large modpacks."
}

// SupportsModding returns whether this server type supports mods.
func (s *ForgeServer) SupportsModding() bool {
	return true
}

// ModType returns the mod type.
func (s *ForgeServer) ModType() string {
	return "mod"
}

// FetchVersions retrieves available Minecraft versions supported by Forge.
func (s *ForgeServer) FetchVersions(ctx context.Context) ([]server.VersionInfo, error) {
	promos, err := s.fetchPromos(ctx)
	if err != nil {
		return nil, err
	}

	// Extract unique Minecraft versions from promos
	versionSet := make(map[string]bool)
	versionPattern := regexp.MustCompile(`^(\d+\.\d+(?:\.\d+)?)-(?:latest|recommended)$`)

	for key := range promos.Promos {
		matches := versionPattern.FindStringSubmatch(key)
		if len(matches) >= 2 {
			versionSet[matches[1]] = true
		}
	}

	versions := make([]server.VersionInfo, 0, len(versionSet))
	for version := range versionSet {
		versions = append(versions, server.VersionInfo{
			ID:   version,
			Type: "release",
		})
	}

	// Sort versions in descending order (newest first)
	sort.Slice(versions, func(i, j int) bool {
		return compareVersions(versions[i].ID, versions[j].ID) > 0
	})

	return versions, nil
}

// fetchPromos retrieves the Forge promotions file.
func (s *ForgeServer) fetchPromos(ctx context.Context) (*forgePromos, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, forgePromosURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching promos: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var promos forgePromos
	if err := json.NewDecoder(resp.Body).Decode(&promos); err != nil {
		return nil, fmt.Errorf("decoding promos: %w", err)
	}

	return &promos, nil
}

// GetForgeVersion returns the Forge version for a Minecraft version.
// It prefers recommended over latest.
func (s *ForgeServer) GetForgeVersion(ctx context.Context, mcVersion string) (string, error) {
	promos, err := s.fetchPromos(ctx)
	if err != nil {
		return "", err
	}

	// Try recommended first
	recommendedKey := mcVersion + "-recommended"
	if version, ok := promos.Promos[recommendedKey]; ok {
		return version, nil
	}

	// Fall back to latest
	latestKey := mcVersion + "-latest"
	if version, ok := promos.Promos[latestKey]; ok {
		return version, nil
	}

	return "", fmt.Errorf("no Forge version available for Minecraft %s", mcVersion)
}

// GetDownloadInfo returns download information for a specific version.
func (s *ForgeServer) GetDownloadInfo(ctx context.Context, version string) (*server.DownloadInfo, error) {
	forgeVersion, err := s.GetForgeVersion(ctx, version)
	if err != nil {
		return nil, err
	}

	// Forge version string format: mcVersion-forgeVersion
	fullVersion := fmt.Sprintf("%s-%s", version, forgeVersion)

	// Forge installer URL format
	installerURL := fmt.Sprintf("%s/%s/forge-%s-installer.jar",
		forgeMavenURL, fullVersion, fullVersion)

	return &server.DownloadInfo{
		URL:      installerURL,
		Filename: fmt.Sprintf("forge-%s-installer.jar", fullVersion),
	}, nil
}

// RequiredJava returns the Java requirements for a specific Minecraft version.
func (s *ForgeServer) RequiredJava(version string) server.JavaRequirement {
	// Forge follows similar Java requirements to vanilla, but some older
	// Forge versions have specific constraints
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
		return server.JavaRequirement{MinVersion: 16, MaxVersion: 16, Vendor: "temurin"}
	case majorVersion == 1 && minorVersion >= 13:
		return server.JavaRequirement{MinVersion: 8, MaxVersion: 16, Vendor: "temurin"}
	default:
		return server.JavaRequirement{MinVersion: 8, MaxVersion: 8, Vendor: "temurin"}
	}
}

// Download downloads the Forge installer and runs it to set up the server.
func (s *ForgeServer) Download(ctx context.Context, w *server.World) error {
	downloadInfo, err := s.GetDownloadInfo(ctx, w.MinecraftVersion)
	if err != nil {
		return fmt.Errorf("getting download info: %w", err)
	}

	installerPath := filepath.Join(w.Path, downloadInfo.Filename)

	// Create the directory if it doesn't exist
	if err := os.MkdirAll(w.Path, 0755); err != nil {
		return fmt.Errorf("creating world directory: %w", err)
	}

	// Download the installer
	if _, err := os.Stat(installerPath); os.IsNotExist(err) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadInfo.URL, nil)
		if err != nil {
			return fmt.Errorf("creating download request: %w", err)
		}

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("downloading installer: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("download failed with status: %d", resp.StatusCode)
		}

		file, err := os.Create(installerPath)
		if err != nil {
			return fmt.Errorf("creating installer file: %w", err)
		}
		defer file.Close()

		if _, err := io.Copy(file, resp.Body); err != nil {
			os.Remove(installerPath)
			return fmt.Errorf("writing installer file: %w", err)
		}
	}

	// Run the Forge installer
	if err := s.runInstaller(ctx, w, installerPath); err != nil {
		return fmt.Errorf("running installer: %w", err)
	}

	// Find the generated server JAR
	serverJar, err := s.findServerJar(w.Path, w.MinecraftVersion)
	if err != nil {
		return fmt.Errorf("finding server JAR: %w", err)
	}

	w.ServerJar = serverJar

	// Create mods directory
	modsDir := filepath.Join(w.Path, "mods")
	if err := os.MkdirAll(modsDir, 0755); err != nil {
		return fmt.Errorf("creating mods directory: %w", err)
	}

	return nil
}

// runInstaller runs the Forge installer in server mode.
func (s *ForgeServer) runInstaller(ctx context.Context, w *server.World, installerPath string) error {
	// Check if already installed by looking for libraries directory
	librariesDir := filepath.Join(w.Path, "libraries")
	if _, err := os.Stat(librariesDir); err == nil {
		// Already installed
		return nil
	}

	args := []string{"-jar", installerPath, "--installServer"}

	cmd := exec.CommandContext(ctx, "java", args...)
	cmd.Dir = w.Path

	// Create pipes to capture stdout and stderr
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("creating stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("creating stderr pipe: %w", err)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting installer: %w", err)
	}

	// Also write to log file for debugging
	logFile, _ := os.Create(filepath.Join(w.Path, "forge_install.log"))
	defer func() {
		if logFile != nil {
			logFile.Close()
		}
	}()

	// Stream stdout to LogCallback
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			line := scanner.Text()
			if w.LogCallback != nil {
				w.LogCallback(line)
			}
			if logFile != nil {
				logFile.WriteString(line + "\n")
			}
		}
	}()

	// Stream stderr to LogCallback
	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		for scanner.Scan() {
			line := scanner.Text()
			if w.LogCallback != nil {
				w.LogCallback(line)
			}
			if logFile != nil {
				logFile.WriteString(line + "\n")
			}
		}
	}()

	// Wait for command to complete
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("installer failed: %w", err)
	}

	return nil
}

// findServerJar finds the Forge server JAR after installation.
func (s *ForgeServer) findServerJar(worldPath, mcVersion string) (string, error) {
	// Modern Forge (1.17+) uses a different structure
	// Look for run.sh/run.bat or @libraries pattern

	// First, check for modern Forge structure (run script)
	runScript := "run.sh"
	if isWindows() {
		runScript = "run.bat"
	}
	runScriptPath := filepath.Join(worldPath, runScript)
	if _, err := os.Stat(runScriptPath); err == nil {
		// Modern Forge - return the run script name as indicator
		return runScript, nil
	}

	// Look for traditional forge server JAR
	entries, err := os.ReadDir(worldPath)
	if err != nil {
		return "", fmt.Errorf("reading directory: %w", err)
	}

	// Pattern to match: forge-*-server.jar or forge-*.jar
	forgeJarPattern := regexp.MustCompile(`^forge-.*\.jar$`)
	serverJarPattern := regexp.MustCompile(`^forge-.*-server\.jar$`)

	var candidates []string
	for _, entry := range entries {
		if !entry.IsDir() && forgeJarPattern.MatchString(entry.Name()) {
			// Prefer server-specific JAR
			if serverJarPattern.MatchString(entry.Name()) {
				return entry.Name(), nil
			}
			candidates = append(candidates, entry.Name())
		}
	}

	if len(candidates) > 0 {
		// Sort to get consistent results
		sort.Strings(candidates)
		return candidates[0], nil
	}

	return "", fmt.Errorf("no Forge server JAR found")
}

// Setup performs initial server setup.
func (s *ForgeServer) Setup(ctx context.Context, w *server.World) error {
	if w.ServerJar == "" {
		return fmt.Errorf("server JAR not set - download first")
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
func (s *ForgeServer) defaultServerProperties(w *server.World) string {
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
		motd = "A Forge Minecraft Server"
	}

	// Boolean conversions
	onlineMode := boolToString(w.OnlineMode)
	pvp := boolToString(w.PVP)
	allowFlight := boolToString(w.AllowFlight)

	return fmt.Sprintf(`# Minecraft server properties
# Generated by mcworker (Forge)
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

// Start starts the Forge server.
func (s *ForgeServer) Start(ctx context.Context, w *server.World) error {
	if w.ServerJar == "" {
		return fmt.Errorf("server JAR not set")
	}

	// Check if using modern Forge (run script)
	if w.ServerJar == "run.sh" || w.ServerJar == "run.bat" {
		return s.startModernForge(ctx, w)
	}

	// Traditional Forge startup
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

// startModernForge starts a modern Forge server using the run script.
func (s *ForgeServer) startModernForge(ctx context.Context, w *server.World) error {
	// Set JVM args via user_jvm_args.txt
	argsFile := filepath.Join(w.Path, "user_jvm_args.txt")
	jvmArgs := s.buildJVMArgsContent(w)
	if err := os.WriteFile(argsFile, []byte(jvmArgs), 0644); err != nil {
		return fmt.Errorf("writing JVM args: %w", err)
	}

	var cmd *exec.Cmd
	if isWindows() {
		cmd = exec.CommandContext(ctx, "cmd", "/c", "run.bat")
	} else {
		cmd = exec.CommandContext(ctx, "bash", "run.sh")
	}

	cmd.Dir = w.Path
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Start()
}

// buildJavaArgs builds the Java command-line arguments for traditional Forge.
func (s *ForgeServer) buildJavaArgs(w *server.World) []string {
	args := []string{}

	minRAM := w.MinRAM
	if minRAM == "" {
		minRAM = "2G"
	}
	maxRAM := w.MaxRAM
	if maxRAM == "" {
		maxRAM = "4G"
	}

	args = append(args, fmt.Sprintf("-Xms%s", minRAM))
	args = append(args, fmt.Sprintf("-Xmx%s", maxRAM))

	// Forge-optimized JVM flags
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

	return args
}

// buildJVMArgsContent builds the content for user_jvm_args.txt.
func (s *ForgeServer) buildJVMArgsContent(w *server.World) string {
	var sb strings.Builder
	sb.WriteString("# JVM arguments for Forge server\n")
	sb.WriteString("# Generated by mcworker\n\n")

	minRAM := w.MinRAM
	if minRAM == "" {
		minRAM = "2G"
	}
	maxRAM := w.MaxRAM
	if maxRAM == "" {
		maxRAM = "4G"
	}

	sb.WriteString(fmt.Sprintf("-Xms%s\n", minRAM))
	sb.WriteString(fmt.Sprintf("-Xmx%s\n", maxRAM))
	sb.WriteString("-XX:+UseG1GC\n")
	sb.WriteString("-XX:+ParallelRefProcEnabled\n")
	sb.WriteString("-XX:MaxGCPauseMillis=200\n")
	sb.WriteString("-XX:+UnlockExperimentalVMOptions\n")
	sb.WriteString("-XX:G1NewSizePercent=30\n")
	sb.WriteString("-XX:G1MaxNewSizePercent=40\n")
	sb.WriteString("-XX:G1HeapRegionSize=8M\n")

	return sb.String()
}

// Stop gracefully stops the server.
func (s *ForgeServer) Stop(ctx context.Context, w *server.World) error {
	return fmt.Errorf("stop not implemented - use tmux/screen session to send 'stop' command")
}

// Update updates the server to a new version.
func (s *ForgeServer) Update(ctx context.Context, w *server.World, targetVersion string) error {
	oldVersion := w.MinecraftVersion
	oldJar := w.ServerJar

	w.MinecraftVersion = targetVersion

	if err := s.Download(ctx, w); err != nil {
		w.MinecraftVersion = oldVersion
		w.ServerJar = oldJar
		return fmt.Errorf("downloading new version: %w", err)
	}

	return nil
}

// GetInstalledMods scans the mods directory and returns installed mod files.
func (s *ForgeServer) GetInstalledMods(worldPath string) ([]string, error) {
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

// compareVersions compares two version strings.
// Returns: negative if a < b, zero if a == b, positive if a > b
func compareVersions(a, b string) int {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")

	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}

	for i := 0; i < maxLen; i++ {
		var aVal, bVal int
		if i < len(aParts) {
			fmt.Sscanf(aParts[i], "%d", &aVal)
		}
		if i < len(bParts) {
			fmt.Sscanf(bParts[i], "%d", &bVal)
		}

		if aVal != bVal {
			return aVal - bVal
		}
	}

	return 0
}

// isWindows returns true if running on Windows.
func isWindows() bool {
	return os.PathSeparator == '\\' && os.PathListSeparator == ';'
}

// init registers the Forge server with the global registry.
func init() {
	server.Register("forge", New())
}
