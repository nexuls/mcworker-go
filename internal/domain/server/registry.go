// Package server provides server type registration and lookup.
package server

import (
	"fmt"
	"sort"
	"sync"
)

// registry holds all registered server implementations.
var (
	registryMu sync.RWMutex
	registry   = make(map[string]Server)
)

// Register adds a server implementation to the global registry.
// This is typically called from init() functions in each server package.
// Panics if a server with the same name is already registered.
func Register(name string, server Server) {
	registryMu.Lock()
	defer registryMu.Unlock()

	if _, exists := registry[name]; exists {
		panic(fmt.Sprintf("server: duplicate registration for %q", name))
	}
	registry[name] = server
}

// Get retrieves a server implementation by name.
// Returns nil if no server with that name is registered.
func Get(name string) Server {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return registry[name]
}

// MustGet retrieves a server implementation by name.
// Panics if no server with that name is registered.
func MustGet(name string) Server {
	s := Get(name)
	if s == nil {
		panic(fmt.Sprintf("server: unknown server type %q", name))
	}
	return s
}

// List returns all registered server names in sorted order.
func List() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()

	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// All returns all registered servers as a slice.
func All() []Server {
	registryMu.RLock()
	defer registryMu.RUnlock()

	servers := make([]Server, 0, len(registry))
	for _, s := range registry {
		servers = append(servers, s)
	}
	return servers
}

// ServerInfo provides a summary of a registered server type.
type ServerInfo struct {
	Name            string
	DisplayName     string
	Description     string
	SupportsModding bool
	ModType         string
}

// ListInfo returns information about all registered server types.
func ListInfo() []ServerInfo {
	registryMu.RLock()
	defer registryMu.RUnlock()

	infos := make([]ServerInfo, 0, len(registry))
	for name, s := range registry {
		infos = append(infos, ServerInfo{
			Name:            name,
			DisplayName:     s.DisplayName(),
			Description:     s.Description(),
			SupportsModding: s.SupportsModding(),
			ModType:         s.ModType(),
		})
	}

	// Sort by name for consistent ordering
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Name < infos[j].Name
	})

	return infos
}
