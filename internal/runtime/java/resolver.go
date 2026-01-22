// Package java provides Java installation management for MineWorker.
package java

import (
	"strconv"
	"strings"
)

// ResolveForMCVersion returns the Java requirement for a given Minecraft version.
// This maps Minecraft versions to their required Java versions.
func ResolveForMCVersion(mcVersion string) Requirement {
	// Parse major.minor from version string
	major, minor := parseMCVersion(mcVersion)

	// Minecraft version to Java version mapping:
	// 1.21+ requires Java 21
	// 1.18 - 1.20.x requires Java 17
	// 1.17 - 1.17.x requires Java 16 (but 17 works)
	// 1.12 - 1.16.x requires Java 8
	// Below 1.12 requires Java 8

	var javaVersion int

	switch {
	case major >= 2:
		// Future versions, assume latest Java
		javaVersion = 21
	case major == 1 && minor >= 21:
		// 1.21+
		javaVersion = 21
	case major == 1 && minor >= 18:
		// 1.18 - 1.20.x
		javaVersion = 17
	case major == 1 && minor >= 17:
		// 1.17.x - prefer Java 17 for compatibility
		javaVersion = 17
	default:
		// 1.16.x and below
		javaVersion = 8
	}

	return Requirement{
		MinVersion: javaVersion,
		MaxVersion: 0, // No maximum
		Vendor:     "temurin",
	}
}

// parseMCVersion extracts major and minor version numbers from a Minecraft version string.
// Examples: "1.20.4" -> (1, 20), "1.17" -> (1, 17), "23w15a" -> (0, 0)
func parseMCVersion(version string) (major, minor int) {
	// Handle snapshot versions
	if strings.Contains(version, "w") || strings.HasSuffix(version, "a") || strings.HasSuffix(version, "b") {
		// Snapshots after 1.18 require Java 17
		return 1, 21 // Default to requiring latest Java for snapshots
	}

	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return 0, 0
	}

	var err error
	major, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0
	}

	minor, err = strconv.Atoi(parts[1])
	if err != nil {
		return major, 0
	}

	return major, minor
}

// JavaVersionToString converts a Java version number to a human-readable string.
func JavaVersionToString(version int) string {
	return "Java " + strconv.Itoa(version)
}
