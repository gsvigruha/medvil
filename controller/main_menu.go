package controller

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/tfriedel6/canvas"
	"image/color"
	"math"
	"medvil/maps"
	"medvil/model/stats"
	"medvil/view/gui"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type MenuPage uint8

const (
	MenuPageNone     MenuPage = 0
	MenuPageNewGame  MenuPage = 1
	MenuPageLoad     MenuPage = 2
	MenuPageHelp     MenuPage = 3
	MenuPageSettings MenuPage = 4
	MenuPageSave     MenuPage = 5
	MenuPageConfirm  MenuPage = 6
)

// Relative to the size of the text
const menuPageMargin = 2.0
const menuPageTop = 4.8
const menuWidth = 20.0

// The title is as wide as the buttons if its letters have this size
const menuTitleSize = 0.19

const menuBackground = "icon/gui/background.png"
const menuBackgroundW = 2054.0
const menuBackgroundH = 1540.0

const maxFileNameLength = 20

// MainMenu fills the whole window. It has a column of buttons, and most of them open a
// page next to it. During a game it has a few more buttons, and the game is stopped
// while the menu is open.
type MainMenu struct {
	cp       *ControlPanel
	menu     *gui.Panel
	pageP    *gui.Panel
	help     *Splash
	page     MenuPage
	config   *maps.MapConfig
	fileFrom int
	fileName string
	// The question of the confirmation page, and what to do if the answer is yes
	question string
	confirm  func()
	w, h     float64
	pageX    float64
	// u is the size of the text, everything is proportional to it
	u float64
}

func MainMenuToControlPanel(cp *ControlPanel) {
	m := &MainMenu{cp: cp, config: &maps.MapConfig{Size: 100, Hills: 5, Lakes: 5, Trees: 5, Resources: 5}}
	m.Setup()
	cp.SetDynamicPanel(m)
	cp.C.KeyHandler = m
}

// menuHeight returns the height of a column of buttons relative to the text.
func menuHeight(rows float64) float64 {
	return 3.8*rows + 2.2
}

func text(s string) func() string {
	return func() string { return s }
}

// Setup creates the panels for the current size of the window.
func (m *MainMenu) Setup() {
	m.w, m.h = float64(m.cp.C.W), float64(m.cp.C.H)
	m.u = math.Min(gui.FontSize*1.5, math.Min(m.h/45, m.w/70))
	inGame := m.inGame()
	// The size of the text on the buttons
	u := m.u
	if inGame {
		// The buttons are inside the control panel, below its icons
		rows := 8.0
		side := math.Min(ControlPanelSX, m.w*0.35)
		top := firstRowTop() + LargeIconS + IconS
		u = math.Min(u, math.Min(side*0.88/menuWidth, (m.h*0.95-top)/menuHeight(rows)))
		m.menu = &gui.Panel{X: (side - u*menuWidth) / 2, Y: top, SX: u * menuWidth, SY: u * menuHeight(rows), Style: gui.PanelStyleTransparent}
		m.pageX = side + m.u*2
	} else {
		m.menu = &gui.Panel{X: m.w * 0.05, Y: m.h * 0.27, SX: u * menuWidth, SY: u * menuHeight(6), Style: gui.PanelStyleDark}
		m.pageX = m.menu.X + m.menu.SX + u*2
	}
	m.menu.SingleClick = true

	i := 0
	add := func(name string, page MenuPage, click func()) *gui.MenuButton {
		b := &gui.MenuButton{
			ButtonGUI: gui.ButtonGUI{X: m.menu.X + u*1.5, Y: m.menu.Y + u*1.5 + u*3.8*float64(i), SX: m.menu.SX - u*3, SY: u * 3},
			Text:      text(name), FontSize: u * 1.2, ClickImpl: click}
		if page != MenuPageNone {
			b.Highlight = func() bool { return m.page == page }
			b.ClickImpl = func() { m.ShowPage(page) }
		}
		m.menu.AddButton(b)
		i++
		return b
	}
	c := m.cp.C
	if inGame {
		add("Resume", MenuPageNone, func() { CPActionCancel(c) })
		add("Save Game", MenuPageSave, nil)
	} else {
		latest := ""
		for _, game := range SavedGames() {
			if !game.Example {
				latest = game.File
				break
			}
		}
		add("Continue", MenuPageNone, func() { c.Load(latest) }).Disabled = func() bool { return latest == "" }
	}
	add("New Game", MenuPageNewGame, nil)
	add("Load Game", MenuPageLoad, nil)
	add("How to Play", MenuPageHelp, nil)
	add("Settings", MenuPageSettings, nil)
	if inGame {
		add("Main Menu", MenuPageNone, c.QuitGame)
	}
	add("Quit", MenuPageNone, func() {
		if c.Save(autosaveFile) {
			c.Window.Close()
		}
	})

	m.setupPage()
}

