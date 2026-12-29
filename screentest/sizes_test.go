package screentest

import (
	"fmt"
	"github.com/tfriedel6/canvas"
	"github.com/tfriedel6/canvas/backend/goglbackend"
	"image/jpeg"
	"medvil/controller"
	"medvil/model/economy"
	"medvil/model/social"
	"medvil/view/gui"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

// Common screens in pixels. Macs have twice as many pixels as the size of the window.
var screenSizes = []struct {
	name string
	w, h int
}{
	{"XGA", 1024, 768},
	{"HD window, Windows or Linux", 1280, 720},
	{"Steam Deck", 1280, 800},
	{"small laptop", 1366, 768},
	{"laptop", 1440, 900},
	{"laptop", 1600, 900},
	{"Full HD", 1920, 1080},
	{"WUXGA", 1920, 1200},
	{"ultrawide", 2560, 1080},
	{"QHD, or HD window on Mac", 2560, 1440},
	{"MacBook Air 13", 2560, 1664},
	{"MacBook Pro 14 window", 3024, 1694},
	{"MacBook Pro 14", 3024, 1964},
	{"ultrawide QHD", 3440, 1440},
	{"MacBook Pro 16", 3456, 2234},
	{"4K", 3840, 2160},
	{"iMac 5K", 5120, 2880},
}

// Screens to save screenshots of. Screenshots with problems are always saved.
var screenshotSizes = map[string]bool{"1024x768": true, "1280x720": true, "1920x1080": true, "3024x1694": true}

// testScreenSizes draws the menus and the panels in the size of common screens. They
// can be larger than the display, so the game is drawn on an offscreen canvas.
func testScreenSizes(t *testing.T) {
	onMain(t, func(c *controller.Controller) {
		field := reflect.ValueOf(c).Elem().FieldByName("ctx")
		ctx := (*goglbackend.GLContext)(unsafe.Pointer(field.Pointer()))
		screen, w, h, m := game.Canvas, c.W, c.H, c.Map
		defer func() {
			game.Canvas, c.Map = screen, m
			controller.CPActionCancel(c)
			c.ControlPanel.SetupDims(w, h)
		}()
		c.X, c.Y = -1, -1
		c.Paused = true
		tw := town(c)
		townName := tw.Name
		defer func() { tw.Name = townName }()
		for _, name := range social.TownNames {
			if len(name) > len(tw.Name) {
				tw.Name = name
			}
		}
		workshop := tw.Workshops[0]
		if workshop.Manufacture == nil {
			workshop.Manufacture = economy.AllManufacture[0]
		}

		for a := range tw.Marketplace.Prices {
			tw.Marketplace.Prices[a] = social.MaxPrice
		}
		tr := tw.Transfers
		for _, c := range []*social.TransferCategories{&tr.Farm, &tr.Workshop, &tr.Mine, &tr.Factory, &tr.Trader, &tr.Tower} {
			c.Rate, c.Threshold = 90, 1000
		}

		for _, size := range screenSizes {
			backend, err := goglbackend.NewOffscreen(size.w, size.h, false, ctx)
			if err != nil {
				t.Fatal(err)
			}
			cv := canvas.New(backend)
			game.Canvas = cv
			draw := func(name string) {
				if c.Map != nil {
					// Some panels are empty until they are refreshed
					c.Refresh()
				}
				c.RenderCnt = 0
				game.Frame()
				problems := layoutProblems(c, cv)
				for _, p := range problems {
					t.Errorf("%dx%d (%s), %s: %s", size.w, size.h, size.name, name, p)
				}
				if screenshotDir != "" && (len(problems) > 0 || screenshotSizes[fmt.Sprintf("%dx%d", size.w, size.h)]) {
					w := size.w
					if !c.ControlPanel.IsMenuOpen() {
						// Only the control panel is checked
						w = int(controller.ControlPanelSX)
					}
					saveCanvas(t, cv, w, fmt.Sprintf("size_%dx%d_%s", size.w, size.h, name))
				}
			}
			for _, inGame := range []bool{false, true} {
				c.Map = nil
				prefix := "menu"
				if inGame {
					c.Map = m
					prefix = "game_menu"
				}
				c.ControlPanel.SetupDims(size.w, size.h)
				c.ShowMenu()
				menu := panels(c, dynamicPanel)[0]
				var names []string
				for _, b := range menu.Buttons {
					names = append(names, b.(*gui.MenuButton).Text())
				}
				draw(prefix)
				for i, name := range names {
					switch name {
					case "New Game", "Load Game", "Save Game", "How to Play", "Settings":
						menu.Buttons[i].Click()
						draw(prefix + "_" + strings.ReplaceAll(name, " ", "_"))
					}
				}
			}
			for _, panel := range []struct {
				name string
				open func()
			}{
				{"buildings", c.ShowBuildingController},
				{"infra", c.ShowInfraController},
				{"townhall", func() { controller.TownhallToControlPanel(c.ControlPanel, tw.Townhall) }},
				{"market", func() { controller.MarketplaceToControlPanel(c.ControlPanel, tw.Marketplace) }},
				{"farm", func() { controller.FarmToControlPanel(c.ControlPanel, tw.Farms[0]) }},
				{"workshop", func() { controller.WorkshopToControlPanel(c.ControlPanel, workshop) }},
			} {
				c.Reset()
				panel.open()
				draw("panel_" + panel.name)
				if panel.name == "townhall" {
					tabs := panels(c, dynamicPanel)[0].Buttons
					for i := 1; i < len(tabs); i++ {
						tabs[i].Click()
						draw(fmt.Sprintf("panel_townhall_%d", i+1))
					}
				}
			}
			backend.Delete()
		}
	})
}

// saveCanvas saves the left side of a canvas.
func saveCanvas(t *testing.T, cv *canvas.Canvas, w int, name string) {
	f, err := os.Create(filepath.Join(screenshotDir, name+".jpg"))
	if err != nil {
		t.Error(err)
		return
	}
	defer f.Close()
	img := cv.GetImageData(0, 0, w, cv.Height())
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Error(err)
	}
}

