package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

var desktopApp fyne.App

func fyneApp() fyne.App {
	if desktopApp == nil {
		desktopApp = app.NewWithID("ai.nodescale.gocode")
		desktopApp.Settings().SetTheme(theme.DarkTheme())
	}
	return desktopApp
}
