package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(darkWithCustomText{})
	w := a.NewWindow("SpaceTraders Client")

	// GET tab: fetch agent and show pretty JSON
	getLabel := widget.NewLabel("")
	getLabel.Wrapping = fyne.TextWrapWord
	getScroll := container.NewScroll(getLabel)
	getBtn := widget.NewButton("Fetch Agent", func() {
		getLabel.SetText("Loading...")
		resp, err := http.Get("http://172.21.64.1:5247/my/agent")
		if err != nil {
			getLabel.SetText(fmt.Sprintf("GET error: %v", err))
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var parsed interface{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			// show raw body if not json
			getLabel.SetText(fmt.Sprintf("Response (raw):\n%s", string(body)))
			return
		}
		pretty, _ := json.MarshalIndent(parsed, "", "  ")
		getLabel.SetText(string(pretty))
	})
	getTab := container.NewBorder(getBtn, nil, nil, nil, getScroll)

	// POST tab: send arbitrary JSON and show response
	postLabel := widget.NewLabel("")
	postLabel.Wrapping = fyne.TextWrapWord
	postScroll := container.NewScroll(postLabel)
	postBtn := widget.NewButton("Send Register POST", func() {
		postLabel.SetText("Sending...")
		sample := map[string]interface{}{
			"name":  "example",
			"email": "test@example.com",
		}
		payload, _ := json.Marshal(sample)
		resp, err := http.Post("http://172.21.64.1:5247/register", "application/json", bytes.NewBuffer(payload))
		if err != nil {
			postLabel.SetText(fmt.Sprintf("POST error: %v", err))
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var parsed interface{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			postLabel.SetText(fmt.Sprintf("Response (raw):\n%s", string(body)))
			return
		}
		pretty, _ := json.MarshalIndent(parsed, "", "  ")
		postLabel.SetText(string(pretty))
	})
	postTab := container.NewBorder(postBtn, nil, nil, nil, postScroll)

	tabs := container.NewAppTabs(
		container.NewTabItem("GET /my/agent", getTab),
		container.NewTabItem("POST /register", postTab),
	)

	w.SetContent(tabs)
	w.Resize(fyne.NewSize(1000, 700))
	w.ShowAndRun()
}

// darkWithCustomText wraps the default dark theme but overrides the
// foreground text color so it's readable on dark backgrounds.
type darkWithCustomText struct{}

func (darkWithCustomText) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// use a light gray for primary text to increase contrast
	if name == theme.ColorNameForeground || name == theme.ColorNamePrimary {
		return color.RGBA{R: 220, G: 220, B: 220, A: 255}
	}
	return theme.DarkTheme().Color(name, variant)
}

func (darkWithCustomText) Font(s fyne.TextStyle) fyne.Resource {
	return theme.DarkTheme().Font(s)
}

func (darkWithCustomText) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DarkTheme().Icon(n)
}

func (darkWithCustomText) Size(n fyne.ThemeSizeName) float32 {
	return theme.DarkTheme().Size(n)
}
