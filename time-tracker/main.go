// Command time-tracker is a manual time-tracking desktop app for client
// invoicing, built with Fyne.
package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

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
	defer st.Close()

	a := app.NewWithID("app.garde.timetracker")
	a.Settings().SetTheme(ui.Theme())
	a.SetIcon(ui.Logo())

	w := a.NewWindow("Timetracky")
	w.SetIcon(ui.Logo())

	gui := ui.New(st, w)
	w.SetContent(gui.Build())
	w.Resize(fyne.NewSize(980, 680))
	w.CenterOnScreen()
	w.ShowAndRun()
}