type box struct {
	name           string
	x1, y1, x2, y2 float64
}

func (b box) inside(o box) bool {
	const e = 1.0
	return b.x1 >= o.x1-e && b.y1 >= o.y1-e && b.x2 <= o.x2+e && b.y2 <= o.y2+e
}

func (b box) overlaps(o box) bool {
	const e = 1.0
	return b.x1 < o.x2-e && o.x1 < b.x2-e && b.y1 < o.y2-e && o.y1 < b.y2-e
}

func (b box) String() string {
	return fmt.Sprintf("%q at %.0f-%.0f, %.0f-%.0f", b.name, b.x1, b.x2, b.y1, b.y2)
}

// layoutProblems looks for texts and buttons that are outside of their panel, or
// cover each other.
func layoutProblems(c *controller.Controller, cv *canvas.Canvas) []string {
	var problems []string
	add := func(format string, args ...interface{}) { problems = append(problems, fmt.Sprintf(format, args...)) }
	width := func(font string, size float64, text string) float64 {
		cv.SetFont(font, size)
		return cv.MeasureText(text).Width
	}
	window := box{"window", 0, 0, float64(cv.Width()), float64(cv.Height())}
	side := box{"control panel", 0, 0, controller.ControlPanelSX, controller.ControlPanelSY}

	var check func(p *gui.Panel, texts, buttons *[]box)
	check = func(p *gui.Panel, texts, buttons *[]box) {
		for _, b := range p.Buttons {
			if nb, ok := b.(*gui.NumberPanelButton); ok {
				// The number is set when its buttons are rendered
				nb.Render(cv)
			}
		}
		for _, l := range p.Labels {
			switch l := l.(type) {
			case *gui.MenuLabel:
				font := gui.MenuFont
				if l.Lowercase {
					font = gui.Font
				}
				w, x := width(font, l.FontSize, l.Text()), l.X
				if l.Centered {
					x -= w / 2
				}
				*texts = append(*texts, box{l.Text(), x, l.Y - l.FontSize/2, x + w, l.Y + l.FontSize/2})
			case *gui.ImageLabel:
				b := box{l.Icon, l.X, l.Y, l.X + l.SX, l.Y + l.SY}
				if l.Icon == "arrow_xsmall_down" {
					// The rest of the image is empty
					b = box{l.Icon, l.X + l.SX*0.27, l.Y + l.SY*0.52, l.X + l.SX*0.72, l.Y + l.SY*0.95}
				}
				*buttons = append(*buttons, b)
			case *gui.TextLabel:
				size := gui.FontSize
				if l.Large {
					size *= 1.5
				}
				if l.Text != "" && !l.Editable {
					*texts = append(*texts, box{l.Text, l.X, l.Y - size*0.75, l.X + width(gui.Font, size, l.Text), l.Y})
				}
			}
		}
		for _, b := range p.Buttons {
			v := reflect.Indirect(reflect.ValueOf(b))
			g := v.FieldByName("ButtonGUI")
			if !g.IsValid() {
				if g = v.FieldByName("b"); !g.IsValid() {
					continue
				}
			}
			g = reflect.Indirect(g)
			num := func(name string) float64 { return g.FieldByName(name).Float() }
			name, _, _ := buttonPos(b)
			bb := box{name, num("X"), num("Y"), num("X") + num("SX"), num("Y") + num("SY")}
			*buttons = append(*buttons, bb)
			if mb, ok := b.(*gui.MenuButton); ok {
				w := width(gui.MenuFont, mb.FontSize, mb.Text()) + mb.FontSize
				if mb.RightText != "" {
					w += width(gui.MenuFont, mb.FontSize*0.8, mb.RightText) + mb.FontSize*1.5
				}
				if w > mb.SX {
					add("the text does not fit in button %v", bb)
				}
			}
		}
		for _, d := range p.DropDowns {
			*buttons = append(*buttons, box{"dropdown", d.X, d.Y, d.X + d.SX, d.Y + d.SY})
		}
		for _, sub := range p.Panels {
			check(sub, texts, buttons)
		}
	}

	names := []string{topPanel, dynamicPanel}
	if c.ControlPanel.IsMenuOpen() {
		names = names[1:]
	}
	for _, name := range names {
		ps := panels(c, name)
		if !c.ControlPanel.IsMenuOpen() && len(ps) > 1 {
			// The first panel contains the selected tab
			ps = ps[:1]
		}
		for _, p := range ps {
			bounds := side
			if c.ControlPanel.IsMenuOpen() {
				bounds = box{"page", p.X, p.Y, p.X + p.SX, p.Y + p.SY}
				if !bounds.inside(window) {
					add("the page is outside of the window: %v", bounds)
				}
			}
			// Tabs cover each other, so panels are checked separately
			var texts, buttons []box
			check(p, &texts, &buttons)
			for _, b := range append(append([]box{}, texts...), buttons...) {
				if !b.inside(bounds) {
					add("outside of the %s: %v", bounds.name, b)
				}
			}
			for i, a := range texts {
				for _, b := range texts[i+1:] {
					// The same label can be added twice
					if a.overlaps(b) && a != b {
						add("texts overlap: %v and %v", a, b)
					}
				}
				for _, b := range buttons {
					if _, err := strconv.Atoi(a.name); err == nil && strings.HasPrefix(b.name, "artifacts/") {
						// Amounts are on the edge of the icons of goods
						continue
					}
					if a.overlaps(b) {
						add("text covers an icon or button: %v and %v", a, b)
					}
				}
			}
		}
	}
	return problems
}