func (m *MainMenu) inGame() bool {
	return m.cp.C.Map != nil
}

// askToLeave runs f. If there is a game in progress, the player has to confirm it.
func (m *MainMenu) askToLeave(question string, f func()) {
	if !m.inGame() {
		f()
		return
	}
	m.question, m.confirm = question, f
	m.ShowPage(MenuPageConfirm)
}

// ShowPage opens a page, or closes it if it is already open.
func (m *MainMenu) ShowPage(page MenuPage) {
	if m.page == page {
		page = MenuPageNone
	}
	m.page = page
	m.fileFrom = 0
	m.cp.SelectedHelperPanel.Clear()
	m.setupPage()
}

func (m *MainMenu) setupPage() {
	m.pageP, m.help = nil, nil
	switch m.page {
	case MenuPageNewGame:
		m.setupNewGame()
	case MenuPageLoad:
		m.setupLoad()
	case MenuPageSettings:
		m.setupSettings()
	case MenuPageSave:
		m.setupSave()
	case MenuPageConfirm:
		m.setupConfirm()
	case MenuPageHelp:
		m.help = &Splash{}
		m.help.Setup(m.cp, m.pagePanel(), m.u)
	}
}

// pagePanel returns an empty panel. All pages have the same place and size. The
// margin on the sides is menuPageMargin, and the content starts at menuPageTop.
func (m *MainMenu) pagePanel() *gui.Panel {
	x := m.pageX
	sx := math.Min(m.w*0.95-x, math.Max(m.u*42, LargeIconD*18))
	return &gui.Panel{X: x, Y: m.h * 0.1, SX: sx, SY: m.h * 0.8, Style: gui.PanelStyleDark, SingleClick: true}
}

func (m *MainMenu) createPage(title string) *gui.Panel {
	p := m.pagePanel()
	p.AddLabel(&gui.MenuLabel{X: p.X + p.SX/2, Y: p.Y + m.u*2.4, FontSize: m.u * 1.6, Centered: true, Text: text(title)})
	m.pageP = p
	return p
}

func (m *MainMenu) setupNewGame() {
	u := m.u
	p := m.createPage("New Game")
	x, sx := p.X, p.SX
	for i, o := range []struct {
		name           string
		min, max, step int
		value          *int
	}{
		{"Map size", 100, 200, 50, &m.config.Size},
		{"Hills", 3, 10, 1, &m.config.Hills},
		{"Lakes", 3, 10, 1, &m.config.Lakes},
		{"Trees", 3, 10, 1, &m.config.Trees},
		{"Resources", 3, 10, 1, &m.config.Resources},
	} {
		o := o
		y := p.Y + u*(menuPageTop+3*float64(i))
		p.AddLabel(&gui.MenuLabel{X: x + u*menuPageMargin, Y: y + u, FontSize: u * 1.2, Text: text(o.name)})
		p.AddLabel(&gui.MenuLabel{X: x + sx - u*6, Y: y + u, FontSize: u * 1.2, Centered: true, Text: func() string { return strconv.Itoa(*o.value) }})
		p.AddButton(&gui.SimpleButton{
			ButtonGUI: gui.ButtonGUI{Icon: "minus", X: x + sx - u*10, Y: y, SX: u * 2, SY: u * 2, Disabled: func() bool { return *o.value-o.step < o.min }},
			ClickImpl: func() { *o.value -= o.step }})
		p.AddButton(&gui.SimpleButton{
			ButtonGUI: gui.ButtonGUI{Icon: "plus", X: x + sx - u*4, Y: y, SX: u * 2, SY: u * 2, Disabled: func() bool { return *o.value+o.step > o.max }},
			ClickImpl: func() { *o.value += o.step }})
	}
	p.AddButton(&gui.MenuButton{
		ButtonGUI: gui.ButtonGUI{X: x + sx/2 - u*7, Y: p.Y + u*(menuPageTop+3*5+1), SX: u * 14, SY: u * 3},
		Text:      text("Start Game"), FontSize: u * 1.2,
		ClickImpl: func() {
			m.askToLeave("Start a new game?", func() { m.cp.C.NewMap(*m.config) })
		}})
}

