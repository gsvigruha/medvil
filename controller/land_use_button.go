package controller

import (
	"github.com/tfriedel6/canvas"
	"medvil/view/gui"
	"strconv"
)

type LandUseController interface {
	SetUseType(uint8)
	GetUseType() uint8
}

type LandUseButton struct {
	b       gui.ButtonGUI
	luc     LandUseController
	useType uint8
	cnt     int
	msg     string
	cp      *ControlPanel
}

func (b *LandUseButton) SetHoover(h bool) {
	b.b.SetHoover(h)
	if h && b.cp != nil && b.msg != "" {
		b.cp.HelperMessage(b.msg, true)
	}
}

func (b LandUseButton) Click() {
	b.luc.SetUseType(b.useType)
	if b.cp != nil && b.msg != "" {
		b.cp.SelectedHelperMessage(b.msg)
	}
}

func (b LandUseButton) Render(cv *canvas.Canvas) {
	gui.DrawSlotIf(cv, b.b, b.luc.GetUseType() == b.useType)
	b.b.Render(cv)
	if b.luc.GetUseType() != b.useType {
		gui.DimSlot(cv, b.b)
	}
	if b.cnt > 0 {
		cv.SetFillStyle("#FED")
		cv.SetFont(gui.Font, gui.FontSize)
		text := strconv.Itoa(b.cnt)
		cv.FillText(text, b.b.X+b.b.SX-float64(len(text))*gui.FontSize*0.5+4, b.b.Y+b.b.SY)
	}
}

func (b LandUseButton) Contains(x float64, y float64) bool {
	return b.b.Contains(x, y)
}

func (b LandUseButton) Enabled() bool {
	return true
}
