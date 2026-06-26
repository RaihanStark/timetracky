// Command time-tracker is a manual time-tracking desktop app for client
// invoicing, built with Fyne.
package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"

	"timetracker/internal/store"
	"timetracker/internal/ui"
)

func main() {
	path, err := store.DefaultPath()
	if err != nil {
		log.Fatalf("locating data file: %v", err)
	}
	st, err := store.Open(path)
	if err != nil {
		log.Fatalf("opening store at %s: %v", path, err)
	}

	a := app.NewWithID("app.garde.timetracker")
	a.Settings().SetTheme(theme.DefaultTheme())
	w := a.NewWindow("Time Tracker — Manual Billing")

	gui := ui.New(st, w)
	w.SetContent(gui.Build())
	w.Resize(fyne.NewSize(920, 600))
	w.ShowAndRun()
}
