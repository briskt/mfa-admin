package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"log"
	"net/http"
	"regexp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (ma *MA) createKeyTab() *container.TabItem {
	form := ma.createKeyForm(
		requiredTextEntry(binding.BindString(&ma.state.apiKey)),
		requiredTextEntry(binding.BindString(&ma.state.apiSecret)),
		emailEntry(binding.BindString(&ma.state.email)),
	)

	title := widget.NewLabelWithStyle("Create API Key", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	content := container.NewVBox(title, form, layout.NewSpacer())

	return container.NewTabItem("Create Key", content)
}

func (ma *MA) createKeyForm(apiKeyEntry, apiSecretEntry, emailEntry *widget.Entry) *widget.Form {
	form := widget.NewForm(
		widget.NewFormItem("API key", apiKeyEntry),
		widget.NewFormItem("API secret", apiSecretEntry),
		widget.NewFormItem("Email address", emailEntry),
	)
	form.OnSubmit = func() {
		ma.app.Preferences().SetString(PreferenceEmail, ma.state.email)

		keyValue, err := ma.callNewKeyEndpoint()
		if err != nil {
			log.Println(err)
			dialog.ShowError(err, ma.window)
			return
		}

		apiSecret, err := ma.callActivateKeyEndpoint(keyValue)
		if err != nil {
			log.Println(err)
			dialog.ShowError(err, ma.window)
			return
		}

		const message = "New API Key created"
		dialog.ShowCustom("Success", "OK", showKey(message, keyValue, apiSecret, ma.window), ma.window)
	}
	form.SubmitText = "Send request"
	return form
}

func showKey(message, key, secret string, w fyne.Window) fyne.CanvasObject {
	b1 := binding.NewString()
	_ = b1.Set(key)
	label1 := widget.NewLabelWithData(b1)

	copyButton1 := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() {
		if content, err := b1.Get(); err == nil {
			w.Clipboard().SetContent(content)
		}
	})

	b2 := binding.NewString()
	_ = b2.Set(secret)
	label2 := widget.NewLabelWithData(b2)

	copyButton2 := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() {
		if content, err := b2.Get(); err == nil {
			w.Clipboard().SetContent(content)
		}
	})

	content := container.NewVBox(
		container.NewCenter(widget.NewLabel(message)),
		container.NewHBox(canvas.NewText("Key ID", color.Black), layout.NewSpacer()),
		container.NewHBox(label1, copyButton1, layout.NewSpacer()),
		container.NewHBox(canvas.NewText("Key Secret", color.Black), layout.NewSpacer()),
		container.NewHBox(label2, copyButton2, layout.NewSpacer()),
	)

	return content
}

func requiredTextEntry(b binding.ExternalString) *widget.Entry {
	entry := widget.NewEntryWithData(b)
	entry.Validator = func(s string) error {
		if s == "" {
			return errors.New("required")
		}
		return nil
	}
	return entry
}

func emailEntry(emailBinding binding.ExternalString) *widget.Entry {
	entry := widget.NewEntryWithData(emailBinding)
	entry.SetPlaceHolder("admin@example.com")
	entry.Validator = func(s string) error {
		emailRegex := regexp.MustCompile("^[^@]+@[^@]+\\.[^@]+$")
		if !emailRegex.MatchString(s) {
			return errors.New("invalid email address")
		}
		return nil
	}
	return entry
}

func (ma *MA) callNewKeyEndpoint() (string, error) {
	url := ma.state.apiURL + "/api-key"
	log.Printf("new key for email %s, POST to %s", ma.state.email, url)

	reqBody := fmt.Sprintf(`{"email":"%s"}`, ma.state.email)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte(reqBody)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mfa-admin")
	req.Header.Set("x-mfa-apikey", ma.state.apiKey)
	req.Header.Set("x-mfa-apisecret", ma.state.apiSecret)
	resp, err := ma.state.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("non-success response status %s", resp.Status)
		body, _ := io.ReadAll(resp.Body)
		log.Printf("failed to request new key, %s, body:  %s", err, body)
		return "", err
	}
	var respBody map[string]string
	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return "", fmt.Errorf("failed to decode response body: %w", err)
	}
	return respBody["apiKeyValue"], nil
}