func (m *MainMenu) setupLoad() {
	games := SavedGames()
	p := m.createPage("Load Game")
	if len(games) == 0 {
		p.AddLabel(&gui.MenuLabel{X: p.X + p.SX/2, Y: p.Y + m.u*8, FontSize: m.u * 1.2, Centered: true, Text: text("There are no saved games")})
	}
	m.addFiles(p, games, p.Y+m.u*menuPageTop, 8, func(game SavedGame) {
		m.askToLeave("Load "+game.Name()+"?", func() { m.cp.C.Load(game.File) })
	})
}

// setupSave has a text field for the name, and a list of the games to overwrite.
func (m *MainMenu) setupSave() {
	u := m.u
	p := m.createPage("Save Game")
	x, sx, y := p.X, p.SX, p.Y+u*menuPageTop
	var games []SavedGame
	for _, game := range SavedGames() {
		if !game.Example && game.File != autosaveFile {
			games = append(games, game)
		}
	}
	file := func() string { return strings.TrimSpace(m.fileName) + ".mdvl" }
	p.AddLabel(&gui.CustomImageLabel{RenderFn: func(cv *canvas.Canvas) {
		cv.SetFillStyle(color.RGBA{R: 0, G: 0, B: 0, A: 192})
		cv.FillRect(x+u*menuPageMargin, y, sx-u*14.5, u*3)
		cv.SetStrokeStyle("#A85")
		cv.SetLineWidth(1)
		cv.StrokeRect(x+u*menuPageMargin, y, sx-u*14.5, u*3)
	}})
	p.AddLabel(&gui.MenuLabel{X: x + u*(menuPageMargin+1), Y: y + u*1.5, FontSize: u * 1.2, Lowercase: true, Text: func() string {
		if time.Now().UnixMilli()%1000 < 500 {
			return m.fileName + "_"
		}
		return m.fileName
	}})
	p.AddButton(&gui.MenuButton{
		ButtonGUI: gui.ButtonGUI{X: x + sx - u*12, Y: y, SX: u * 10, SY: u * 3, Disabled: func() bool {
			return strings.TrimSpace(m.fileName) == "" || strings.HasPrefix(file(), "example")
		}},
		Text: func() string {
			for _, game := range games {
				if game.File == file() {
					return "Overwrite"
				}
			}
			return "Save"
		},
		FontSize: u * 1.2,
		ClickImpl: func() {
			if m.cp.C.Save(file()) {
				CPActionCancel(m.cp.C)
			}
		}})
	p.AddLabel(&gui.MenuLabel{X: x + u*menuPageMargin, Y: y + u*4.4, FontSize: u, Lowercase: true,
		Text: text("Type a name, or pick a game to overwrite.")})
	m.addFiles(p, games, y+u*5.8, 6, func(game SavedGame) { m.fileName = game.Name() })
}

func (m *MainMenu) setupConfirm() {
	u := m.u
	p := m.createPage(m.question)
	p.AddLabel(&gui.MenuLabel{X: p.X + u*menuPageMargin, Y: p.Y + u*(menuPageTop+0.5), FontSize: u, Lowercase: true,
		Text: text("The progress since your last save will be lost.")})
	for i, b := range []struct {
		name  string
		click func()
	}{{"Yes", m.confirm}, {"No", func() { m.ShowPage(MenuPageNone) }}} {
		p.AddButton(&gui.MenuButton{
			ButtonGUI: gui.ButtonGUI{X: p.X + p.SX/2 + u*(11*float64(i)-10.5), Y: p.Y + u*(menuPageTop+2.5), SX: u * 10, SY: u * 3},
			Text:      text(b.name), FontSize: u * 1.2, ClickImpl: b.click})
	}
}

