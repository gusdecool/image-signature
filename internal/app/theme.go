package app

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Mockup palette: light window, blue primary, compact headings.
var (
	colorWindowBG = color.NRGBA{R: 0xf5, G: 0xf6, B: 0xf8, A: 0xff}
	colorPanel    = color.NRGBA{R: 0xec, G: 0xec, B: 0xef, A: 0xff}
	colorBorder   = color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff}
	colorPrimary  = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	colorSelected = color.NRGBA{R: 0xea, G: 0xf2, B: 0xff, A: 0xff}
	colorWhite    = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	colorInputBg  = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	colorInputBd  = color.NRGBA{R: 0xbb, G: 0xbb, B: 0xbb, A: 0xff}
)

// appTheme is the app's custom light theme matching the approved mockup. It always
// resolves to light colors regardless of the operating system's dark mode, so the
// window never appears dimmed.
type appTheme struct {
	base fyne.Theme
}

// newAppTheme returns the app's light theme, reusing the default theme for fonts
// and icons and overriding only colors and heading sizes.
func newAppTheme() fyne.Theme {
	return &appTheme{base: theme.DefaultTheme()}
}

// Color returns the light palette for the requested theme color, ignoring the
// variant so the app stays light in dark mode.
func (t *appTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorWindowBG
	case theme.ColorNameHeaderBackground:
		return colorPanel
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return colorPrimary
	case theme.ColorNameForeground:
		return colorForeground
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return colorWhite
	case theme.ColorNameSelection:
		return colorSelected
	case theme.ColorNameSeparator:
		return colorBorder
	case theme.ColorNameInputBackground, theme.ColorNameButton, theme.ColorNameMenuBackground:
		return colorInputBg
	case theme.ColorNameInputBorder:
		return colorInputBd
	case theme.ColorNameHover:
		return colorSelected
	case theme.ColorNameError:
		return colorError
	case theme.ColorNameSuccess:
		return colorSigned
	case theme.ColorNameWarning:
		return colorWarning
	default:
		return t.base.Color(name, theme.VariantLight)
	}
}

// Font delegates to the default theme's fonts.
func (t *appTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

// Icon delegates to the default theme's icons.
func (t *appTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

// Size shrinks the heading sizes so section titles stay small, keeping the rest
// of the default spacing.
func (t *appTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameSubHeadingText:
		return 15
	default:
		return t.base.Size(name)
	}
}
