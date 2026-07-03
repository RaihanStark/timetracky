// Package ui builds the Fyne desktop interface for the time tracker.
package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	xwidget "fyne.io/x/fyne/widget"

	"timetracker/internal/store"
)

// UI holds shared state and wires the tabs together.
type UI struct {
	store      *store.Store
	win        fyne.Window
	refreshers []func()
}

// New constructs the UI bound to the given store and window.
func New(s *store.Store, win fyne.Window) *UI {
	return &UI{store: s, win: win}
}

// register adds a refresh callback invoked whenever data changes.
func (u *UI) register(fn func()) {
	u.refreshers = append(u.refreshers, fn)
}

// refreshAll re-renders every tab from the latest store snapshot.
func (u *UI) refreshAll() {
	for _, fn := range u.refreshers {
		fn()
	}
}

// Build returns the root container: a branded header above the tabbed views.
func (u *UI) Build() fyne.CanvasObject {
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("Journal", theme.GridIcon(), u.buildEntriesTab()),
		container.NewTabItemWithIcon("Clients", theme.AccountIcon(), u.buildClientsTab()),
		container.NewTabItemWithIcon("Projects", theme.FolderIcon(), u.buildProjectsTab()),
		container.NewTabItemWithIcon("Reports", theme.DocumentIcon(), u.buildReportTab()),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	u.refreshAll()

	return tabs
}

// errString is a lightweight error built from a message string.
type errString string

func (e errString) Error() string { return string(e) }

// dateButton returns a button showing a date that, when tapped, opens a
// calendar popup. onChange is called with the picked date.
func (u *UI) dateButton(initial time.Time, onChange func(time.Time)) *widget.Button {
	sel := initial
	btn := widget.NewButtonWithIcon(initial.Format("2006-01-02"), theme.HistoryIcon(), nil)
	btn.Alignment = widget.ButtonAlignLeading
	btn.OnTapped = func() {
		var pop *widget.PopUp
		cal := xwidget.NewCalendar(sel, func(t time.Time) {
			sel = t
			btn.SetText(t.Format("2006-01-02"))
			onChange(t)
			if pop != nil {
				pop.Hide()
			}
		})
		cancel := widget.NewButton("Cancel", func() {
			if pop != nil {
				pop.Hide()
			}
		})
		pop = widget.NewModalPopUp(
			container.NewVBox(cal, cancel),
			u.win.Canvas(),
		)
		pop.Show()
	}
	return btn
}
