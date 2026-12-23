package ui

import (
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/NodescaleAi/GoCode/internal/editor"
	"github.com/NodescaleAi/GoCode/internal/workspace"
)

type openTab struct {
	path string
	doc *editor.Document
	entry *widget.Entry
	item *container.TabItem
}

// Run starts the GoCode desktop workbench. Its layout takes inspiration from
// the familiar VS Code / RSCode workbench without copying their implementation.
func Run(ws *workspace.Workspace) {
	a := fyneApp()
	w := a.NewWindow("GoCode")
	w.Resize(fyne.NewSize(1360, 860))

	tabs := container.NewAppTabs()
	tabs.SetTabLocation(container.TabLocationTop)
	openTabs := make(map[string]*openTab)
	var active *openTab
	currentDir := "."

	entries := make([]workspace.Entry, 0)
	fileList := widget.NewList(
		func() int { return len(entries) },
		func() fyne.CanvasObject { return widget.NewLabel("file") },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(entries) { return }
			prefix := "    "
			if entries[id].IsDir { prefix = "▸   " }
			obj.(*widget.Label).SetText(prefix + entries[id].Name)
		},
	)

	refreshFiles := func() {
		items, err := ws.List(currentDir)
		if err != nil { dialog.ShowError(err, w); return }
		entries = items
		fileList.Refresh()
	}

	openFile := func(path string) {
		if existing, ok := openTabs[path]; ok {
			active = existing
			tabs.Select(existing.item)
			return
		}
		data, err := ws.ReadFile(path)
		if err != nil { dialog.ShowError(err, w); return }

		doc := editor.NewDocument(string(data))
		entry := widget.NewMultiLineEntry()
		entry.SetText(string(data))
		entry.SetPlaceHolder("// Start writing code...")
		entry.Wrapping = fyne.TextWrapOff
		entry.OnChanged = func(value string) { doc.SetText(value) }

		tab := &openTab{path:path, doc:doc, entry:entry}
		tab.item = container.NewTabItem(filepath.Base(path), container.NewScroll(entry))
		openTabs[path] = tab
		active = tab
		tabs.Append(tab.item)
		tabs.Select(tab.item)
	}

	fileList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(entries) { return }
		selected := entries[id]
		if selected.IsDir {
			currentDir = filepath.Join(currentDir, selected.Name)
			refreshFiles()
			return
		}
		openFile(selected.Path)
		fileList.UnselectAll()
	}

	saveActive := func() {
		if active == nil { return }
		if err := ws.WriteFile(active.path, []byte(active.doc.Text())); err != nil {
			dialog.ShowError(err, w)
			return
		}
		dialog.ShowInformation("GoCode", "Saved "+active.path, w)
	}

	// Top title / command center row.
	commandCenter := widget.NewEntry()
	commandCenter.SetPlaceHolder("Search files, commands, and settings")
	commandCenter.SetText("")
	commandCenter.Resize(fyne.NewSize(420, 34))
	titlebar := container.NewHBox(
		widget.NewLabelWithStyle("GoCode", fyne.TextAlignLeading, fyne.TextStyle{Bold:true}),
		widget.NewButton("File", func(){ dialog.ShowInformation("File", "Workspace file commands are being expanded.", w) }),
		widget.NewButton("Edit", func(){ dialog.ShowInformation("Edit", "Editing commands are being expanded.", w) }),
		widget.NewButton("Selection", func(){ dialog.ShowInformation("Selection", "Selection commands are planned.", w) }),
		widget.NewButton("View", func(){ dialog.ShowInformation("View", "Workbench layout controls are planned.", w) }),
		layout.NewSpacer(),
		commandCenter,
		layout.NewSpacer(),
		widget.NewButton("Save", saveActive),
		widget.NewButton("↻", refreshFiles),
	)

	// Activity bar and primary sidebar.
	explorerButton := widget.NewButton("▤", func(){})
	searchButton := widget.NewButton("⌕", func(){
		dialog.ShowInformation("Search", "Workspace-wide text search is coming in a later milestone.", w)
	})
	sourceControlButton := widget.NewButton("⑂", func(){
		dialog.ShowInformation("Source Control", "Git integration is planned.", w)
	})
	extensionsButton := widget.NewButton("▦", func(){
		dialog.ShowInformation("Extensions", "Extension support is planned.", w)
	})
	activityBar := container.NewVBox(
		explorerButton, searchButton, sourceControlButton, extensionsButton,
		layout.NewSpacer(),
		widget.NewButton("⚙", func(){ dialog.ShowInformation("Settings", "Settings editor is planned.", w) }),
	)

	explorerTitle := widget.NewLabelWithStyle("EXPLORER", fyne.TextAlignLeading, fyne.TextStyle{Bold:true})
	workspaceTitle := widget.NewLabelWithStyle(strings.ToUpper(filepath.Base(ws.Root())), fyne.TextAlignLeading, fyne.TextStyle{Bold:true})
	upButton := widget.NewButton("↑  Parent folder", func(){
		if currentDir == "." { return }
		currentDir = filepath.Dir(currentDir)
		if currentDir == "" { currentDir = "." }
		refreshFiles()
	})
	sidebarHeader := container.NewVBox(
		explorerTitle,
		workspaceTitle,
		upButton,
		widget.NewSeparator(),
	)
	sidebar := container.NewBorder(sidebarHeader, nil, nil, nil, fileList)

	// Editor toolbar and bottom panel.
	editorToolbar := container.NewHBox(
		widget.NewLabel("GoCode  /  Editor"),
		layout.NewSpacer(),
		widget.NewButton("Split Editor", func(){
			dialog.ShowInformation("Editor Groups", "Split editor groups are planned.", w)
		}),
	)
	panelTabs := container.NewAppTabs(
		container.NewTabItem("PROBLEMS", widget.NewLabel("No problems reported.")),
		container.NewTabItem("OUTPUT", widget.NewLabel("GoCode output will appear here.")),
		container.NewTabItem("TERMINAL", widget.NewLabel("Integrated terminal is planned for a later milestone.")),
	)
	panelTabs.SetTabLocation(container.TabLocationBottom)
	panelTabs.Resize(fyne.NewSize(800, 150))

	editorArea := container.NewBorder(editorToolbar, panelTabs, nil, nil, tabs)
	mainSplit := container.NewHSplit(sidebar, editorArea)
	mainSplit.Offset = 0.23

	workbench := container.NewBorder(nil, nil, activityBar, nil, mainSplit)

	statusBar := container.NewHBox(
		widget.NewLabel("GoCode"),
		widget.NewLabel("  ●  Ready"),
		layout.NewSpacer(),
		widget.NewLabel("Go workspace"),
		widget.NewLabel("UTF-8"),
		widget.NewLabel("LF"),
		widget.NewLabel("GoCode Workbench"),
	)
	w.SetContent(container.NewBorder(titlebar, statusBar, nil, nil, workbench))

	tabs.OnSelected = func(item *container.TabItem) {
		for _, candidate := range openTabs {
			if candidate.item == item { active = candidate; return }
		}
	}

	refreshFiles()
	w.ShowAndRun()
}
