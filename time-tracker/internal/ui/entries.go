package ui

import (
	"fmt"
	"image/color"
	"sort"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"timetracker/internal/model"
)

// buildEntriesTab renders a monthly calendar. Each day shows the time logged
// on it; clicking a day opens that day's entries for add/edit/delete.
func (u *UI) buildEntriesTab() fyne.CanvasObject {
	var data model.Data
	filterClientID := "" // "" means all clients

	now := today()
	cur := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

	monthLabel := widget.NewLabel("")
	monthLabel.TextStyle = fyne.TextStyle{Bold: true}
	monthLabel.Alignment = fyne.TextAlignCenter

	clientFilter := widget.NewSelect(nil, nil)
	totalsLabel := widget.NewLabel("")

	grid := container.NewGridWithColumns(7)

	// weekday header (Monday-first)
	weekdays := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	header := container.NewGridWithColumns(7)
	for _, d := range weekdays {
		l := widget.NewLabel(d)
		l.Alignment = fyne.TextAlignCenter
		l.TextStyle = fyne.TextStyle{Bold: true}
		header.Add(l)
	}

	rebuild := func() {
		monthLabel.SetText(cur.Format("January 2006"))

		// Aggregate minutes/amount per day for the active client filter.
		type agg struct {
			minutes int
			amount  float64
		}
		perDay := map[string]*agg{}
		var monthMin int
		var monthAmt float64
		for _, e := range data.Entries {
			if filterClientID != "" && e.ClientID != filterClientID {
				continue
			}
			key := e.Date.Format("2006-01-02")
			a := perDay[key]
			if a == nil {
				a = &agg{}
				perDay[key] = a
			}
			a.minutes += e.Minutes
			a.amount += e.Amount()
			if e.Date.Year() == cur.Year() && e.Date.Month() == cur.Month() {
				monthMin += e.Minutes
				monthAmt += e.Amount()
			}
		}

		// First Monday-aligned cell of the displayed grid.
		offset := (int(cur.Weekday()) + 6) % 7
		start := cur.AddDate(0, 0, -offset)
		daysIn := time.Date(cur.Year(), cur.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
		weeks := (offset + daysIn + 6) / 7

		grid.Objects = nil
		for i := 0; i < weeks*7; i++ {
			d := start.AddDate(0, 0, i)
			inMonth := d.Month() == cur.Month()
			cell := newDayCell()
			cell.setDay(d.Day(), inMonth, sameDay(d, now))
			if a := perDay[d.Format("2006-01-02")]; a != nil && a.minutes > 0 {
				cell.setSummary(model.FormatDuration(a.minutes))
			}
			day := d
			cell.onTapped = func() { u.openDay(day, filterClientID) }
			grid.Add(cell)
		}
		grid.Refresh()

		if filterClientID != "" {
			var curCode string
			if c := data.ClientByID(filterClientID); c != nil {
				curCode = c.Currency
			}
			totalsLabel.SetText(fmt.Sprintf("  This month:  %s   •   %s",
				model.FormatDuration(monthMin), model.FormatMoney(monthAmt, curCode)))
		} else {
			totalsLabel.SetText(fmt.Sprintf("  This month:  %s logged", model.FormatDuration(monthMin)))
		}
	}

	refresh := func() {
		data = u.store.Snapshot()
		opts := []string{"All clients"}
		for _, c := range data.Clients {
			opts = append(opts, c.Name)
		}
		sel := clientFilter.Selected
		clientFilter.Options = opts
		if sel == "" {
			clientFilter.SetSelected("All clients")
		}
		clientFilter.Refresh()
		rebuild()
	}
	u.register(refresh)

	clientFilter.OnChanged = func(s string) {
		filterClientID = ""
		for _, c := range data.Clients {
			if c.Name == s {
				filterClientID = c.ID
			}
		}
		rebuild()
	}

	prevBtn := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		cur = cur.AddDate(0, -1, 0)
		rebuild()
	})
	nextBtn := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
		cur = cur.AddDate(0, 1, 0)
		rebuild()
	})
	todayBtn := widget.NewButton("Today", func() {
		n := today()
		cur = time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.Local)
		rebuild()
	})

	nav := container.NewBorder(nil, nil,
		container.NewHBox(prevBtn, todayBtn),
		nextBtn,
		monthLabel,
	)

	topBar := container.NewBorder(nil, nil, label("Calendar"), clientFilter)
	top := container.NewVBox(topBar, nav, header, widget.NewSeparator())
	bottom := container.NewVBox(widget.NewSeparator(), totalsLabel)

	return container.NewBorder(top, bottom, nil, nil, container.NewVScroll(grid))
}

