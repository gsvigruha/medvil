package gui

import (
	"github.com/tfriedel6/canvas"
	"image/color"
	"path/filepath"
)

var MenuFont = filepath.FromSlash("texture/font/Go-Smallcaps.ttf")

const menuTextColor = "#FED"
const menuTextColorHighlight = "#FD6"
const menuTextColorDisabled = "#987"

// DrawMenuText draws a text with a shadow, so it is readable on any background.
// The text is vertically centered around y.
func DrawMenuText(cv *canvas.Canvas, text string, x, y, fontSize float64, centered bool, style string) {
	cv.SetFont(MenuFont, fontSize)
	if centered {
		x -= cv.MeasureText(text).Width / 2
	}
	y += fontSize * 0.33
	d := fontSize/16 + 0.5
	cv.SetFillStyle(color.RGBA{R: 0, G: 0, B: 0, A: 224})
	cv.FillText(text, x+d, y+d)
	cv.SetFillStyle(style)
	cv.FillText(text, x, y)
}

// MenuButton is a wide wooden button with a text.
type MenuButton struct {
	ButtonGUI
	Text      func() string
	RightText string
	FontSize  float64
	Highlight func() bool
	ClickImpl func()
}

func (b *MenuButton) Render(cv *canvas.Canvas) {
	active := b.Enabled() && (b.Hoover || (b.Highlight != nil && b.Highlight()))
	cv.SetFillStyle(filepath.FromSlash("texture/wood.png"))
	cv.FillRect(b.X, b.Y, b.SX, b.SY)
	text, border := menuTextColor, "#A85"
	if !b.Enabled() {
		text, border = menuTextColorDisabled, "#543"
	} else if active {
		text, border = menuTextColorHighlight, "#FD6"
		cv.SetFillStyle(color.RGBA{R: 255, G: 176, B: 64, A: 40})
		cv.FillRect(b.X, b.Y, b.SX, b.SY)
	}
	cv.SetStrokeStyle("#210")
	cv.SetLineWidth(b.FontSize / 3)
	cv.StrokeRect(b.X, b.Y, b.SX, b.SY)
	cv.SetStrokeStyle(border)
	cv.SetLineWidth(b.FontSize / 8)
	cv.StrokeRect(b.X, b.Y, b.SX, b.SY)
	if b.RightText != "" {
		DrawMenuText(cv, b.Text(), b.X+b.FontSize, b.Y+b.SY/2, b.FontSize, false, text)
		cv.SetFont(MenuFont, b.FontSize*0.8)
		w := cv.MeasureText(b.RightText).Width
		DrawMenuText(cv, b.RightText, b.X+b.SX-b.FontSize-w, b.Y+b.SY/2, b.FontSize*0.8, false, text)
	} else {
		DrawMenuText(cv, b.Text(), b.X+b.SX/2, b.Y+b.SY/2, b.FontSize, true, text)
	}
}

func (b *MenuButton) Click() {
	b.ClickImpl()
}

// MenuLabel is a text of the main menu.
type MenuLabel struct {
	X        float64
	Y        float64
	FontSize float64
	Centered bool
	// Small letters are easier to read in longer texts
	Lowercase bool
	Text      func() string
}

func (l *MenuLabel) Render(cv *canvas.Canvas) {
	if l.Lowercase {
		cv.SetFillStyle(menuTextColor)
		cv.SetFont(Font, l.FontSize)
		cv.FillText(l.Text(), l.X, l.Y+l.FontSize*0.33)
		return
	}
	DrawMenuText(cv, l.Text(), l.X, l.Y, l.FontSize, l.Centered, menuTextColor)
}

func (l *MenuLabel) CaptureClick(x float64, y float64) {}
