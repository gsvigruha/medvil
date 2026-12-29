package gui

import (
	"github.com/tfriedel6/canvas"
	"image/color"
)

const borderColor = "#A85"
const borderColorHighlight = "#FE9"
const headingColor = "#FEC"

// Background of tasks, bright enough for the dark icons on them
var ColorParchment = color.RGBA{R: 228, G: 208, B: 168, A: 240}

const SlotStyleRegular = 0
const SlotStyleSelected = 1
const SlotStyleSelectedStrong = 2
const SlotStyleSelectedStrongest = 3

// DrawSlot draws the background and the border of an icon.
func DrawSlot(cv *canvas.Canvas, x, y, sx, sy float64, style uint8) {
	cv.SetFillStyle(color.RGBA{R: 8, G: 5, B: 2, A: 144})
	cv.FillRect(x, y, sx, sy)
	border := "#754"
	if style != SlotStyleRegular {
		border = borderColorHighlight
		cv.SetFillStyle(color.RGBA{R: 255, G: 220, B: 156, A: 56 + style*40})
		cv.FillRect(x, y, sx, sy)
	}
	cv.SetStrokeStyle(border)
	cv.SetLineWidth(FontSize / 10)
	cv.StrokeRect(x, y, sx, sy)
}

// DrawSlotIf draws a selected or a regular slot.
func DrawSlotIf(cv *canvas.Canvas, b ButtonGUI, selected bool) {
	style := uint8(SlotStyleRegular)
	if selected {
		style = SlotStyleSelected
	}
	DrawSlot(cv, b.X, b.Y, b.SX, b.SY, style)
}

// DimSlot makes the icons that are not selected darker.
func DimSlot(cv *canvas.Canvas, b ButtonGUI) {
	cv.SetFillStyle(color.RGBA{R: 0, G: 0, B: 0, A: 72})
	cv.FillRect(b.X, b.Y, b.SX, b.SY)
}

// HeadingLabel is the title of a section, with a line on its right until EX.
type HeadingLabel struct {
	X    float64
	Y    float64
	EX   float64
	Text string
}

func (l *HeadingLabel) Size() float64 {
	if l.EX == 0 {
		// Titles are next to the money, so they have less space
		return FontSize * 0.92
	}
	return FontSize * 1.1
}

func (l *HeadingLabel) Render(cv *canvas.Canvas) {
	size := l.Size()
	DrawMenuText(cv, l.Text, l.X, l.Y-size*0.33, size, false, headingColor)
	start := l.X + cv.MeasureText(l.Text).Width + size*0.6
	if start < l.EX {
		cv.SetStrokeStyle("#754")
		cv.SetLineWidth(FontSize / 12)
		cv.BeginPath()
		cv.MoveTo(start, l.Y-size*0.3)
		cv.LineTo(l.EX, l.Y-size*0.3)
		cv.Stroke()
	}
}

func (l *HeadingLabel) CaptureClick(x float64, y float64) {}

// AddHeading adds a section title. There is no line if ex is 0.
func (p *Panel) AddHeading(text string, x, y, ex float64) {
	p.AddLabel(&HeadingLabel{Text: text, X: x, Y: y, EX: ex})
}

// DrawPanelFrame draws the edge of the control panel and the bar on its top.
func DrawPanelFrame(cv *canvas.Canvas, sx, sy, barSY float64) {
	w := FontSize / 6
	for _, line := range []struct {
		style string
		w     float64
	}{{"#210", w * 2}, {borderColor, w}} {
		cv.SetStrokeStyle(line.style)
		cv.SetLineWidth(line.w)
		cv.BeginPath()
		cv.MoveTo(0, barSY)
		cv.LineTo(sx, barSY)
		cv.Stroke()
		cv.BeginPath()
		cv.MoveTo(sx-w/2, 0)
		cv.LineTo(sx-w/2, sy)
		cv.Stroke()
	}
}

// DrawImageFrame draws the border of the map and the charts.
func DrawImageFrame(cv *canvas.Canvas, x, y, sx, sy float64) {
	cv.SetStrokeStyle("#754")
	cv.SetLineWidth(FontSize / 8)
	cv.StrokeRect(x, y, sx, sy)
}