// openDay shows all time entries for a single day with add/edit/delete.
func (u *UI) openDay(date time.Time, filterClientID string) {
	data := u.store.Snapshot()

	var entries []model.TimeEntry
	for _, e := range data.Entries {
		if !sameDay(e.Date, date) {
			continue
		}
		if filterClientID != "" && e.ClientID != filterClientID {
			continue
		}
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Date.Before(entries[j].Date) })

	clientName := func(id string) string {
		if c := data.ClientByID(id); c != nil {
			return c.Name
		}
		return "(deleted)"
	}

	var dlg dialog.Dialog
	reopen := func() {
		if dlg != nil {
			dlg.Hide()
		}
		u.openDay(date, filterClientID)
	}

	rows := container.NewVBox()
	var totalMin int
	for _, e := range entries {
		e := e
		totalMin += e.Minutes
		title := widget.NewLabel(fmt.Sprintf("%s — %s", clientName(e.ClientID), model.FormatDuration(e.Minutes)))
		title.TextStyle = fyne.TextStyle{Bold: true}
		desc := e.Description
		if desc == "" {
			desc = "(no description)"
		}
		sub := widget.NewLabel(fmt.Sprintf("%s   •   %s", desc,
			strconv.FormatFloat(e.Amount(), 'f', 2, 64)))
		sub.Wrapping = fyne.TextWrapWord

		editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
			dlg.Hide()
			u.entryForm(e, true, reopen)
		})
		delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
			dialog.ShowConfirm("Delete entry", "Delete this time entry?", func(ok bool) {
				if !ok {
					return
				}
				if err := u.store.DeleteEntry(e.ID); err != nil {
					dialog.ShowError(err, u.win)
					return
				}
				u.refreshAll()
				reopen()
			}, u.win)
		})
		btns := container.NewHBox(editBtn, delBtn)
		rows.Add(container.NewBorder(nil, nil, nil, btns,
			container.NewVBox(title, sub)))
		rows.Add(widget.NewSeparator())
	}

	if len(entries) == 0 {
		empty := widget.NewLabel("No time logged on this day yet.")
		empty.Alignment = fyne.TextAlignCenter
		rows.Add(empty)
	}

	addBtn := widget.NewButtonWithIcon("Add entry", theme.ContentAddIcon(), func() {
		if len(data.Clients) == 0 {
			dialog.ShowInformation("No clients",
				"Add a client first (Clients tab) before logging time.", u.win)
			return
		}
		dlg.Hide()
		u.entryForm(model.TimeEntry{Date: date}, false, reopen)
	})

	footer := widget.NewLabel(fmt.Sprintf("Total: %s", model.FormatDuration(totalMin)))
	footer.TextStyle = fyne.TextStyle{Bold: true}

	scroll := container.NewVScroll(rows)
	scroll.SetMinSize(fyne.NewSize(420, 260))
	content := container.NewBorder(
		container.NewVBox(addBtn, widget.NewSeparator()),
		footer, nil, nil, scroll)

	dlg = dialog.NewCustom(date.Format("Monday, 2 January 2006"), "Close", content, u.win)
	dlg.Resize(fyne.NewSize(480, 420))
	dlg.Show()
}

