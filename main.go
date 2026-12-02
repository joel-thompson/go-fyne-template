package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	window := a.NewWindow("Hello, Fyne!")
	greeting, button := newGreeting()
	window.SetContent(container.NewCenter(container.NewVBox(greeting, button)))
	window.Resize(fyne.NewSize(360, 200))
	window.ShowAndRun()
}

func newGreeting() (*widget.Label, *widget.Button) {
	greeting := widget.NewLabel("Hello, world!")
	greeting.Alignment = fyne.TextAlignCenter

	button := widget.NewButton("Say hello", func() {
		greeting.SetText("Hello from Fyne!")
	})

	return greeting, button
}
