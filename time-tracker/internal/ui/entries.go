package ui

import (
	"image/color"
	"sort"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"timetracker/internal/model"
)

// buildEntriesTab renders the work journal: a reverse-chronological feed of
// entries grouped by day and filterable by client and project.
func (u *UI) buildEntriesTab() fyne.CanvasObject {
	var data model.Data
	filterClientID := ""  // "" == all clients
	filterProjectID := "" // "" == all projects

	clientFilter := widget.NewSelect(nil, nil)
	clientFilter.PlaceHolder = "All clients"
	projectFilter := widget.NewSelect(nil, nil)
	projectFilter.PlaceHolder = "All projects"
	projectFilter.Disable()

	feed := container.NewVBox()
	totalsStrip := container.NewHBox()

	rebuild := func() {
		var entries []model.TimeEntry
		for _, e := range data.Entries {
			if filterClientID != "" && e.ClientID != filterClientID {
				continue
			}
			if filterProjectID != "" && e.ProjectID != filterProjectID {
				continue
			}
			entries = append(entries, e)
		}
		// Newest first.
		sort.Slice(entries, func(i, j int) bool { return entries[i].Date.After(entries[j].Date) })

		feed.Objects = nil
		if len(entries) == 0 {
			empty := widget.NewLabel("No journal entries yet. Click “Add entry” to log your first one.")
			empty.Alignment = fyne.TextAlignCenter
			feed.Add(container.NewPadded(empty))
		} else {
			dayMin := map[string]int{}
			for _, e := range entries {
				dayMin[e.Date.Format("2006-01-02")] += e.Minutes
			}
			curKey := ""
			for _, e := range entries {
				key := e.Date.Format("2006-01-02")
				if key != curKey {
					curKey = key
					feed.Add(dayHeader(e.Date, dayMin[key]))
				}
				feed.Add(u.entryCard(data, e))
			}
		}
		feed.Refresh()

		// Footer: totals for the current calendar month within the active filter.
		now := today()
		var monthMin int
		var monthAmt float64
		for _, e := range entries {
			if e.Date.Year() == now.Year() && e.Date.Month() == now.Month() {
				monthMin += e.Minutes
				monthAmt += e.Amount()
			}
		}
		fg := theme.Color(theme.ColorNameForeground)
		primary := theme.Color(theme.ColorNamePrimary)
		var billable fyne.CanvasObject
		if filterClientID != "" {
			var curCode string
			if c := data.ClientByID(filterClientID); c != nil {
				curCode = c.Currency
			}
			billable = statInline("Billable this month", model.FormatMoney(monthAmt, curCode), primary)
		} else {
			billable = statInline("Billable this month", "Filter by client",
				theme.Color(theme.ColorNamePlaceHolder))
		}
		totalsStrip.Objects = []fyne.CanvasObject{
			statInline("Logged this month", model.FormatDuration(monthMin), fg),
			layout.NewSpacer(),
			billable,
		}
		totalsStrip.Refresh()
	}

	// setProjectFilter repopulates the project dropdown for the active client,
	// preserving the current selection when it is still valid.
	setProjectFilter := func() {
		prev := projectFilter.Selected
		opts := []string{"All projects"}
		if filterClientID != "" {
			for _, p := range data.ProjectsForClient(filterClientID) {
				opts = append(opts, p.Name)
			}
			projectFilter.Enable()
		} else {
			projectFilter.Disable()
		}
		projectFilter.Options = opts
		keep := "All projects"
		for _, o := range opts {
			if o == prev && prev != "" {
				keep = prev
			}
		}
		projectFilter.SetSelected(keep)
		projectFilter.Refresh()
	}

	clientFilter.OnChanged = func(s string) {
		filterClientID = ""
		for _, c := range data.Clients {
			if c.Name == s {
				filterClientID = c.ID
			}
		}
		filterProjectID = ""
		setProjectFilter()
		rebuild()
	}
	projectFilter.OnChanged = func(s string) {
		filterProjectID = ""
		if filterClientID != "" && s != "All projects" {
			for _, p := range data.ProjectsForClient(filterClientID) {
				if p.Name == s {
					filterProjectID = p.ID
				}
			}
		}
		rebuild()
	}

	refresh := func() {
		data = u.store.Snapshot()
		opts := []string{"All clients"}
		for _, c := range data.Clients {
			opts = append(opts, c.Name)
		}
		sel := clientFilter.Selected
		clientFilter.Options = opts
		clientFilter.Refresh()
		if sel == "" {
			clientFilter.SetSelected("All clients")
		}
		setProjectFilter()
		rebuild()
	}
	u.register(refresh)

	addBtn := widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
		if len(data.Clients) == 0 {
			dialog.ShowInformation("No clients",
				"Add a client first (Clients tab) before logging work.", u.win)
			return
		}
		u.entryForm(model.TimeEntry{Date: today()}, false, nil)
	})
	addBtn.Importance = widget.HighImportance

	filters := container.NewHBox(
		widget.NewIcon(theme.AccountIcon()), clientFilter,
		widget.NewIcon(theme.FolderIcon()), projectFilter,
	)
	top := container.NewVBox(
		pageHeader("Journal", "Your work log — newest first", addBtn),
		container.NewPadded(filters),
	)
	bottom := container.NewVBox(widget.NewSeparator(), container.NewPadded(totalsStrip))

	return container.NewBorder(top, bottom, nil, nil,
		container.NewVScroll(container.NewPadded(feed)))
}

