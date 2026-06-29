package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"timetracker/internal/model"
	"timetracker/internal/report"
)

// buildReportTab lets the user generate a time-tracking report for a client
// over a date range, preview it, export it as PDF, and mark the included
// entries as billed.
func (u *UI) buildReportTab() fyne.CanvasObject {
	var data model.Data

	clientSel := widget.NewSelect(nil, nil)
	unbilled := widget.NewCheck("Only unbilled entries", nil)
	unbilled.SetChecked(true)

	now := today()
	fromDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	toDate := now
	fromBtn := u.dateButton(fromDate, func(t time.Time) { fromDate = t })
	toBtn := u.dateButton(toDate, func(t time.Time) { toDate = t })

	output := widget.NewMultiLineEntry()
	output.TextStyle = fyne.TextStyle{Monospace: true}
	output.Wrapping = fyne.TextWrapOff
	output.SetPlaceHolder("Generated report will appear here…")

	var current report.Report
	var haveReport bool

	refresh := func() {
		data = u.store.Snapshot()
		opts := make([]string, len(data.Clients))
		for i, c := range data.Clients {
			opts[i] = c.Name
		}
		clientSel.Options = opts
		clientSel.Refresh()
	}
	u.register(refresh)

	resolve := func() (model.Client, time.Time, time.Time, bool) {
		var client model.Client
		var found bool
		for _, c := range data.Clients {
			if c.Name == clientSel.Selected {
				client = c
				found = true
			}
		}
		if !found {
			dialog.ShowError(errString("Select a client"), u.win)
			return client, time.Time{}, time.Time{}, false
		}
		from := fromDate
		to := toDate.Add(24*time.Hour - time.Second) // inclusive of the whole day
		if to.Before(from) {
			dialog.ShowError(errString("\"To\" date is before \"From\" date"), u.win)
			return client, time.Time{}, time.Time{}, false
		}
		return client, from, to, true
	}

	genBtn := widget.NewButtonWithIcon("Generate", theme.SearchIcon(), func() {
		client, from, to, ok := resolve()
		if !ok {
			return
		}
		current = report.Build(client, data.Entries, from, to, unbilled.Checked)
		haveReport = true
		if len(current.Lines) == 0 {
			output.SetText("No matching time entries in this period.")
			return
		}
		output.SetText(current.Text())
	})

	exportBtn := widget.NewButtonWithIcon("Export PDF", theme.DownloadIcon(), func() {
		if !haveReport || len(current.Lines) == 0 {
			dialog.ShowInformation("Nothing to export", "Generate a report first.", u.win)
			return
		}
		pdfBytes, err := current.PDF()
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
			if err != nil || w == nil {
				return
			}
			defer w.Close()
			if _, err := w.Write(pdfBytes); err != nil {
				dialog.ShowError(err, u.win)
				return
			}
			dialog.ShowInformation("Exported", "Report saved as PDF.", u.win)
		}, u.win)
		fd.SetFileName(current.Number + ".pdf")
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".pdf"}))
		fd.Show()
	})

	markBtn := widget.NewButtonWithIcon("Mark as billed", theme.ConfirmIcon(), func() {
		if !haveReport || len(current.Lines) == 0 {
			dialog.ShowInformation("Nothing to mark", "Generate a report first.", u.win)
			return
		}
		client, from, to, ok := resolve()
		if !ok {
			return
		}
		ids := map[string]bool{}
		for _, e := range data.Entries {
			if e.ClientID != client.ID || e.Date.Before(from) || e.Date.After(to) {
				continue
			}
			if unbilled.Checked && e.Billed {
				continue
			}
			ids[e.ID] = true
		}
		dialog.ShowConfirm("Mark as billed",
			"Mark these entries as billed so they're excluded from future unbilled reports?",
			func(yes bool) {
				if !yes {
					return
				}
				if err := u.store.MarkBilled(ids, true); err != nil {
					dialog.ShowError(err, u.win)
					return
				}
				u.refreshAll()
				dialog.ShowInformation("Done", "Entries marked as billed.", u.win)
			}, u.win)
	})

	genBtn.Importance = widget.HighImportance

	controls := surface(container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Client", clientSel),
			widget.NewFormItem("From", fromBtn),
			widget.NewFormItem("To", toBtn),
			widget.NewFormItem("", unbilled),
		),
		widget.NewSeparator(),
		container.NewHBox(genBtn, exportBtn, markBtn),
	))

	top := container.NewVBox(
		pageHeader("Reports", "Generate a billing report and export it as PDF", nil),
		container.NewPadded(controls),
		container.NewPadded(muted("Preview")),
	)

	return container.NewBorder(top, nil, nil, nil,
		container.NewPadded(surface(output)))
}