// addFiles adds a list of saved games with buttons to scroll if there are too many.
func (m *MainMenu) addFiles(p *gui.Panel, games []SavedGame, y float64, maxRows int, click func(SavedGame)) {
	u, x, sx := m.u, p.X, p.SX
	for i := m.fileFrom; i < len(games) && i < m.fileFrom+maxRows; i++ {
		game := games[i]
		right := game.Time.Format("2006-01-02 15:04")
		if game.Example {
			right = "example"
		}
		p.AddButton(&gui.MenuButton{
			ButtonGUI: gui.ButtonGUI{X: x + u*menuPageMargin, Y: y + u*3.2*float64(i-m.fileFrom), SX: sx - u*4, SY: u * 2.5},
			Text:      text(game.Name()), RightText: right, FontSize: u,
			ClickImpl: func() { click(game) }})
	}
	if len(games) > maxRows {
		scroll := func(name string, x float64, d int) {
			p.AddButton(&gui.MenuButton{
				ButtonGUI: gui.ButtonGUI{X: x, Y: p.Y + p.SY - u*3.7, SX: u * 8, SY: u * 2.5,
					Disabled: func() bool { return m.fileFrom+d < 0 || m.fileFrom+d >= len(games) }},
				Text: text(name), FontSize: u,
				ClickImpl: func() {
					m.fileFrom += d
					m.setupPage()
				}})
		}
		scroll("Previous", x+u*2, -maxRows)
		scroll("Next", x+sx-u*10, maxRows)
	}
}

func onOff(v *bool) (func() string, func()) {
	return func() string {
		if *v {
			return "On"
		}
		return "Off"
	}, func() { *v = !*v }
}

func (m *MainMenu) setupSettings() {
	u := m.u
	vs := &m.cp.C.ViewSettings
	p := m.createPage("Settings")
	x, sx := p.X, p.SX
	i := 0
	add := func(name string, value func() string, change func()) {
		y := p.Y + u*(menuPageTop+3.2*float64(i))
		p.AddLabel(&gui.MenuLabel{X: x + u*menuPageMargin, Y: y + u*1.25, FontSize: u * 1.1, Text: text(name)})
		p.AddButton(&gui.MenuButton{
			ButtonGUI: gui.ButtonGUI{X: x + sx - u*12, Y: y, SX: u * 10, SY: u * 2.5},
			Text:      value, FontSize: u * 1.1,
			ClickImpl: func() {
				change()
				m.cp.C.SaveSettings()
			}})
		i++
	}
	addSwitch := func(name string, v *bool) {
		value, change := onOff(v)
		add(name, value, change)
	}
	addSwitch("Household warnings", &vs.ShowHouseIcons)
	addSwitch("Flags on allocated land", &vs.ShowAllocatedFields)
	addSwitch("Town labels", &vs.ShowLabels)
	addSwitch("Suggestions", &vs.ShowSuggestions)
	if m.inGame() {
		// The rest can only be changed in the main menu
		return
	}
	add("Chart history", func() string { return strconv.Itoa(stats.MaxHistory/12) + " years" }, func() {
		if stats.MaxHistory == 120 {
			stats.MaxHistory = 1200
		} else if stats.MaxHistory == 1200 {
			stats.MaxHistory = 2400
		} else {
			stats.MaxHistory = 120
		}
	})
	add("Icon size", func() string { return [...]string{"Auto", "Small", "Medium", "Large"}[vs.Size%4] }, func() {
		vs.Size = (vs.Size + 1) % 4
		m.cp.SetupDims(m.cp.C.W, m.cp.C.H)
	})
	add("Resolution *", func() string { return ResolutionStr(vs.Resolution) }, func() { vs.Resolution = (vs.Resolution + 1) % 3 })
	addSwitch("Full screen *", &vs.FullScreen)
	p.AddLabel(&gui.MenuLabel{X: x + sx/2, Y: p.Y + u*(menuPageTop+3.2*8+1), FontSize: u * 0.9, Centered: true, Text: text("* applied after restart")})
}

