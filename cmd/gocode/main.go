package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/NodescaleAi/GoCode/internal/app"
	"github.com/NodescaleAi/GoCode/internal/nativeui"
	"github.com/NodescaleAi/GoCode/internal/ui"
	"github.com/NodescaleAi/GoCode/internal/workspace"
)

func main() {
	showVersion := flag.Bool("version", false, "print version information")
	legacyUI := flag.Bool("legacy-ui", false, "run the temporary Fyne prototype instead of the Rust workbench")
	workspacePath := flag.String("workspace", ".", "workspace directory to open")
	flag.Parse()

	application := app.New()
	if *showVersion {
		fmt.Printf("%s %s\n", application.Name, application.Version)
		return
	}

	ws, err := workspace.Open(*workspacePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open workspace: %v\n", err)
		os.Exit(1)
	}

	if *legacyUI {
		ui.Run(ws)
		return
	}
	if err := nativeui.Run(ws.Root()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
