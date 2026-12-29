package gui

import (
	"github.com/tfriedel6/canvas"
	"github.com/tfriedel6/canvas/backend/goglbackend"
	"math"
	"path/filepath"
	"strings"
)

type Suggestion struct {
	Message string
	Icon    string
	X       float64
	Y       float64
}

// SuggestionCache stores the inside of the last suggestion. Drawing text is slow, and
// the same suggestion is usually shown for a long time.
type SuggestionCache struct {
	Ctx       *goglbackend.GLContext
	key       suggestionKey
	offscreen *goglbackend.GoGLBackendOffscreen
	cv        *canvas.Canvas
}

type suggestionKey struct {
	s                      Suggestion
	iconS, iconD, fontSize float64
}

// Render draws the suggestion. The edges are drawn directly on the screen, because
// those are antialiased.
func (sc *SuggestionCache) Render(cv *canvas.Canvas, s *Suggestion, iconS, iconD float64) {
	left, top, right, bottom := s.renderBox(cv, iconD)
	x, y := math.Ceil(left)+2, math.Ceil(top)+2
	w, h := math.Floor(right)-2-x, math.Floor(bottom)-2-y
	// The GPU samples textures in blocks of 2x2 pixels starting from the bottom left
	// corner. Having the same blocks in the buffer makes it identical to the screen.
	if int(x)%2 != 0 {
		x, w = x+1, w-1
	}
	if (cv.Height()-int(y+h))%2 != 0 {
		h = h - 1
	}
	key := suggestionKey{s: *s, iconS: iconS, iconD: iconD, fontSize: FontSize}
	if sc.cv == nil || sc.key != key {
		if sc.cv == nil || sc.cv.Width() != int(w) || sc.cv.Height() != int(h) {
			if sc.offscreen != nil {
				sc.offscreen.Delete()
			}
			sc.offscreen, _ = goglbackend.NewOffscreen(int(w), int(h), false, sc.Ctx)
			sc.cv = canvas.New(sc.offscreen)
		}
		sc.key = key
		sc.cv.Save()
		sc.cv.Translate(-x, -y)
		s.Render(sc.cv, iconS, iconD)
		sc.cv.Restore()
	}
	cv.DrawImage(sc.cv, x, y, w, h)
}

func (s *Suggestion) Render(cv *canvas.Canvas, iconS, iconD float64) {
	s.renderBox(cv, iconD)
	lines, _, dh, _ := s.layout(iconD)
	p := iconD / 3.0
	dw := iconD * 2.0
	cv.DrawImage(filepath.FromSlash("icon/gui/"+s.Icon+".png"), s.X+dw+p, s.Y-iconS/2.0+dh, iconS, iconS)
	RenderLines(cv, lines, s.X+dw+p+iconD, s.Y-float64(len(lines)-2)*(FontSize+4)/2.0-4, dh)
}

func (s *Suggestion) layout(iconD float64) (lines []string, mw, dh, th float64) {
	lines = strings.Split(s.Message, "\n")
	for _, line := range lines {
		w := EstimateWidth(line) * FontSize
		if mw < w {
			mw = w
		}
	}

	if s.Y <= iconD*3 {
		dh = iconD
	}
	th = math.Max(float64(len(lines))*(FontSize+4), iconD)
	return
}

// renderBox draws the speech bubble and returns the bounds of its rectangle.
func (s *Suggestion) renderBox(cv *canvas.Canvas, iconD float64) (left, top, right, bottom float64) {
	_, mw, dh, th := s.layout(iconD)
	p := iconD / 3.0
	dw := iconD * 2.0

	cv.SetFillStyle(filepath.FromSlash("texture/wood.png"))
	cv.SetStrokeStyle("#DDD")
	cv.SetLineWidth(2)
	cv.BeginPath()
	cv.LineTo(s.X, s.Y)
	cv.LineTo(s.X+dw, s.Y-p+dh)
	cv.LineTo(s.X+dw, s.Y-p-th/2.0+dh)
	cv.LineTo(s.X+dw+mw+iconD+p*4, s.Y-p-th/2.0+dh)
	cv.LineTo(s.X+dw+mw+iconD+p*4, s.Y+p+th/2.0+dh)
	cv.LineTo(s.X+dw, s.Y+p+th/2.0+dh)
	cv.LineTo(s.X+dw, s.Y+p+dh)
	cv.ClosePath()
	cv.Fill()
	cv.Stroke()
	return s.X + dw, s.Y - p - th/2.0 + dh, s.X + dw + mw + iconD + p*4, s.Y + p + th/2.0 + dh
}

func RenderLines(cv *canvas.Canvas, lines []string, x, y, dh float64) {
	cv.SetFillStyle("#FED")
	cv.SetFont(Font, FontSize)
	for i, line := range lines {
		cv.FillText(line, x, y+float64(i)*(FontSize+4)+dh)
	}
}
