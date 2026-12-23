package nativeui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Run starts the RSCode GPUI workbench. GoCode keeps workspace and service
// logic in Go; the native editor/workbench is the Rust application.
func Run(workspace string) error {
	root, err := filepath.Abs(".")
	if err != nil {
		return fmt.Errorf("resolve GoCode root: %w", err)
	}
	workspace, err = filepath.Abs(workspace)
	if err != nil {
		return fmt.Errorf("resolve workspace: %w", err)
	}

	candidates := []string{}
	if override := os.Getenv("GOCODE_NATIVE_UI"); override != "" {
		candidates = append(candidates, override)
	}
	candidates = append(candidates,
		filepath.Join(root, "native", "rscode", "native", "target", "release", "rscode"),
		filepath.Join(root, "native", "rscode", "native", "target", "debug", "rscode"),
	)

	for _, candidate := range candidates {
		info, statErr := os.Stat(candidate)
		if statErr != nil || info.IsDir() {
			continue
		}
		cmd := exec.Command(candidate, workspace)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Dir = root
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("RSCode native workbench exited: %w", err)
		}
		return nil
	}

	return fmt.Errorf("RSCode Rust UI binary not found; run scripts/build-rscode.sh first (or set GOCODE_NATIVE_UI)")
}
