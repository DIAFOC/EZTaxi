package gui

import (
	"image"
	"image/color"
	"image/draw"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Accent identifica la identidad visual elegida.
type Accent string

const (
	AccentCDMX Accent = "cdmx" // blanco con rosa mexicano
	AccentNY   Accent = "ny"   // amarillo taxi con patrón dominó
)

var (
	cdmxPink = color.NRGBA{R: 0xe6, G: 0x00, B: 0x7e, A: 0xff}
	nyYellow = color.NRGBA{R: 0xf5, G: 0xb3, B: 0x01, A: 0xff}
)

// taxiTheme conserva la tipografía/iconos de Fyne y sustituye la paleta.
type taxiTheme struct {
	base   fyne.Theme
	dark   bool
	accent Accent
}

// NewTaxiTheme crea un tema claro u oscuro con acento CDMX o Nueva York.
func NewTaxiTheme(dark bool, accent Accent) fyne.Theme {
	base := theme.LightTheme()
	if dark {
		base = theme.DarkTheme()
	}
	if accent != AccentNY {
		accent = AccentCDMX
	}
	return &taxiTheme{base: base, dark: dark, accent: accent}
}

func accentColor(a Accent) color.NRGBA {
	if a == AccentNY {
		return nyYellow
	}
	return cdmxPink
}

func onAccentColor(a Accent) color.NRGBA {
	if a == AccentNY {
		return color.NRGBA{R: 0x18, G: 0x13, B: 0x05, A: 0xff}
	}
	return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
}

func (t *taxiTheme) palette() (bg, card, input, foreground, muted, border color.Color) {
	accent := accentColor(t.accent)
	_ = accent
	if t.dark {
		return color.NRGBA{R: 0x0b, G: 0x12, B: 0x20, A: 0xff},
			color.NRGBA{R: 0x16, G: 0x23, B: 0x34, A: 0xff},
			color.NRGBA{R: 0x1d, G: 0x2a, B: 0x3d, A: 0xff},
			color.NRGBA{R: 0xf1, G: 0xf5, B: 0xf9, A: 0xff},
			color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff},
			color.NRGBA{R: 0x33, G: 0x41, B: 0x55, A: 0xff}
	}
	return color.NRGBA{R: 0xf6, G: 0xf7, B: 0xfb, A: 0xff},
		color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		color.NRGBA{R: 0xf1, G: 0xf3, B: 0xf6, A: 0xff},
		color.NRGBA{R: 0x16, G: 0x23, B: 0x34, A: 0xff},
		color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff},
		color.NRGBA{R: 0xdf, G: 0xe3, B: 0xea, A: 0xff}
}

func (t *taxiTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	bg, card, input, foreground, muted, border := t.palette()
	accent := accentColor(t.accent)
	switch n {
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus, theme.ColorNameSelection:
		return accent
	case theme.ColorNameForegroundOnPrimary:
		return onAccentColor(t.accent)
	case theme.ColorNameBackground, theme.ColorNameScrollBarBackground:
		return bg
	case theme.ColorNameHeaderBackground, theme.ColorNameOverlayBackground,
		theme.ColorNameMenuBackground, theme.ColorNameInnerWindowBorder,
		theme.ColorNameInnerWindowBorderInactive:
		return card
	case theme.ColorNameInputBackground:
		return input
	case theme.ColorNameForeground:
		return foreground
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return muted
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameDisabledButton:
		return border
	case theme.ColorNameButton:
		if t.dark {
			return color.NRGBA{R: 0x24, G: 0x32, B: 0x45, A: 0xff}
		}
		return color.NRGBA{R: 0xf0, G: 0xf2, B: 0xf5, A: 0xff}
	case theme.ColorNameScrollBar:
		return accent
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 0x10, G: 0xb9, B: 0x81, A: 0xff}
	case theme.ColorNameWarning:
		return color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff}
	case theme.ColorNameError:
		return color.NRGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff}
	default:
		return t.base.Color(n, v)
	}
}

func (t *taxiTheme) Font(s fyne.TextStyle) fyne.Resource     { return t.base.Font(s) }
func (t *taxiTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.base.Icon(n) }
func (t *taxiTheme) Size(n fyne.ThemeSizeName) float32       { return t.base.Size(n) }

// EstadoColor devuelve el color semántico de un estado de viaje.
func EstadoColor(estado string) color.NRGBA {
	switch estado {
	case "SOLICITADO":
		return color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}
	case "ASIGNADO":
		return color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	case "EN_CURSO":
		return color.NRGBA{R: 0x10, G: 0xb9, B: 0x81, A: 0xff}
	case "COMPLETADO":
		return color.NRGBA{R: 0x0e, G: 0xa5, B: 0xe9, A: 0xff}
	case "CANCELADO":
		return color.NRGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff}
	default:
		return color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}
	}
}

// CobroColor devuelve el color semántico del estado de cobro.
func CobroColor(estadoCobro string) color.NRGBA {
	switch estadoCobro {
	case "PAGADO":
		return color.NRGBA{R: 0x10, G: 0xb9, B: 0x81, A: 0xff}
	case "PENDIENTE DE COBRO":
		return color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	default:
		return color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}
	}
}

// dominoRaster dibuja un patrón dominó sutil para la cabecera NY.
func dominoRaster(accent Accent, dark bool) *canvas.Raster {
	accentCol := accentColor(accent)
	var other color.NRGBA
	if dark {
		other = color.NRGBA{R: 0x16, G: 0x23, B: 0x34, A: 0xff}
	} else {
		other = color.NRGBA{R: 0xf6, G: 0xf7, B: 0xfb, A: 0xff}
	}
	r := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		cell := 8
		for y := 0; y < h; y += cell {
			for x := 0; x < w; x += cell {
				c := other
				if (x/cell+y/cell)%2 == 0 {
					c = accentCol
				}
				rect := image.Rect(x, y, min(x+cell, w), min(y+cell, h))
				draw.Draw(img, rect, &image.Uniform{C: c}, image.Point{}, draw.Src)
			}
		}
		return img
	})
	r.Translucency = 0.15
	return r
}