// dayHeader renders a day separator showing the date and that day's total time.
func dayHeader(date time.Time, minutes int) fyne.CanvasObject {
	label := date.Format("Monday, 2 Jan 2006")
	switch {
	case sameDay(date, today()):
		label = "Today · " + date.Format("Mon, 2 Jan")
	case sameDay(date, today().AddDate(0, 0, -1)):
		label = "Yesterday · " + date.Format("Mon, 2 Jan")
	}
	title := widget.NewLabel(label)
	title.TextStyle = fyne.TextStyle{Bold: true}
	dur := muted(model.FormatDuration(minutes))
	return container.NewPadded(container.NewBorder(nil, nil, title, dur))
}

// entryCard renders a single journal entry as a card with its badges, duration,
// and edit/delete actions.
func (u *UI) entryCard(data model.Data, e model.TimeEntry) fyne.CanvasObject {
	clientName := "(deleted)"
	currency := "USD"
	if c := data.ClientByID(e.ClientID); c != nil {
		clientName = c.Name
		currency = c.Currency
	}
	projectName := ""
	if e.ProjectID != "" {
		if p := data.ProjectByID(e.ProjectID); p != nil {
			projectName = p.Name
		}
	}

	titleText := widget.NewLabel(clientName)
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleRow := container.NewHBox(titleText)
	if projectName != "" {
		titleRow.Add(muted("· " + projectName))
	}
	if e.Highlight {
		titleRow.Add(pill("★ HIGHLIGHT", theme.Color(theme.ColorNamePrimary)))
	}
	if e.Blocker {
		titleRow.Add(pill("⚠ BLOCKER", theme.Color(theme.ColorNameWarning)))
	}
	if e.Billed {
		titleRow.Add(pill("BILLED", theme.Color(theme.ColorNameSuccess)))
	}

	metaRow := container.NewHBox()
	if e.Category != "" {
		metaRow.Add(pill(e.Category, theme.Color(theme.ColorNameForeground)))
	}
	if e.Status != "" {
		metaRow.Add(pill(e.Status, statusColor(e.Status)))
	}
	if len(e.Tags) > 0 {
		metaRow.Add(muted(model.TagsString(e.Tags)))
	}

	desc := e.Description
	if desc == "" {
		desc = "(no description)"
	}
	descLabel := widget.NewLabel(desc)
	descLabel.Wrapping = fyne.TextWrapWord

	dur := canvas.NewText(model.FormatDuration(e.Minutes), theme.Color(theme.ColorNamePrimary))
	dur.TextStyle = fyne.TextStyle{Bold: true}
	dur.TextSize = 13
	amt := muted(model.FormatMoney(e.Amount(), currency))

	editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
		u.entryForm(e, true, nil)
	})
	editBtn.Importance = widget.LowImportance
	delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		dialog.ShowConfirm("Delete entry", "Delete this journal entry?", func(ok bool) {
			if !ok {
				return
			}
			if err := u.store.DeleteEntry(e.ID); err != nil {
				dialog.ShowError(err, u.win)
				return
			}
			u.refreshAll()
		}, u.win)
	})
	delBtn.Importance = widget.LowImportance

	left := container.NewVBox(titleRow)
	if len(metaRow.Objects) > 0 {
		left.Add(metaRow)
	}
	left.Add(descLabel)
	// Duration + amount on one line, actions beneath — two compact rows.
	right := container.NewVBox(
		container.NewHBox(layout.NewSpacer(), dur, amt),
		container.NewHBox(layout.NewSpacer(), editBtn, delBtn),
	)
	return surface(container.NewBorder(nil, nil, nil, right, left))
}

