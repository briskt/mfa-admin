package main

import (
	"net/http"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

const (
	PreferenceAPIURL = "APIURL"
	PreferenceEmail  = "Email"
)

func main() {
	ma := MA{
		app: app.NewWithID("org.sil.gtis.mfa-admin"),
	}

	ma.state.apiURL = ma.app.Preferences().String(PreferenceAPIURL)
	ma.state.email = ma.app.Preferences().String(PreferenceEmail)
	ma.state.client = &http.Client{Timeout: 10 * time.Second}

	ma.window = ma.app.NewWindow("MFA Admin")
	ma.window.Resize(fyne.NewSize(800, 600))
	ma.Run()
}
