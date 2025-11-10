package main

import (
	"net/http"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// MA keeps the MFA Admin app state.
type MA struct {
	app    fyne.App
	window fyne.Window
	state  State
}

// State keeps the non-UI portion of the app state.
type State struct {
	apiURL    string
	email     string
	client    *http.Client
	apiKey    string
	apiSecret string
}

// Run creates the app content and calls the Fyne run loop.
func (ma *MA) Run() {
	ma.window.SetMainMenu(ma.mainMenu())
	ma.window.SetContent(ma.uiContent())
	ma.window.ShowAndRun()
}

// mainMenu creates the menu bar.
func (ma *MA) mainMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		fyne.NewMenu("File",
			ma.settingsMenuItem(),
		),
		fyne.NewMenu("Help",
			fyne.NewMenuItem("About", func() {
				u, _ := url.Parse("https://github.com/briskt/mfa-admin")
				_ = ma.app.OpenURL(u)
			}),
		),
	)
}

// uiContent creates the UI content.
func (ma *MA) uiContent() fyne.CanvasObject {
	return container.NewAppTabs(
		ma.createKeyTab(),
		ma.rotateKeyTab(),
	)
}
