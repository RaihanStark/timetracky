package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// initials returns an uppercase single-letter monogram for a name.
func initials(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "?"
	}
	return strings.ToUpper(string([]rune(name)[0]))
}

// heading returns a large bold section title.
func heading(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.TextStyle = fyne.TextStyle{Bold: true}
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

// muted returns a low-emphasis caption-sized label.
func muted(text string) *canvas.Text {
	t := canvas.NewText(text, theme.Color(theme.ColorNamePlaceHolder))
	t.TextSize = theme.Size(theme.SizeNameCaptionText)
	return t
}

// pageHeader builds a titled page header with an optional subtitle on the left
// and an optional action widget (e.g. a button) pinned to the right.
func pageHeader(title, subtitle string, action fyne.CanvasObject) fyne.CanvasObject {
	left := container.NewVBox(heading(title))
	if subtitle != "" {
		left = container.NewVBox(heading(title), muted(subtitle))
	}
	row := container.NewBorder(nil, nil, left, action)
	return container.NewVBox(
		container.NewPadded(row),
		widget.NewSeparator(),
	)
}

// surface wraps content on a card-like background panel with padding, giving
// tabs a layered, modern feel.
func surface(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	bg.StrokeColor = theme.Color(theme.ColorNameSeparator)
	bg.StrokeWidth = 1
	bg.CornerRadius = 8
	return container.NewStack(bg, container.NewPadded(content))
}

// statInline renders a metric as a single slim "label: value" row, for compact
// footer strips where a full card would be too tall.
func statInline(label, value string, valueColor color.Color) fyne.CanvasObject {
	cap := muted(label + "  ")
	val := canvas.NewText(value, valueColor)
	val.TextSize = 13
	val.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewHBox(cap, val)
}

// pill renders a small rounded badge with colored text on a tinted background.
func pill(text string, fg color.Color) fyne.CanvasObject {
	bg := canvas.NewRectangle(tint(fg, 0.16))
	bg.CornerRadius = 6
	t := canvas.NewText(text, fg)
	t.TextSize = 10
	t.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewStack(bg, container.NewPadded(t))
}

// statusColor maps a project/entry status to a theme color for pills.
func statusColor(status string) color.Color {
	switch status {
	case "Blocked", "On hold":
		return theme.Color(theme.ColorNameWarning)
	case "Done":
		return theme.Color(theme.ColorNameSuccess)
	default: // Active, In progress, ""
		return theme.Color(theme.ColorNamePrimary)
	}
}

// avatar renders a small rounded square containing the given initial, used as a
// lightweight client avatar.
func avatar(initial string) fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	bg.CornerRadius = 8
	bg.SetMinSize(fyne.NewSize(40, 40))
	t := canvas.NewText(initial, theme.Color(theme.ColorNameForegroundOnPrimary))
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.TextSize = 18
	t.Alignment = fyne.TextAlignCenter
	return container.NewStack(bg, container.NewCenter(t))
}
