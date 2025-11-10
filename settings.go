package main

import (
	"errors"
	"regexp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (ma *MA) settingsMenuItem() *fyne.MenuItem {
	apiURL := ma.state.apiURL
	apiURLBinding := binding.BindString(&apiURL)

	apiURLEntry := widget.NewEntryWithData(apiURLBinding)
	apiURLEntry.Validator = func(s string) error {
		urlRegexp := regexp.MustCompile(`^https?://[a-zA-Z.:0-9-]+$`)
		if !urlRegexp.MatchString(s) {
			return errors.New("invalid URL")
		}
		return nil
	}
	formItems := []*widget.FormItem{widget.NewFormItem("API URL", apiURLEntry)}

	callback := func(ok bool) {
		if ok {
			ma.state.apiURL = apiURL
			ma.app.Preferences().SetString(PreferenceAPIURL, apiURL)
			return
		}
		_ = apiURLBinding.Set(ma.state.apiURL)
	}

	return fyne.NewMenuItem("Settings", func() {
		form := dialog.NewForm("Settings", "OK", "Cancel", formItems, callback, ma.window)
		form.Resize(fyne.NewSize(600, 300))
		form.Show()
	})
}
