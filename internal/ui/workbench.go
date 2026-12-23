package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/NodescaleAi/GoCode/internal/editor"
	"github.com/NodescaleAi/GoCode/internal/workspace"
)

type openTab struct {
	path  string
	doc   *editor.Document
	entry *widget.Entry
	item  *container.TabItem
}

// Run starts the GoCode desktop workbench for the supplied workspace.
func Run(ws *workspace.Workspace) {
	a := fyneApp()
	w := a.NewWindow("GoCode")
	w.Resize(fyne.NewSize(1280, 800))

	tabs := container.NewAppTabs()
	tabs.SetTabLocation(container.TabLocationTop)

	openTabs := make(map[string]*openTab)
	var active *openTab
	var currentDir = "."

	fileList := widget.NewList(
		func() int { return 0 },
		func() fyne.CanvasObject { return widget.NewLabel("file") },
		func(id widget.ListItemID, obj fyne.CanvasObject) {},
	)
	entries := make([]workspace.Entry, 0)

	refreshFiles := func() {
		items, err := ws.List(currentDir)
		if err != nil {
			dialogError(w, "Explorer", err)
			return
		}
		entries = items
		fileList.Length = func() int { return len(entries) }
		fileList.UpdateItem = func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(entries) {
				return
			}
			prefix := "   "
			if entries[id].IsDir {
				prefix = "▸  "
			}
			obj.(*widget.Label).SetText(prefix + entries[id].Name)
		}
		fileList.Refresh()
	}

	openFile := func(path string) {
		if existing, ok := openTabs[path]; ok {
			active = existing
			tabs.Select(existing.item)
			return
		}

		data, err := ws.ReadFile(path)
		if err != nil {
			dialogError(w, "Open file", err)
			return
		}

		doc := editor.NewDocument(string(data))
		entry := widget.NewMultiLineEntry()
		entry.SetText(string(data))
		entry.SetPlaceHolder("Start writing code...")
		entry.OnChanged = func(value string) {
			doc.SetText(value)
		}
		entry.Wrapping = fyne.TextWrapOff

		tab := &openTab{path: path, doc: doc, entry: entry}
		tab.item = container.NewTabItem(filepath.Base(path), container.NewScroll(entry))
		openTabs[path] = tab
		active = tab
		tabs.Append(tab.item)
		tabs.Select(tab.item)
	}

	fileList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(entries) {
			return
		}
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
		if active == nil {
			return
		}
		if err := ws.WriteFile(active.path, []byte(active.doc.Text())); err != nil {
			dialogError(w, "Save file", err)
			return
		}
		active.item.Text = filepath.Base(active.path)
		tabs.Refresh()
	}

	saveButton := widget.NewButton("Save", saveActive)
	refreshButton := widget.NewButton("Refresh", refreshFiles)
	header := container.NewHBox(
		widget.NewLabelWithStyle("GoCode", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("  WORKBENCH"),
		layout.NewSpacer(),
		widget.NewLabel(ws.Root()),
		saveButton,
		refreshButton,
	)

	explorerTitle := widget.NewLabelWithStyle("EXPLORER", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	upButton := widget.NewButton("↑  Parent folder", func() {
		if currentDir == "." {
			return
		}
		currentDir = filepath.Dir(currentDir)
		if currentDir == "" {
			currentDir = "."
		}
		refreshFiles()
	})
	sidebar := container.NewBorder(
		container.NewVBox(explorerTitle, upButton, widget.NewSeparator()),
		nil, nil, nil, fileList,
	)

	activityBar := container.NewVBox(
		widget.NewButton("EX", func() {}),
		widget.NewButton("SR", func() {
			widget.NewInformation("Search", "Workspace search is planned for a later milestone.").Show()
		}),
		widget.NewButton("SC", func() {
			widget.NewInformation("Source Control", "Git integration is planned for a later milestone.").Show()
		}),
		layout.NewSpacer(),
		widget.NewLabel("GC"),
	)

	mainSplit := container.NewHSplit(sidebar, tabs)
	mainSplit.Offset = 0.23
	body := container.NewBorder(nil, nil, activityBar, nil, mainSplit)
	w.SetContent(container.NewBorder(header, nil, nil, nil, body))

	tabs.OnSelected = func(item *container.TabItem) {
		for _, candidate := range openTabs {
			if candidate.item == item {
				active = candidate
				return
			}
		}
	}

	refreshFiles()
	w.SetOnClosed(func() {
		_ = fmt.Sprintf("GoCode closed")
	})
	w.ShowAndRun()
}

func dialogError(w fyne.Window, title string, err error) {
	fyne.CurrentApp().SendNotification(&fyne.Notification{
		Title:   title,
		Content: strings.TrimSpace(err.Error()),
	})
}
