//go:build !linux && !windows

package collect

import (
	"context"
	"runtime"

	"sentinel/internal/model"
)

// platform has no collectors here yet. The agent still reports that it is alive.
func platform(_ context.Context, r *Registry) []task {
	name := runtime.GOOS
	if name == "darwin" {
		name = "macos"
	}
	r.Update(func(i *model.Inventory) {
		i.Name, i.OS, i.OSVersion, i.Board, i.AgentVersion = hostname(), name, name, "Unknown", model.Version
		i.CPU = model.CPU{Model: "Unknown processor", Short: "Unknown", Sockets: 1, Threads: runtime.NumCPU(), Throttling: "unknown"}
	})
	r.Capability(model.Capability{Name: "Hardware readings", State: "unsupported", Detail: "This agent version has no collectors for " + name})
	return nil
}
