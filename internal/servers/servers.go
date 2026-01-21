// Package servers imports all server implementations to register them.
// Import this package to ensure all server types are available in the registry.
//
// Example usage:
//
//	import (
//		_ "github.com/neuronexul/mineworker-go/internal/servers"
//	)
package servers

import (
	// Import all server implementations to trigger their init() functions
	_ "github.com/neuronexul/mineworker-go/internal/servers/fabric"
	_ "github.com/neuronexul/mineworker-go/internal/servers/forge"
	_ "github.com/neuronexul/mineworker-go/internal/servers/vanilla"
)
