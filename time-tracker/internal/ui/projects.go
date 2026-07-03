package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"timetracker/internal/model"
)

// buildProjectsTab renders projects grouped under their client, each with inline
// edit and delete actions.
func (u *UI) buildProjectsTab() fyne.CanvasObject {
	rows := container.NewVBox()

	refresh := func() {
		data := u.store.Snapshot()
		rows.Objects = nil
		if len(data.Clients) == 0 {
			empty := widget.NewLabel("Add a client first (Clients tab), then create projects for them here.")
			empty.Alignment = fyne.TextAlignCenter
			rows.Add(container.NewPadded(empty))
			rows.Refresh()
			return
		}
		if len(data.Projects) == 0 {
			empty := widget.NewLabel("No projects yet. Click “Add Project” to create your first one.")
			empty.Alignment = fyne.TextAlignCenter
			rows.Add(container.NewPadded(empty))
			rows.Refresh()
			return
		}
		for _, c := range data.Clients {
			projects := data.ProjectsForClient(c.ID)
			if len(projects) == 0 {
				continue
			}
			rows.Add(container.NewPadded(heading(c.Name)))
			for _, p := range projects {
				p := p
				name := widget.NewLabel(p.Name)
				name.TextStyle = fyne.TextStyle{Bold: true}
				desc := p.Description
				if desc == "" {
					desc = "No description"
				}
				left := container.NewVBox(name, muted(desc))

				statusPill := pill(projectStatusText(p.Status), statusColor(p.Status))

				editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
					u.projectForm(p, true)
				})
				editBtn.Importance = widget.LowImportance
				delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
					dialog.ShowConfirm("Delete project",
						"Delete \""+p.Name+"\"? Its journal entries are kept but detached from the project.",
						func(ok bool) {
							if !ok {
								return
							}
							if err := u.store.DeleteProject(p.ID); err != nil {
								dialog.ShowError(err, u.win)
								return
							}
							u.refreshAll()
						}, u.win)
				})
				delBtn.Importance = widget.LowImportance
				right := container.NewHBox(statusPill, editBtn, delBtn)

				rows.Add(surface(container.NewBorder(nil, nil, left, right)))
			}
		}
		rows.Refresh()
	}
	u.register(refresh)

	addBtn := widget.NewButtonWithIcon("Add Project", theme.ContentAddIcon(), func() {
		if len(u.store.Snapshot().Clients) == 0 {
			dialog.ShowInformation("No clients",
				"Add a client first (Clients tab) before creating a project.", u.win)
			return
		}
		u.projectForm(model.Project{Status: "Active"}, false)
	})
	addBtn.Importance = widget.HighImportance

	return container.NewBorder(
		pageHeader("Projects", "Distinct bodies of work you track and report on per client", addBtn),
		nil, nil, nil,
		container.NewVScroll(container.NewPadded(rows)),
	)
}

// projectForm shows the add/edit dialog for a project.
func (u *UI) projectForm(p model.Project, isEdit bool) {
	data := u.store.Snapshot()

	names := make([]string, len(data.Clients))
	for i, c := range data.Clients {
		names[i] = c.Name
	}

	clientSel := widget.NewSelect(names, nil)
	name := widget.NewEntry()
	name.SetPlaceHolder("Project name")
	desc := widget.NewMultiLineEntry()
	desc.SetMinRowsVisible(2)
	statusSel := widget.NewSelect(model.ProjectStatuses, nil)

	if isEdit {
		if c := data.ClientByID(p.ClientID); c != nil {
			clientSel.SetSelected(c.Name)
		}
		name.SetText(p.Name)
		desc.SetText(p.Description)
		statusSel.SetSelected(projectStatusText(p.Status))
	} else {
		if len(names) > 0 {
			clientSel.SetSelected(names[0])
		}
		statusSel.SetSelected("Active")
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Client", clientSel),
		widget.NewFormItem("Name", name),
		widget.NewFormItem("Description", desc),
		widget.NewFormItem("Status", statusSel),
	}

	title := "Add Project"
	if isEdit {
		title = "Edit Project"
	}
	d := dialog.NewForm(title, "Save", "Cancel", items, func(ok bool) {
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
		if name.Text == "" {
			dialog.ShowError(errString("Name is required"), u.win)
			return
		}
		p.ClientID = clientID
		p.Name = name.Text
		p.Description = desc.Text
		p.Status = statusSel.Selected
		var err error
		if isEdit {
			err = u.store.UpdateProject(p)
		} else {
			_, err = u.store.AddProject(p)
		}
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		u.refreshAll()
	}, u.win)
	d.Resize(fyne.NewSize(420, 340))
	d.Show()
}

// projectStatusText normalizes an empty status to "Active".
func projectStatusText(s string) string {
	if s == "" {
		return "Active"
	}
	return s
}