// entryForm shows the add/edit dialog for a time entry. onDone, if non-nil, is
// called when the form closes (so a parent day view can refresh/reopen).
func (u *UI) entryForm(e model.TimeEntry, isEdit bool, onDone func()) {
	data := u.store.Snapshot()

	names := make([]string, len(data.Clients))
	for i, c := range data.Clients {
		names[i] = c.Name
	}

	clientID := func(name string) string {
		for _, c := range data.Clients {
			if c.Name == name {
				return c.ID
			}
		}
		return ""
	}

	clientSel := widget.NewSelect(names, nil)
	projectSel := widget.NewSelect(nil, nil)
	projectSel.PlaceHolder = "(none)"
	dateEntry := widget.NewEntry()
	dateEntry.SetPlaceHolder("YYYY-MM-DD")
	desc := widget.NewMultiLineEntry()
	desc.SetMinRowsVisible(3)
	durEntry := widget.NewEntry()
	durEntry.SetPlaceHolder("e.g. 1h30m, 90m, or 1.5")
	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("hourly rate")
	categorySel := widget.NewSelect(model.Categories, nil)
	categorySel.PlaceHolder = "(none)"
	statusSel := widget.NewSelect(model.EntryStatuses, nil)
	statusSel.PlaceHolder = "(none)"
	tagsEntry := widget.NewEntry()
	tagsEntry.SetPlaceHolder("comma, separated, tags")
	highlight := widget.NewCheck("Highlight for client", nil)
	blocker := widget.NewCheck("Blocked / needs attention", nil)
	billed := widget.NewCheck("Already billed", nil)

	// Populate the project dropdown from the selected client's projects.
	setProjects := func(name string) {
		opts := []string{"(none)"}
		for _, p := range data.ProjectsForClient(clientID(name)) {
			opts = append(opts, p.Name)
		}
		projectSel.Options = opts
		if projectSel.Selected == "" {
			projectSel.SetSelected("(none)")
		}
		projectSel.Refresh()
	}

	clientSel.OnChanged = func(name string) {
		setProjects(name)
		// Pre-fill rate from the selected client unless editing.
		if isEdit {
			return
		}
		projectSel.SetSelected("(none)")
		for _, c := range data.Clients {
			if c.Name == name {
				rateEntry.SetText(strconv.FormatFloat(c.HourlyRate, 'f', 2, 64))
			}
		}
	}

	if isEdit {
		if c := data.ClientByID(e.ClientID); c != nil {
			clientSel.SetSelected(c.Name)
		}
		setProjects(clientSel.Selected)
		if p := data.ProjectByID(e.ProjectID); p != nil {
			projectSel.SetSelected(p.Name)
		}
		dateEntry.SetText(e.Date.Format("2006-01-02"))
		desc.SetText(e.Description)
		durEntry.SetText(model.FormatDuration(e.Minutes))
		rateEntry.SetText(strconv.FormatFloat(e.Rate, 'f', 2, 64))
		categorySel.SetSelected(e.Category)
		statusSel.SetSelected(e.Status)
		tagsEntry.SetText(model.TagsString(e.Tags))
		highlight.SetChecked(e.Highlight)
		blocker.SetChecked(e.Blocker)
		billed.SetChecked(e.Billed)
	} else {
		dateEntry.SetText(e.Date.Format("2006-01-02"))
		if len(names) > 0 {
			clientSel.SetSelected(names[0])
		}
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Client", clientSel),
		widget.NewFormItem("Project", projectSel),
		widget.NewFormItem("Date", dateEntry),
		widget.NewFormItem("Description", desc),
		widget.NewFormItem("Duration", durEntry),
		widget.NewFormItem("Category", categorySel),
		widget.NewFormItem("Status", statusSel),
		widget.NewFormItem("Tags", tagsEntry),
		widget.NewFormItem("Rate", rateEntry),
		widget.NewFormItem("", highlight),
		widget.NewFormItem("", blocker),
		widget.NewFormItem("", billed),
	}

	title := "Add Time Entry"
	if isEdit {
		title = "Edit Time Entry"
	}
	d := dialog.NewForm(title, "Save", "Cancel", items, func(ok bool) {
		if onDone != nil {
			defer onDone()
		}
		if !ok {
			return
		}
		cid := clientID(clientSel.Selected)
		if cid == "" {
			dialog.ShowError(errString("Please select a client"), u.win)
			return
		}
		// Resolve the selected project (empty when "(none)" or unset).
		var projectID string
		if projectSel.Selected != "" && projectSel.Selected != "(none)" {
			for _, p := range data.ProjectsForClient(cid) {
				if p.Name == projectSel.Selected {
					projectID = p.ID
				}
			}
		}
		date, err := time.Parse("2006-01-02", strings.TrimSpace(dateEntry.Text))
		if err != nil {
			dialog.ShowError(errString("Date must be YYYY-MM-DD"), u.win)
			return
		}
		mins, err := parseDuration(durEntry.Text)
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		rate, err := strconv.ParseFloat(strings.TrimSpace(rateEntry.Text), 64)
		if err != nil || rate < 0 {
			dialog.ShowError(errString("Rate must be a positive number"), u.win)
			return
		}
		e.ClientID = cid
		e.ProjectID = projectID
		e.Date = date
		e.Description = strings.TrimSpace(desc.Text)
		e.Minutes = mins
		e.Rate = rate
		e.Category = categorySel.Selected
		e.Status = statusSel.Selected
		e.Tags = model.ParseTags(tagsEntry.Text)
		e.Highlight = highlight.Checked
		e.Blocker = blocker.Checked
		e.Billed = billed.Checked
		if isEdit {
			err = u.store.UpdateEntry(e)
		} else {
			_, err = u.store.AddEntry(e)
		}
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		u.refreshAll()
	}, u.win)
	d.Resize(fyne.NewSize(460, 620))
	d.Show()
}

