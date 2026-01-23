// Package app provides application-level orchestration for MineWorker.
package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/neuronexul/mineworker-go/internal/config"
	"github.com/neuronexul/mineworker-go/internal/domain/server"
	"github.com/neuronexul/mineworker-go/internal/domain/world"
	"github.com/neuronexul/mineworker-go/internal/network"
	"github.com/neuronexul/mineworker-go/internal/runtime/java"
	"github.com/neuronexul/mineworker-go/internal/runtime/scripts"
	utils "github.com/neuronexul/mineworker-go/internal/utils"
)

// Stage represents a stage in the creation process.
type Stage string

const (
	StageInit     Stage = "init"
	StageJava     Stage = "java"
	StageDownload Stage = "download"
	StageSetup    Stage = "setup"
	StageEula     Stage = "eula"
	StageScripts  Stage = "scripts"
	StageConfig   Stage = "config"
	StageNetwork  Stage = "network"
	StageComplete Stage = "complete"
	StageFailed   Stage = "failed"
)

// ProgressUpdate contains information about the current progress.
type ProgressUpdate struct {
	Stage    Stage   // Current stage
	Progress float64 // 0.0 - 1.0 for current stage
	Message  string  // Human-readable status message
	Error    error   // Error if any
}

// CreateTask orchestrates server creation.
type CreateTask struct {
	World    *world.World
	Progress chan ProgressUpdate
	Logs     chan string

	// Internal state
	paths       *utils.Paths
	javaManager *java.Manager
	scriptGen   *scripts.Generator
}

// NewCreateTask creates a new create task.
func NewCreateTask(w *world.World, cfg *config.Config) (*CreateTask, error) {
	paths, err := utils.GetPaths()
	if err != nil {
		return nil, fmt.Errorf("failed to get paths: %w", err)
	}

	return &CreateTask{
		World:       w,
		Progress:    make(chan ProgressUpdate, 10),
		Logs:        make(chan string, 100),
		paths:       paths,
		javaManager: java.NewManager(paths),
		scriptGen:   scripts.NewGenerator(cfg),
	}, nil
}

// Execute runs the full creation workflow.
func (t *CreateTask) Execute(ctx context.Context) error {
	defer close(t.Progress)
	defer close(t.Logs)

	// Ensure base directories exist
	if err := t.paths.EnsureDirectories(); err != nil {
		return t.fail(err)
	}

	// 1. Initialize world directory
	t.sendProgress(StageInit, 0, "Creating world directory...")
	t.log("Creating world directory: %s", t.World.Path)

	if err := t.World.EnsureDirectory(); err != nil {
		return t.fail(fmt.Errorf("failed to create world directory: %w", err))
	}
	t.sendProgress(StageInit, 1.0, "World directory created")

	// 2. Resolve and install Java
	t.sendProgress(StageJava, 0, "Resolving Java requirements...")
	javaReq := java.ResolveForMCVersion(t.World.MinecraftVersion)
	t.log("Minecraft %s requires %s", t.World.MinecraftVersion, java.JavaVersionToString(javaReq.MinVersion))

	installation, err := t.javaManager.Resolve(ctx, javaReq, func(msg string) {
		t.log("[Java] %s", msg)
		t.sendProgress(StageJava, 0.5, msg)
	})
	if err != nil {
		return t.fail(fmt.Errorf("failed to resolve Java: %w", err))
	}

	t.World.JavaVersion = strconv.Itoa(installation.Version)
	t.World.JavaVendor = installation.Vendor
	t.World.JavaPath = installation.Path
	t.log("Using Java: %s", installation.Path)
	t.sendProgress(StageJava, 1.0, "Java ready")

	// 3. Download server JAR
	t.sendProgress(StageDownload, 0, "Downloading server JAR...")
	srv := server.Get(t.World.ServerType)
	if srv == nil {
		return t.fail(fmt.Errorf("unknown server type: %s", t.World.ServerType))
	}

	// Create server.World from domain world for compatibility
	serverWorld := t.toServerWorld()

	t.log("Downloading %s server for Minecraft %s...", srv.DisplayName(), t.World.MinecraftVersion)
	if err := srv.Download(ctx, serverWorld); err != nil {
		return t.fail(fmt.Errorf("failed to download server: %w", err))
	}

	// Update world with downloaded jar name
	t.World.ServerJar = serverWorld.ServerJar
	t.log("Downloaded: %s", t.World.ServerJar)
	t.sendProgress(StageDownload, 1.0, "Server JAR downloaded")

	// 4. Initial setup (generates server files)
	t.sendProgress(StageSetup, 0, "Running initial setup...")
	t.log("Running initial server setup...")

	// Generate default server.properties BEFORE first run
	if err := t.generateServerProperties(); err != nil {
		t.log("Warning: Failed to generate server.properties: %v", err)
	}

	// Setup is handled by server implementation
	if err := srv.Setup(ctx, serverWorld); err != nil {
		return t.fail(fmt.Errorf("server setup failed: %w", err))
	}
	t.sendProgress(StageSetup, 1.0, "Initial setup complete")

	// 5. Accept EULA
	t.sendProgress(StageEula, 0, "Accepting EULA...")
	t.log("Accepting Minecraft EULA...")

	if err := t.World.AcceptEula(); err != nil {
		return t.fail(fmt.Errorf("failed to accept EULA: %w", err))
	}
	t.sendProgress(StageEula, 1.0, "EULA accepted")

	// 6. Generate scripts
	t.sendProgress(StageScripts, 0, "Generating startup scripts...")
	t.log("Generating startup scripts...")

	scriptCfg := scripts.ScriptConfig{
		World:    t.World,
		JavaPath: t.World.JavaPath,
	}
	if err := t.scriptGen.GenerateAll(scriptCfg); err != nil {
		return t.fail(fmt.Errorf("failed to generate scripts: %w", err))
	}
	t.log("Created start and stop scripts")
	t.sendProgress(StageScripts, 1.0, "Scripts generated")

	// 7. Save configuration
	t.sendProgress(StageConfig, 0, "Saving configuration...")
	t.log("Saving worker.json configuration...")

	if err := t.World.SaveConfig(); err != nil {
		return t.fail(fmt.Errorf("failed to save config: %w", err))
	}
	t.sendProgress(StageConfig, 1.0, "Configuration saved")

	// 8. Network configuration (stub)
	t.sendProgress(StageNetwork, 0, "Configuring network...")
	t.log("Configuring network (port: %d)...", t.World.Port)

	if err := network.Setup(network.NetworkConfig{
		Port:   t.World.Port,
		DNS:    t.World.DNS,
		Public: true,
	}); err != nil {
		t.log("Warning: Network configuration incomplete: %v", err)
		// Don't fail on network errors for now
	}
	t.sendProgress(StageNetwork, 1.0, "Network configured")

	// 9. Complete!
	t.sendProgress(StageComplete, 1.0, "Server created successfully!")
	t.log("\n\n")
	t.log("=== Server creation complete! ===")
	t.log("World: %s", t.World.Name)
	t.log("Directory: %s", t.World.Path)
	t.log("Java: %s", t.World.JavaPath)
	t.log("Java Version: %s", t.World.JavaVersion)
	t.log("Java Vendor: %s", t.World.JavaVendor)
	t.log("Server JAR: %s", t.World.ServerJar)
	t.log("Minecraft Version: %s", t.World.MinecraftVersion)
	t.log("To start the server, run the start script in the world directory.")
	t.log("\n")

	return nil
}

