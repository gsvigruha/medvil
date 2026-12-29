package gui

import (
	"github.com/tfriedel6/canvas"
	"image/color"
	"math"
	"path/filepath"
)

// Size of the wood texture
const woodSX = 640.0
const woodSY = 213.0

const PanelStyleWood = 0
const PanelStyleDark = 1
const PanelStyleTransparent = 2

type Panel struct {
	X           float64
	Y           float64
	SX          float64
	SY          float64
	Buttons     []Button
	Labels      []Label
	Panels      []*Panel
	DropDowns   []*DropDown
	SingleClick bool
	Style       uint8
}

func (p *Panel) Render(cv *canvas.Canvas) {
	if p.Style == PanelStyleWood {
		wood := filepath.FromSlash("texture/wood.png")
		if p.SX > woodSX {
			// Stretch the image, otherwise its edge is visible on the panel
			sy := math.Round(woodSY * p.SX / woodSX)
			for y := 0.0; y < p.SY; y += sy {
				h := math.Min(sy, p.SY-y)
				cv.DrawImage(wood, 0, 0, woodSX, woodSY*h/sy, p.X, p.Y+y, p.SX, h)
			}
		} else {
			cv.SetFillStyle(wood)
			cv.FillRect(p.X, p.Y, p.SX, p.SY)
		}
	} else if p.Style == PanelStyleDark {
		cv.SetFillStyle(color.RGBA{R: 16, G: 10, B: 4, A: 228})
		cv.FillRect(p.X, p.Y, p.SX, p.SY)
		cv.SetStrokeStyle("#A85")
		cv.SetLineWidth(2)
		cv.StrokeRect(p.X, p.Y, p.SX, p.SY)
	}
	for i := range p.Panels {
		p.Panels[i].Render(cv)
	}
	for i := range p.Buttons {
		p.Buttons[i].Render(cv)
	}
	for i := range p.Labels {
		p.Labels[i].Render(cv)
	}
	for i := range p.DropDowns {
		p.DropDowns[i].Render(cv)
	}
}

func (p *Panel) CaptureMove(x float64, y float64) {
	for i := range p.DropDowns {
		if p.DropDowns[i].Contains(x, y) {
			p.DropDowns[i].SetHoover(true)
			return
		} else {
			p.DropDowns[i].SetHoover(false)
		}
	}
	for i := range p.Buttons {
		if p.Buttons[i].Contains(x, y) {
			p.Buttons[i].SetHoover(true)
		} else {
			p.Buttons[i].SetHoover(false)
		}
	}
	for i := range p.Labels {
		if l, ok := p.Labels[i].(LabelWithTooltip); ok {
			if l.Contains(x, y) {
				l.SetHoover(true)
			} else {
				l.SetHoover(false)
			}
		}
	}
	for i := range p.Panels {
		p.Panels[i].CaptureMove(x, y)
	}
}

func (p *Panel) CaptureClick(x float64, y float64) {
	var button Button
	for i := range p.Buttons {
		if p.Buttons[i].Contains(x, y) && p.Buttons[i].Enabled() {
			if p.SingleClick {
				button = p.Buttons[i]
			} else {
				p.Buttons[i].Click()
			}
		}
	}
	if p.SingleClick && button != nil {
		button.Click()
	}
	for i := range p.Panels {
		p.Panels[i].CaptureClick(x, y)
	}
	for i := range p.DropDowns {
		p.DropDowns[i].CaptureClick(x, y)
	}
	for i := range p.Labels {
		p.Labels[i].CaptureClick(x, y)
	}
}

func (p *Panel) Clear() {
	p.Buttons = []Button{}
	p.Labels = []Label{}
	p.Panels = []*Panel{}
	p.DropDowns = []*DropDown{}
}

func (p *Panel) Refresh() {}

func (p *Panel) IsEmpty() bool {
	return len(p.Labels) == 0 && len(p.Buttons) == 0 && len(p.DropDowns) == 0 && len(p.Panels) == 0
}

func (p *Panel) GetHelperSuggestions() *Suggestion {
	return nil
}

func (p *Panel) AddPanel(panel *Panel) {
	p.Panels = append(p.Panels, panel)
}

func (p *Panel) AddLabel(l Label) {
	p.Labels = append(p.Labels, l)
}

func (p *Panel) AddTextLabel(text string, x float64, y float64) *TextLabel {
	l := &TextLabel{Text: text, X: x, Y: y}
	p.Labels = append(p.Labels, l)
	return l
}

func (p *Panel) AddEditableTextLabel(x, y, sx, sy float64) *TextLabel {
	l := &TextLabel{Text: "", X: x, Y: y, SX: sx, SY: sy, Editable: true}
	p.Labels = append(p.Labels, l)
	return l
}

func (p *Panel) AddLargeTextLabel(text string, x float64, y float64) *TextLabel {
	l := &TextLabel{Text: text, X: x, Y: y, Large: true}
	p.Labels = append(p.Labels, l)
	return l
}

func (p *Panel) AddDynamicTextLabel(text func() string, x float64, y float64) *DynamicTextLabel {
	l := &DynamicTextLabel{Text: text, X: x, Y: y}
	p.Labels = append(p.Labels, l)
	return l
}

func (p *Panel) AddImageLabel(icon string, x, y, sx, sy float64, style uint8) *ImageLabel {
	l := &ImageLabel{Icon: icon, X: x, Y: y, SX: sx, SY: sy, Style: style}
	p.Labels = append(p.Labels, l)
	return l
}

func (p *Panel) AddDoubleImageLabel(icon string, subicon string, x, y, sx, sy float64, style uint8) {
	p.Labels = append(p.Labels, &DoubleImageLabel{Icon: icon, SubIcon: subicon, X: x, Y: y, SX: sx, SY: sy, Style: style})
}

func (p *Panel) AddScaleLabel(icon string, x, y, sx, sy, scaleW, scale float64, stacked bool, onHoover func(string)) {
	p.Labels = append(p.Labels, &ScaleLabel{Icon: icon, X: x, Y: y, SX: sx, SY: sy, ScaleW: scaleW, Scale: scale, Stacked: stacked, OnHoover: onHoover})
}

func (p *Panel) AddTextureLabel(texture string, x, y, sx, sy float64) {
	p.Labels = append(p.Labels, &TextureLabel{Texture: texture, X: x, Y: y, SX: sx, SY: sy})
}

func (p *Panel) AddButton(button Button) {
	p.Buttons = append(p.Buttons, button)
}

func (p *Panel) AddDropDown(dropDown *DropDown) {
	p.DropDowns = append(p.DropDowns, dropDown)
}
