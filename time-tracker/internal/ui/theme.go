package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// appTheme is Timetracky's custom Fyne theme: a calm, modern indigo palette
// with refined spacing and rounded inputs for both light and dark modes. It
// delegates fonts and icons to the bundled default theme.
type appTheme struct{}

var _ fyne.Theme = appTheme{}

// nrgba is a small helper for declaring colors compactly.
func nrgba(r, g, b, a uint8) color.Color { return color.NRGBA{R: r, G: g, B: b, A: a} }

func (appTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	dark := variant == theme.VariantDark
	switch name {
	case theme.ColorNameBackground:
		if dark {
			return nrgba(0x0E, 0x0F, 0x14, 0xFF)
		}
		return nrgba(0xF6, 0xF7, 0xF9, 0xFF)
	case theme.ColorNameForeground:
		if dark {
			return nrgba(0xE6, 0xE8, 0xEC, 0xFF)
		}
		return nrgba(0x1F, 0x24, 0x30, 0xFF)
	case theme.ColorNameForegroundOnPrimary:
		return nrgba(0xFF, 0xFF, 0xFF, 0xFF)
	case theme.ColorNamePrimary:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0xFF) // indigo-400
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0xFF) // indigo-600
	case theme.ColorNameHyperlink:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0xFF)
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0xFF)
	case theme.ColorNameHover:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0x1F)
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0x14)
	case theme.ColorNamePressed:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0x33)
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0x24)
	case theme.ColorNameFocus:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0x80)
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0x73)
	case theme.ColorNameSelection:
		if dark {
			return nrgba(0x81, 0x8C, 0xF8, 0x40)
		}
		return nrgba(0x5B, 0x5B, 0xD6, 0x29)
	case theme.ColorNameInputBackground:
		if dark {
			return nrgba(0x1B, 0x1E, 0x27, 0xFF)
		}
		return nrgba(0xFF, 0xFF, 0xFF, 0xFF)
	case theme.ColorNameInputBorder:
		if dark {
			return nrgba(0x2A, 0x2F, 0x3C, 0xFF)
		}
		return nrgba(0xD8, 0xDB, 0xE0, 0xFF)
	case theme.ColorNameButton:
		if dark {
			return nrgba(0x1B, 0x1E, 0x27, 0xFF)
		}
		return nrgba(0xFF, 0xFF, 0xFF, 0xFF)
	case theme.ColorNameDisabledButton:
		if dark {
			return nrgba(0x1A, 0x1C, 0x22, 0xFF)
		}
		return nrgba(0xEE, 0xF0, 0xF3, 0xFF)
	case theme.ColorNameDisabled:
		if dark {
			return nrgba(0x5A, 0x61, 0x70, 0xFF)
		}
		return nrgba(0xB0, 0xB6, 0xBF, 0xFF)
	case theme.ColorNamePlaceHolder:
		if dark {
			return nrgba(0x6B, 0x72, 0x80, 0xFF)
		}
		return nrgba(0x9A, 0xA1, 0xAC, 0xFF)
	case theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		if dark {
			return nrgba(0x15, 0x17, 0x1E, 0xFF)
		}
		return nrgba(0xFF, 0xFF, 0xFF, 0xFF)
	case theme.ColorNameSeparator:
		if dark {
			return nrgba(0x23, 0x27, 0x33, 0xFF)
		}
		return nrgba(0xE6, 0xE8, 0xEC, 0xFF)
	case theme.ColorNameScrollBar:
		if dark {
			return nrgba(0xFF, 0xFF, 0xFF, 0x2E)
		}
		return nrgba(0x1F, 0x24, 0x30, 0x2E)
	case theme.ColorNameShadow:
		if dark {
			return nrgba(0x00, 0x00, 0x00, 0x8C)
		}
		return nrgba(0x1F, 0x24, 0x30, 0x1F)
	case theme.ColorNameError:
		if dark {
			return nrgba(0xF8, 0x71, 0x71, 0xFF)
		}
		return nrgba(0xDC, 0x26, 0x26, 0xFF)
	case theme.ColorNameSuccess:
		if dark {
			return nrgba(0x34, 0xD3, 0x99, 0xFF)
		}
		return nrgba(0x05, 0x96, 0x69, 0xFF)
	case theme.ColorNameWarning:
		if dark {
			return nrgba(0xFB, 0xBF, 0x24, 0xFF)
		}
		return nrgba(0xD9, 0x77, 0x06, 0xFF)
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (appTheme) Font(style fyne.TextStyle) fyne.Resource { return theme.DefaultTheme().Font(style) }

func (appTheme) Icon(name fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(name) }

func (appTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 5
	case theme.SizeNameInnerPadding:
		return 9
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 17
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameScrollBarSmall:
		return 4
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInlineIcon:
		return 20
	}
	return theme.DefaultTheme().Size(name)
}

// logoSVG is the application mark, recolored to match the indigo theme. It is
// embedded so the binary is self-contained (no external asset lookups).
const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#818cf8"/>
      <stop offset="1" stop-color="#5b5bd6"/>
    </linearGradient>
  </defs>
  <rect x="16" y="16" width="224" height="224" rx="56" fill="url(#bg)"/>
  <rect x="56" y="64" width="144" height="128" rx="18" fill="#ffffff"/>
  <rect x="56" y="64" width="144" height="34" rx="18" fill="#e0e3ff"/>
  <rect x="84" y="50" width="14" height="28" rx="7" fill="#3730a3"/>
  <rect x="158" y="50" width="14" height="28" rx="7" fill="#3730a3"/>
  <circle cx="128" cy="146" r="40" fill="#5b5bd6"/>
  <circle cx="128" cy="146" r="40" fill="none" stroke="#ffffff" stroke-width="6"/>
  <line x1="128" y1="146" x2="128" y2="122" stroke="#ffffff" stroke-width="7" stroke-linecap="round"/>
  <line x1="128" y1="146" x2="150" y2="156" stroke="#ffffff" stroke-width="7" stroke-linecap="round"/>
</svg>`

// logoResource is the embedded logo as a Fyne resource.
var logoResource = fyne.NewStaticResource("timetracky.svg", []byte(logoSVG))

// Theme returns the application's custom Fyne theme.
func Theme() fyne.Theme { return appTheme{} }

// Logo returns the embedded application logo resource.
func Logo() fyne.Resource { return logoResource }
