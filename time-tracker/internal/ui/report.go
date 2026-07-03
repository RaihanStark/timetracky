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

// buildReportTab lets the user generate either a weekly journal report or a
// billing report for a client, preview it, and export it as PDF.
func (u *UI) buildReportTab() fyne.CanvasObject {
	var data model.Data

	output := widget.NewMultiLineEntry()
	output.TextStyle = fyne.TextStyle{Monospace: true}
	output.Wrapping = fyne.TextWrapOff
	output.SetPlaceHolder("Generated report will appear here…")

	weeklyControls, refreshWeekly := u.buildWeeklyControls(&data, output)
	billingControls, refreshBilling := u.buildBillingControls(&data, output)

	controlHost := container.NewStack(weeklyControls)

	typeSel := widget.NewSelect([]string{"Weekly journal", "Billing"}, func(s string) {
		if s == "Billing" {
			controlHost.Objects = []fyne.CanvasObject{billingControls}
		} else {
			controlHost.Objects = []fyne.CanvasObject{weeklyControls}
		}
		controlHost.Refresh()
		output.SetText("")
	})
	typeSel.SetSelected("Weekly journal")

	refresh := func() {
		data = u.store.Snapshot()
		refreshWeekly()
		refreshBilling()
	}
	u.register(refresh)

	top := container.NewVBox(
		pageHeader("Reports", "Share weekly progress with clients, or export a billing report", nil),
		container.NewPadded(container.NewBorder(nil, nil, widget.NewLabel("Report type"), nil, typeSel)),
		container.NewPadded(controlHost),
		container.NewPadded(muted("Preview")),
	)

	return container.NewBorder(top, nil, nil, nil,
		container.NewPadded(surface(output)))
}

// buildWeeklyControls returns the weekly-report control panel and a refresh
// callback that repopulates its client/project selects from *data.
func (u *UI) buildWeeklyControls(data *model.Data, output *widget.Entry) (fyne.CanvasObject, func()) {
	clientSel := widget.NewSelect(nil, nil)
	projectSel := widget.NewSelect(nil, nil)
	projectSel.PlaceHolder = "All projects"
	planNotes := widget.NewMultiLineEntry()
	planNotes.SetMinRowsVisible(3)
	planNotes.SetPlaceHolder("Coming up next week (optional)…")

	weekStart := report.WeekStartFor(today())
	weekBtn := u.dateButton(weekStart, func(t time.Time) { weekStart = report.WeekStartFor(t) })

	setProjects := func(clientName string) {
		opts := []string{"All projects"}
		for _, c := range data.Clients {
			if c.Name == clientName {
				for _, p := range data.ProjectsForClient(c.ID) {
					opts = append(opts, p.Name)
				}
			}
		}
		projectSel.Options = opts
		projectSel.SetSelected("All projects")
		projectSel.Refresh()
	}
	clientSel.OnChanged = func(name string) { setProjects(name) }

	var current report.WeeklyReport
	var have bool

	resolve := func() (model.Client, *model.Project, bool) {
		var client model.Client
		var found bool
		for _, c := range data.Clients {
			if c.Name == clientSel.Selected {
				client, found = c, true
			}
		}
		if !found {
			dialog.ShowError(errString("Select a client"), u.win)
			return client, nil, false
		}
		var project *model.Project
		if projectSel.Selected != "" && projectSel.Selected != "All projects" {
			for _, p := range data.ProjectsForClient(client.ID) {
				if p.Name == projectSel.Selected {
					pp := p
					project = &pp
				}
			}
		}
		return client, project, true
	}

	genBtn := widget.NewButtonWithIcon("Generate", theme.SearchIcon(), func() {
		client, project, ok := resolve()
		if !ok {
			return
		}
		current = report.BuildWeekly(client, project, data.Entries, weekStart, planNotes.Text)
		have = true
		output.SetText(current.Text())
	})
	genBtn.Importance = widget.HighImportance

	exportBtn := widget.NewButtonWithIcon("Export PDF", theme.DownloadIcon(), func() {
		if !have {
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
			dialog.ShowInformation("Exported", "Weekly report saved as PDF.", u.win)
		}, u.win)
		fd.SetFileName(current.Number + ".pdf")
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".pdf"}))
		fd.Show()
	})

	controls := surface(container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Client", clientSel),
			widget.NewFormItem("Project", projectSel),
			widget.NewFormItem("Week of", weekBtn),
			widget.NewFormItem("Next week", planNotes),
		),
		widget.NewSeparator(),
		container.NewHBox(genBtn, exportBtn),
	))

	refresh := func() {
		opts := make([]string, len(data.Clients))
		for i, c := range data.Clients {
			opts[i] = c.Name
		}
		sel := clientSel.Selected
		clientSel.Options = opts
		clientSel.Refresh()
		if sel != "" {
			setProjects(sel)
		}
	}

	return controls, refresh
}

// buildBillingControls returns the billing-report control panel (the original
// invoice flow) and a refresh callback that repopulates its client select.
func (u *UI) buildBillingControls(data *model.Data, output *widget.Entry) (fyne.CanvasObject, func()) {
	clientSel := widget.NewSelect(nil, nil)
	unbilled := widget.NewCheck("Only unbilled entries", nil)
	unbilled.SetChecked(true)

	now := today()
	fromDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	toDate := now
	fromBtn := u.dateButton(fromDate, func(t time.Time) { fromDate = t })
	toBtn := u.dateButton(toDate, func(t time.Time) { toDate = t })

	var current report.Report
	var haveReport bool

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
	genBtn.Importance = widget.HighImportance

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

	refresh := func() {
		opts := make([]string, len(data.Clients))
		for i, c := range data.Clients {
			opts[i] = c.Name
		}
		clientSel.Options = opts
		clientSel.Refresh()
	}

	return controls, refresh
}
