package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/NodescaleAi/GoCode/internal/app"
	"github.com/NodescaleAi/GoCode/internal/ui"
	"github.com/NodescaleAi/GoCode/internal/workspace"
)

func main() {
	showVersion := flag.Bool("version", false, "print version information")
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

	ui.Run(ws)
}