func (m *MainMenu) CaptureKey(key glfw.Key) {
	if m.cp.C.Loading() {
		return
	}
	if key == glfw.KeyEscape {
		if m.page != MenuPageNone {
			m.ShowPage(MenuPageNone)
		} else if m.inGame() {
			CPActionCancel(m.cp.C)
		}
	} else if m.page == MenuPageSave {
		if (key >= glfw.KeyA && key <= glfw.KeyZ) || key == glfw.KeySpace || (key >= glfw.Key0 && key <= glfw.Key9) {
			if len(m.fileName) < maxFileNameLength {
				m.fileName += strings.ToLower(string(rune(key)))
			}
		} else if key == glfw.KeyBackspace && len(m.fileName) > 0 {
			m.fileName = m.fileName[:len(m.fileName)-1]
		}
	}
}

func (m *MainMenu) CaptureMove(x, y float64) {
	m.menu.CaptureMove(x, y)
	if m.pageP != nil {
		m.pageP.CaptureMove(x, y)
	}
	if m.help != nil {
		m.help.CaptureMove(x, y)
	}
}

func (m *MainMenu) CaptureClick(x, y float64) {
	if m.cp.C.Loading() {
		return
	}
	if !m.cp.SelectedHelperPanel.IsEmpty() {
		// Close the message
		m.cp.SelectedHelperPanel.Clear()
		return
	}
	// The click can replace the page
	page, help := m.pageP, m.help
	m.menu.CaptureClick(x, y)
	if page != nil {
		page.CaptureClick(x, y)
	}
	if help != nil {
		help.CaptureClick(x, y)
	}
}

func (m *MainMenu) Render(cv *canvas.Canvas) {
	if m.inGame() {
		cv.SetFillStyle(color.RGBA{R: 0, G: 0, B: 0, A: 128})
		cv.FillRect(0, 0, m.w, m.h)
	} else {
		// Fill the window without distorting the picture
		scale := math.Max(m.w/menuBackgroundW, m.h/menuBackgroundH)
		sw, sh := m.w/scale, m.h/scale
		cv.DrawImage(filepath.FromSlash(menuBackground), (menuBackgroundW-sw)/2, (menuBackgroundH-sh)/2, sw, sh, 0, 0, m.w, m.h)
		gui.DrawMenuText(cv, "Medville", m.menu.X+m.menu.SX/2, m.h*0.16, m.menu.SX*menuTitleSize, true, "#FD9")
	}

	m.menu.Render(cv)
	if m.pageP != nil {
		m.pageP.Render(cv)
	}
	if m.help != nil {
		m.help.Render(cv)
	}
	if m.cp.C.Loading() {
		m.renderMessage(cv, "Loading...")
	} else if labels := m.cp.SelectedHelperPanel.Labels; len(labels) > 0 {
		if l, ok := labels[0].(*gui.TextLabel); ok {
			m.renderMessage(cv, l.Text)
		}
	}
}

func (m *MainMenu) renderMessage(cv *canvas.Canvas, message string) {
	cv.SetFillStyle(color.RGBA{R: 0, G: 0, B: 0, A: 128})
	cv.FillRect(0, 0, m.w, m.h)
	p := &gui.Panel{X: m.w/2 - m.u*14, Y: m.h/2 - m.u*3, SX: m.u * 28, SY: m.u * 6, Style: gui.PanelStyleDark}
	p.AddLabel(&gui.MenuLabel{X: m.w / 2, Y: m.h / 2, FontSize: m.u * 1.5, Centered: true, Text: text(message)})
	p.Render(cv)
}

func (m *MainMenu) Clear() {}

func (m *MainMenu) Refresh() {}

func (m *MainMenu) GetHelperSuggestions() *gui.Suggestion {
	return nil
}