// toServerWorld converts domain world to server.World for compatibility.
func (t *CreateTask) toServerWorld() *server.World {
	return &server.World{
		Name:             t.World.Name,
		Motd:             t.World.MOTD,
		Path:             t.World.Path,
		MinecraftVersion: t.World.MinecraftVersion,
		ServerType:       t.World.ServerType,
		JavaVersion:      t.World.JavaVersion,
		JavaVendor:       t.World.JavaVendor,
		ServerJar:        t.World.ServerJar,
		MinRAM:           t.World.MinRAM,
		MaxRAM:           t.World.MaxRAM,
		Port:             t.World.Port,
		OnlineMode:       t.World.OnlineMode,
		Difficulty:       t.World.Difficulty,
		Gamemode:         t.World.Gamemode,
		MaxPlayers:       t.World.MaxPlayers,
		AllowFlight:      t.World.AllowFlight,
		PVP:              t.World.PVP,
		// Forward logs from server operations to TUI
		LogCallback: func(msg string) {
			t.log("[Server] %s", msg)
		},
	}
}

// generateServerProperties creates server.properties file.
func (t *CreateTask) generateServerProperties() error {
	content := fmt.Sprintf(`# Minecraft Server Properties
# Generated by MineWorker at %s

# Network
server-port=%d
query.port=%d

# World Settings
level-name=world
difficulty=%s
gamemode=%s
max-players=%d

# Authentication
online-mode=%t

# Gameplay
pvp=%t
allow-flight=%t
spawn-protection=16

# Performance
view-distance=10
simulation-distance=10
max-tick-time=60000

# Message
motd=%s
`,
		time.Now().Format(time.RFC3339),
		t.World.Port,
		t.World.Port,
		t.World.Difficulty,
		t.World.Gamemode,
		t.World.MaxPlayers,
		t.World.OnlineMode,
		t.World.PVP,
		t.World.AllowFlight,
		t.World.MOTD,
	)

	propsPath := filepath.Join(t.World.Path, "server.properties")
	return os.WriteFile(propsPath, []byte(content), 0644)
}

func (t *CreateTask) sendProgress(stage Stage, progress float64, msg string) {
	select {
	case t.Progress <- ProgressUpdate{
		Stage:    stage,
		Progress: progress,
		Message:  msg,
	}:
	default:
		// Channel full, skip
	}
}

func (t *CreateTask) log(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	select {
	case t.Logs <- msg:
	default:
		// Channel full, skip
	}
}

func (t *CreateTask) fail(err error) error {
	t.sendProgress(StageFailed, 0, err.Error())
	t.log("ERROR: %v", err)
	return err
}