// entryForm shows the add/edit dialog for a time entry. onDone, if non-nil, is
// called when the form closes (so a parent day view can refresh/reopen).
func (u *UI) entryForm(e model.TimeEntry, isEdit bool, onDone func()) {
	data := u.store.Snapshot()

	names := make([]string, len(data.Clients))
	for i, c := range data.Clients {
		names[i] = c.Name
	}

	clientSel := widget.NewSelect(names, nil)
	dateEntry := widget.NewEntry()
	dateEntry.SetPlaceHolder("YYYY-MM-DD")
	desc := widget.NewMultiLineEntry()
	desc.SetMinRowsVisible(3)
	durEntry := widget.NewEntry()
	durEntry.SetPlaceHolder("e.g. 1h30m, 90m, or 1.5")
	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("hourly rate")
	billed := widget.NewCheck("Already billed", nil)

	// Pre-fill rate from the selected client unless editing.
	clientSel.OnChanged = func(name string) {
		if isEdit {
			return
		}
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
		dateEntry.SetText(e.Date.Format("2006-01-02"))
		desc.SetText(e.Description)
		durEntry.SetText(model.FormatDuration(e.Minutes))
		rateEntry.SetText(strconv.FormatFloat(e.Rate, 'f', 2, 64))
		billed.SetChecked(e.Billed)
	} else {
		dateEntry.SetText(e.Date.Format("2006-01-02"))
		if len(names) > 0 {
			clientSel.SetSelected(names[0])
		}
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Client", clientSel),
		widget.NewFormItem("Date", dateEntry),
		widget.NewFormItem("Description", desc),
		widget.NewFormItem("Duration", durEntry),
		widget.NewFormItem("Rate", rateEntry),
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
		var clientID string
		for _, c := range data.Clients {
			if c.Name == clientSel.Selected {
				clientID = c.ID
			}
		}
		if clientID == "" {
			dialog.ShowError(errString("Please select a client"), u.win)
			return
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
		e.ClientID = clientID
		e.Date = date
		e.Description = strings.TrimSpace(desc.Text)
		e.Minutes = mins
		e.Rate = rate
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
	d.Resize(fyne.NewSize(440, 420))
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

// --- dayCell: a tappable calendar day ---

type dayCell struct {
	widget.BaseWidget
	onTapped func()
	bg       *canvas.Rectangle
	dayText  *canvas.Text
	sumText  *canvas.Text
}

func newDayCell() *dayCell {
	c := &dayCell{
		bg:      canvas.NewRectangle(color.Transparent),
		dayText: canvas.NewText("", theme.Color(theme.ColorNameForeground)),
		sumText: canvas.NewText("", theme.Color(theme.ColorNamePrimary)),
	}
	c.bg.StrokeColor = theme.Color(theme.ColorNameSeparator)
	c.bg.StrokeWidth = 1
	c.dayText.TextSize = 14
	c.sumText.TextSize = 11
	c.ExtendBaseWidget(c)
	return c
}

func (c *dayCell) setDay(day int, inMonth, isToday bool) {
	c.dayText.Text = strconv.Itoa(day)
	if inMonth {
		c.dayText.Color = theme.Color(theme.ColorNameForeground)
	} else {
		c.dayText.Color = theme.Color(theme.ColorNameDisabled)
	}
	if isToday {
		c.bg.FillColor = tint(theme.Color(theme.ColorNamePrimary), 0.18)
		c.dayText.TextStyle = fyne.TextStyle{Bold: true}
	} else {
		c.bg.FillColor = color.Transparent
		c.dayText.TextStyle = fyne.TextStyle{}
	}
}

func (c *dayCell) setSummary(s string) { c.sumText.Text = s }

func (c *dayCell) Tapped(*fyne.PointEvent) {
	if c.onTapped != nil {
		c.onTapped()
	}
}

func (c *dayCell) CreateRenderer() fyne.WidgetRenderer {
	return &dayCellRenderer{cell: c,
		objects: []fyne.CanvasObject{c.bg, c.dayText, c.sumText}}
}

type dayCellRenderer struct {
	cell    *dayCell
	objects []fyne.CanvasObject
}

func (r *dayCellRenderer) Layout(size fyne.Size) {
	r.cell.bg.Resize(size)
	r.cell.bg.Move(fyne.NewPos(0, 0))
	r.cell.dayText.Move(fyne.NewPos(5, 3))
	sh := r.cell.sumText.MinSize().Height
	r.cell.sumText.Move(fyne.NewPos(5, size.Height-sh-3))
}

func (r *dayCellRenderer) MinSize() fyne.Size      { return fyne.NewSize(70, 58) }
func (r *dayCellRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *dayCellRenderer) Destroy()                {}
func (r *dayCellRenderer) Refresh() {
	canvas.Refresh(r.cell.bg)
	r.cell.dayText.Refresh()
	r.cell.sumText.Refresh()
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
