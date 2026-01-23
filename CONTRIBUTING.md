# Contributing to MineWorker

First off, thanks for taking the time to contribute! 🎉

MineWorker is an ambitious project to bring modern, robust Minecraft server management to the terminal. We value clean code, thoughtful design, and a great user experience.

## Core Philosophy

Before diving into the code, it's crucial to understand the mental model behind MineWorker. This ensures that new features align with the project's vision.

### 1. One World = One Self-Contained Unit
Each world directory is a contract containing everything needed to run that server:
-   **Configuration** (`worker.json`)
-   **Runtime requirements** (Java version, server type)
-   **State** (world files, mods, logs)
-   **History** (backups)

The CLI never guesses. It reads the contract. This keeps things deterministic, debuggable, and future-proof.

### 2. Bubble Tea is the Shell, Not the Brain
-   The TUI (Bubble Tea) is just a presentation layer.
-   The domain layer must be able to function without the TUI.
-   If you can write a CLI command for it, you've structured it correctly.

## High-Level Architecture

We follow a layered architecture to keep concerns separate:

```
┌──────────────────────────────┐
│        Bubble Tea TUI        │  ← Menus, forms, dashboards (Presentation)
└──────────────▲───────────────┘
               │
┌──────────────┴───────────────┐
│     Application / Tasks      │  ← Orchestration (Create, Start, Setup)
└──────────────▲───────────────┘
               │
┌──────────────┴───────────────┐
│      Domain / Core Logic     │  ← Business Rules (No side effects)
└──────────────▲───────────────┘
               │
┌──────────────┴───────────────┐
│  Runtime / System Services   │  ← Infrastructure (Java, Network, OS)
└──────────────────────────────┘
```

## Project Structure

```
mineworker-go/
├── cmd/cli/                    # Application Entry Point
├── internal/
│   ├── app/                    # Application Layer (Use Cases)
│   ├── domain/                 # Domain Layer (Entities & Interfaces)
│   │   ├── server/             # Server type abstractions
│   │   └── world/              # World configuration logic
│   ├── runtime/                # Infrastructure Layer
│   │   ├── java/               # Java installation & management
│   │   └── session/            # Tmux/Screen process management
│   ├── servers/                # Server Implementation Plugins
│   └── tui/                    # Bubble Tea UI Components
└── assets/                     # Images and static assets
```

## Getting Started

### Prerequisites
-   **Go 1.25+**
-   **Git**
-   **tmux** (Optional, for background session management)

### Installation

1.  **Fork** the repository on GitHub.
2.  **Clone** your fork locally:
    ```bash
    git clone https://github.com/YOUR_USERNAME/mineworker-go.git
    cd mineworker-go
    ```
3.  **Build** the project:
    ```bash
    go build -o mcworker ./cmd/cli
    ```
4.  **Run** it:
    ```bash
    ./mcworker
    ```

## Contribution Workflow

1.  **Create a Branch**: Always work on a new branch for your changes.
    ```bash
    git checkout -b feature/my-new-feature
    ```
2.  **Make Changes**: Write clean, idiomatic Go code.
3.  **Test**: Ensure your changes work as expected.
4.  **Format**: Run `gofmt` to standardise code style.
    ```bash
    gofmt -s -w .
    ```
5.  **Commit**: Use clear, descriptive commit messages.
6.  **Push**: Push your branch to your fork.
7.  **Open a Pull Request**: Submit a PR to the `main` branch of the original repository. Describe your changes detailedly.

## Code Style

-   Follow standard [Effective Go](https://go.dev/doc/effective_go) guidelines.
-   Keep functions small and focused.
-   Wrap errors with context (e.g., `fmt.Errorf("failed to save config: %w", err)`).
-   Document exported functions and types.

## Need Help?

If you have questions, feel free to open an issue or start a discussion. We're happy to help you get started!
