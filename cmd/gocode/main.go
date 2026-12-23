package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/NodescaleAi/GoCode/internal/app"
	"github.com/NodescaleAi/GoCode/internal/workspace"
)

func main() {
	showVersion := flag.Bool("version", false, "print version information")
	workspacePath := flag.String("workspace", "", "open a workspace directory")
	flag.Parse()

	application := app.New()

	if *showVersion {
		fmt.Printf("%s %s\n", application.Name, application.Version)
		return
	}

	fmt.Printf("%s %s — Go desktop editor foundation\n", application.Name, application.Version)

	if *workspacePath == "" {
		fmt.Println("No workspace selected. Use -workspace <directory>.")
		return
	}

	ws, err := workspace.Open(*workspacePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open workspace: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Workspace ready: %s\n", ws.Root())
}