// today returns the current date truncated to midnight (local).
func today() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local)
}

// sameDay reports whether a and b fall on the same calendar day.
func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// parseDuration accepts "1h30m", "90m", "2h", or a bare decimal number of
// hours ("1.5"), returning whole minutes.
func parseDuration(s string) (int, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, errString("Duration is required")
	}
	// Bare decimal => hours.
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		if f <= 0 {
			return 0, errString("Duration must be greater than zero")
		}
		return int(f*60 + 0.5), nil
	}
	var mins int
	rest := s
	if i := strings.Index(rest, "h"); i >= 0 {
		h, err := strconv.Atoi(strings.TrimSpace(rest[:i]))
		if err != nil {
			return 0, errString("Invalid duration format")
		}
		mins += h * 60
		rest = strings.TrimSpace(rest[i+1:])
	}
	if i := strings.Index(rest, "m"); i >= 0 {
		m, err := strconv.Atoi(strings.TrimSpace(rest[:i]))
		if err != nil {
			return 0, errString("Invalid duration format")
		}
		mins += m
		rest = strings.TrimSpace(rest[i+1:])
	}
	if rest != "" {
		return 0, errString("Invalid duration format (use 1h30m, 90m, or 1.5)")
	}
	if mins <= 0 {
		return 0, errString("Duration must be greater than zero")
	}
	return mins, nil
}

// tint returns c rendered at the given alpha fraction over transparency.
func tint(c color.Color, alpha float64) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
		A: uint8(alpha * 255),
	}
}
