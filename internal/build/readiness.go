package build

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// CommandCheck describes whether a required or optional command-line tool is
// available via the user's terminal PATH or a configured installation folder.
type CommandCheck struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Found    bool   `json:"found"`
	Path     string `json:"path,omitempty"`
	Source   string `json:"source,omitempty"` // "path", "folder", "missing"
	Purpose  string `json:"purpose,omitempty"`
}

type Readiness struct {
	Ready          bool           `json:"ready"`
	Backend        string         `json:"backend,omitempty"`
	Mode           string         `json:"mode,omitempty"` // "path", "folder", "podman"
	Root           string         `json:"root,omitempty"`
	ContextCommand string         `json:"context_command,omitempty"`
	Configurable   bool           `json:"configurable,omitempty"`
	Commands       []CommandCheck `json:"commands,omitempty"`
	Message        string         `json:"message"`
}

func lookPathAbs(name string) (string, bool) {
	p, err := exec.LookPath(name)
	if err != nil {
		return "", false
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return p, true
}

// InspectTerminalCommands checks whether the prerequisite commands are
// available directly on the user's terminal PATH.
func InspectTerminalCommands() []CommandCheck {
	specs := []struct {
		name     string
		required bool
		purpose  string
	}{
		{"context", true, "ConTeXt typesetting engine"},
		{"mtxrun", false, "ConTeXt format & filename database helper"},
		{"bwrap", true, "Bubblewrap isolated build sandbox"},
		{"prlimit", true, "CPU, memory & file-descriptor limits"},
	}
	out := make([]CommandCheck, 0, len(specs))
	for _, spec := range specs {
		p, ok := lookPathAbs(spec.name)
		item := CommandCheck{
			Name:     spec.name,
			Required: spec.required,
			Found:    ok,
			Path:     p,
			Purpose:  spec.purpose,
		}
		if ok {
			item.Source = "path"
		} else {
			item.Source = "missing"
		}
		out = append(out, item)
	}
	return out
}

// Check only inspects a local image; it never pulls images or runs author code.
func (p Podman) Check(parent context.Context) Readiness {
	executable := p.Executable
	if executable == "" {
		executable = "podman"
	}
	podmanPath, podmanFound := lookPathAbs(executable)
	podmanSource := "missing"
	if podmanFound {
		podmanSource = "path"
	}
	cmds := []CommandCheck{
		{
			Name:     "podman",
			Required: true,
			Found:    podmanFound,
			Path:     podmanPath,
			Source:   podmanSource,
			Purpose:  "Rootless container runtime",
		},
	}
	if p.Image == "" || strings.HasPrefix(p.Image, "-") {
		return Readiness{Mode: "podman", Commands: cmds, Message: "Set CONTEXT_STUDIO_IMAGE to your trusted local ConTeXt image and restart the app."}
	}
	if !podmanFound {
		return Readiness{Mode: "podman", Commands: cmds, Message: "Podman is missing. Install rootless Podman, then restart the app."}
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, executable, "image", "exists", p.Image).Run(); err != nil {
		return Readiness{Mode: "podman", Commands: cmds, Message: "The configured image is unavailable locally, or Podman is not ready. Check podman info and provision your trusted ConTeXt image."}
	}
	return Readiness{Ready: true, Mode: "podman", Commands: cmds, Message: "Podman and the local image are available. Build PDF to verify the ConTeXt engine and document."}
}
