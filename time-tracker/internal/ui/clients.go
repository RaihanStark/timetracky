package ui

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"timetracker/internal/model"
)

// buildClientsTab renders a simple scrollable list of client cards, each with
// inline edit and delete actions.
func (u *UI) buildClientsTab() fyne.CanvasObject {
	rows := container.NewVBox()

	refresh := func() {
		clients := u.store.Snapshot().Clients
		rows.Objects = nil
		if len(clients) == 0 {
			empty := widget.NewLabel("No clients yet. Click “Add Client” to add your first one.")
			empty.Alignment = fyne.TextAlignCenter
			rows.Add(container.NewPadded(empty))
			rows.Refresh()
			return
		}
		for _, c := range clients {
			c := c
			name := widget.NewLabel(c.Name)
			name.TextStyle = fyne.TextStyle{Bold: true}

			emailText := c.Email
			if emailText == "" {
				emailText = "No email on file"
			}
			details := container.NewVBox(name, muted(emailText))
			left := container.NewHBox(avatar(initials(c.Name)), details)

			ratePill := pill(model.FormatMoney(c.HourlyRate, c.Currency)+" / hr",
				theme.Color(theme.ColorNamePrimary))

			editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
				u.clientForm(c, true)
			})
			editBtn.Importance = widget.LowImportance
			delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				dialog.ShowConfirm("Delete client",
					"Delete \""+c.Name+"\" and all its time entries?",
					func(ok bool) {
						if !ok {
							return
						}
						if err := u.store.DeleteClient(c.ID); err != nil {
							dialog.ShowError(err, u.win)
							return
						}
						u.refreshAll()
					}, u.win)
			})
			delBtn.Importance = widget.LowImportance
			right := container.NewHBox(ratePill, editBtn, delBtn)

			rows.Add(surface(container.NewBorder(nil, nil, left, right)))
		}
		rows.Refresh()
	}
	u.register(refresh)

	addBtn := widget.NewButtonWithIcon("Add Client", theme.ContentAddIcon(), func() {
		u.clientForm(model.Client{Currency: "USD"}, false)
	})
	addBtn.Importance = widget.HighImportance

	return container.NewBorder(
		pageHeader("Clients", "People and companies you bill by the hour", addBtn),
		nil, nil, nil,
		container.NewVScroll(container.NewPadded(rows)),
	)
}

// clientForm shows the add/edit dialog for a client.
func (u *UI) clientForm(c model.Client, isEdit bool) {
	name := widget.NewEntry()
	name.SetText(c.Name)
	name.SetPlaceHolder("Client or company name")
	email := widget.NewEntry()
	email.SetText(c.Email)
	email.SetPlaceHolder("optional")
	rate := widget.NewEntry()
	if isEdit || c.HourlyRate != 0 {
		rate.SetText(strconv.FormatFloat(c.HourlyRate, 'f', 2, 64))
	}
	rate.SetPlaceHolder("e.g. 75.00")
	currency := widget.NewEntry()
	if c.Currency == "" {
		c.Currency = "USD"
	}
	currency.SetText(c.Currency)

	items := []*widget.FormItem{
		widget.NewFormItem("Name", name),
		widget.NewFormItem("Email", email),
		widget.NewFormItem("Rate / hour", rate),
		widget.NewFormItem("Currency", currency),
	}

	title := "Add Client"
	if isEdit {
		title = "Edit Client"
	}
	d := dialog.NewForm(title, "Save", "Cancel", items, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowError(errString("Name is required"), u.win)
			return
		}
		r, err := strconv.ParseFloat(rate.Text, 64)
		if err != nil || r < 0 {
			dialog.ShowError(errString("Hourly rate must be a positive number"), u.win)
			return
		}
		c.Name = name.Text
		c.Email = email.Text
		c.HourlyRate = r
		c.Currency = currency.Text
		if isEdit {
			err = u.store.UpdateClient(c)
		} else {
			_, err = u.store.AddClient(c)
		}
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		u.refreshAll()
	}, u.win)
	d.Resize(fyne.NewSize(400, 300))
	d.Show()
}