func (ma *MA) callActivateKeyEndpoint(key string) (string, error) {
	url := ma.state.apiURL + "/api-key/activate"
	log.Printf("activate key for email %s, POST to %s", ma.state.email, url)

	reqBody := `{"email":"` + ma.state.email + `","apiKeyValue":"` + key + `"}`
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte(reqBody)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mfa-admin")
	req.Header.Set("x-mfa-apikey", ma.state.apiKey)
	req.Header.Set("x-mfa-apisecret", ma.state.apiSecret)
	resp, err := ma.state.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("non-success response status %s", resp.Status)
		body, _ := io.ReadAll(resp.Body)
		log.Printf("failed to activate new key, %s, body:  %s", err, body)
		return "", err
	}
	var respBody map[string]string
	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return "", fmt.Errorf("failed to decode response body: %w", err)
	}
	return respBody["apiSecret"], nil
}

func (ma *MA) rotateKeyTab() *container.TabItem {
	form := ma.rotateKeyForm(
		requiredTextEntry(binding.BindString(&ma.state.apiKey)),
		requiredTextEntry(binding.BindString(&ma.state.apiSecret)),
	)

	title := widget.NewLabelWithStyle("Rotate API Key", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	content := container.NewVBox(title, form, layout.NewSpacer())

	return container.NewTabItem("Rotate Key", content)
}

func (ma *MA) rotateKeyForm(apiKeyEntry, apiSecretEntry *widget.Entry) *widget.Form {
	var newAPIKey, newAPISecret string
	form := widget.NewForm(
		widget.NewFormItem("Current API key", apiKeyEntry),
		widget.NewFormItem("Current API secret", apiSecretEntry),
		widget.NewFormItem("New API key", requiredTextEntry(binding.BindString(&newAPIKey))),
		widget.NewFormItem("New API secret", requiredTextEntry(binding.BindString(&newAPISecret))),
	)

	form.OnSubmit = func() {
		stats, err := ma.callRotateKeyEndpoint(newAPIKey, newAPISecret)
		if err != nil {
			log.Println(err)
			dialog.ShowError(err, ma.window)
			return
		}
		message := fmt.Sprintf("Rotation status: %v", stats)
		dialog.ShowInformation("Success", message, ma.window)
	}
	form.SubmitText = "Send request"
	return form
}

func (ma *MA) callRotateKeyEndpoint(newKey, newSecret string) (string, error) {
	url := ma.state.apiURL + "/api-key/rotate"
	log.Printf("rotate key %s, POST to %s", ma.state.apiKey, url)

	reqBody := `{"newKeyId":"` + newKey + `","newKeySecret":"` + newSecret + `"}`
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte(reqBody)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mfa-admin")
	req.Header.Set("x-mfa-apikey", ma.state.apiKey)
	req.Header.Set("x-mfa-apisecret", ma.state.apiSecret)
	resp, err := ma.state.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("non-success response status %s", resp.Status)
		body, _ := io.ReadAll(resp.Body)
		log.Printf("failed to activate new key, %s, body:  %s", err, body)
		return "", err
	}
	// var respBody BatchStats
	// err = json.NewDecoder(resp.Body).Decode(&respBody)
	// if err != nil {
	// 	return "", fmt.Errorf("failed to decode response body: %w", err)
	// }
	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

// CompletionStats stores the number of records processed in a batch operation
type CompletionStats struct {
	Complete   int `json:"complete"`
	Incomplete int `json:"incomplete"`
}

// BatchStats stores the number of TOTP and Webauth records processed in a batch operation
type BatchStats struct {
	TOTP     CompletionStats `json:"totp"`
	Webauthn CompletionStats `json:"webauthn"`
}
