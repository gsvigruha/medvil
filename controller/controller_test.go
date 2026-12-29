package controller

import (
	"errors"
	"fmt"
	"github.com/go-gl/glfw/v3.3/glfw"
	"io/ioutil"
	"math"
	"math/rand"
	"medvil/maps"
	"medvil/model"
	"medvil/model/artifacts"
	"medvil/model/building"
	"medvil/model/economy"
	"medvil/model/navigation"
	"medvil/model/social"
	"medvil/model/vehicles"
	"medvil/renderer"
	"medvil/view/gui"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// Tests run in a temporary directory, so they never touch settings or saved games.
func TestMain(m *testing.M) {
	os.Exit(func() int {
		root, err := filepath.Abs("..")
		if err != nil {
			panic(err)
		}
		dir, err := ioutil.TempDir("", "medvil")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		if err := os.Symlink(filepath.Join(root, "samples"), filepath.Join(dir, "samples")); err != nil {
			panic(err)
		}
		if err := os.Chdir(dir); err != nil {
			panic(err)
		}
		defer os.Chdir(root)
		return m.Run()
	}())
}

type testWindow struct{}

func (w *testWindow) GetGLFWWindow() *glfw.Window { return nil }
func (w *testWindow) Close()                      {}
func (w *testWindow) SetController(*Controller)   {}

// newTestController creates a controller without a window or graphics context.
func newTestController() *Controller {
	c := &Controller{W: 1920, H: 1080, Window: &testWindow{}, TimeSpeed: 1}
	c.ControlPanel = &ControlPanel{C: c, topPanel: &gui.Panel{}, HelperPanel: &gui.Panel{}, SelectedHelperPanel: &gui.Panel{}}
	c.ControlPanel.SetDims(SizeMedium)
	c.ShowMenu()
	return c
}

func waitForMap(t *testing.T, c *Controller) {
	t.Helper()
	for i := 0; i < 6000; i++ {
		c.ApplyPendingMap()
		if c.pendingMap == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("map is not ready")
}

func newTestGame(t *testing.T) *Controller {
	t.Helper()
	c := newTestController()
	c.NewMap(maps.MapConfig{Size: 100, Hills: 5, Lakes: 5, Trees: 5, Resources: 5})
	waitForMap(t, c)
	if c.Map == nil {
		t.Fatal("no map")
	}
	return c
}

func press(c *Controller, key glfw.Key) {
	c.KeyboardCallback(nil, key, 0, glfw.Press, 0)
	c.KeyboardCallback(nil, key, 0, glfw.Release, 0)
}

func TestLoadLatestWithoutSavedGames(t *testing.T) {
	os.RemoveAll("saved")
	if f := GetLatestFile(); f != "" {
		t.Fatalf("unexpected file %s", f)
	}
	c := newTestController()
	press(c, glfw.KeyL)
	waitForMap(t, c)
	if c.Map != nil {
		t.Error("there is nothing to load")
	}
}

func TestLoadCorruptGame(t *testing.T) {
	c := newTestGame(t)
	m := c.Map
	os.MkdirAll("saved", 0755)
	ioutil.WriteFile("saved/bad.mdvl", []byte(`{"0": {"SX"`), 0644)
	defer os.Remove("saved/bad.mdvl")
	for _, file := range []string{"bad.mdvl", "missing.mdvl"} {
		c.Load(file)
		waitForMap(t, c)
		if c.Map != m {
			t.Error("the current game should continue")
		}
		if c.ControlPanel.SelectedHelperPanel.IsEmpty() {
			t.Error("the error should be shown")
		}
	}
}

func TestSaveQuitAndLoad(t *testing.T) {
	c := newTestGame(t)
	c.QuitGame()
	if c.Map != nil {
		t.Fatal("game should be closed")
	}
	if !c.Save("nothing.mdvl") {
		t.Error("there is nothing to save")
	}
	c.Load("latest_autosave.mdvl")
	waitForMap(t, c)
	if c.Map == nil {
		t.Error("game should be loaded")
	}
}

func TestQuitKeepsGameIfSavingFails(t *testing.T) {
	c := newTestGame(t)
	os.RemoveAll("saved")
	ioutil.WriteFile("saved", []byte("not a directory"), 0644)
	defer os.Remove("saved")
	c.QuitGame()
	if c.Map == nil {
		t.Error("unsaved game is lost")
	}
}

func TestMapTaskFailures(t *testing.T) {
	c := newTestController()
	for _, create := range []func() (*model.Map, error){
		func() (*model.Map, error) { return nil, errors.New("failed") },
		func() (*model.Map, error) { panic("failed") },
	} {
		c.startMapTask(create)
		waitForMap(t, c)
		if c.Map != nil {
			t.Error("unexpected map")
		}
	}
}

func TestOnlyOneMapTaskRuns(t *testing.T) {
	c := newTestController()
	block := make(chan bool)
	c.startMapTask(func() (*model.Map, error) { <-block; return nil, errors.New("first") })
	c.startMapTask(func() (*model.Map, error) { t.Error("second task started"); return nil, nil })
	close(block)
	waitForMap(t, c)
}

// This is the crash in the old crash.log: a chain with an artifact nobody produces.
func TestEconomicChainOfAllArtifacts(t *testing.T) {
	c := newTestController()
	menu := c.ControlPanel.dynamicPanel.(*MainMenu)
	menu.ShowPage(MenuPageHelp)
	s := menu.help
	s.page = SplashPageEconomics
	for _, name := range []string{
		"vegetable", "fruit", "bread", "meat", "log", "textile", "leather", "beer", "medicine", "tools",
		"cube", "brick", "board", "tile", "thatch", "paper", "sword", "shield",
	} {
		s.selectedA = artifacts.GetArtifact(name)
		if s.selectedA == nil {
			t.Fatalf("unknown artifact %s", name)
		}
		s.addEconomicsLabels(c.ControlPanel, s.ep)
	}
}

func TestControllersWithoutSupplier(t *testing.T) {
	c := newTestGame(t)
	rf := &renderer.RenderedField{F: c.Map.Fields[0][0]}
	c.ShowInfraController()
	infra := c.ClickHandler
	c.ShowBuildingControllerForType(building.BuildingTypeFarm)
	buildings := c.ClickHandler
	c.ActiveSupplier = nil
	for _, h := range []ClickHandler{infra, buildings} {
		if h == nil {
			t.Fatal("missing click handler")
		}
		h.GetActiveFields(c, rf)
		h.HandleClick(c, rf)
	}
}

func TestTraderPanelWithoutMarketplace(t *testing.T) {
	c := newTestGame(t)
	town := c.Map.Countries[0].Towns[0]
	b := town.Townhall.Household.Building
	town.DestroyBuilding(town.Marketplace.Building, c.Map)
	v := &vehicles.Vehicle{T: vehicles.TradingCart, Traveller: &navigation.Traveller{FX: b.X, FY: b.Y}}
	town.Townhall.CreateTrader(v, town.Townhall.Household.People[0])
	c.Refresh()
	TraderToControlPanel(c.ControlPanel, town.Townhall.Traders[0])
	c.Refresh()
	for i := range c.Map.Fields {
		for _, f := range c.Map.Fields[i] {
			if f.Building.GetBuilding() != nil {
				rf := &renderer.RenderedField{F: f}
				c.ClickHandler.GetActiveFields(c, rf)
				c.ClickHandler.HandleClick(c, rf)
			}
		}
	}
}

func TestMineUseTypeIcon(t *testing.T) {
	for ut := 0; ut < 256; ut++ {
		if MineUseTypeIcon(uint8(ut)) == "" {
			t.Errorf("no icon for %d", ut)
		}
	}
}

// openRandomPanel does the same as clicking on a building or on a menu button.
func openRandomPanel(r *rand.Rand, c *Controller) {
	town := c.Map.Countries[0].Towns[0]
	c.Reset()
	c.ActiveSupplier = town
	cp := c.ControlPanel
	switch r.Intn(14) {
	case 0:
		TownhallToControlPanel(cp, town.Townhall)
	case 1:
		if town.Marketplace != nil {
			MarketplaceToControlPanel(cp, town.Marketplace)
		}
	case 2:
		for _, h := range town.Farms {
			FarmToControlPanel(cp, h)
		}
	case 3:
		for _, h := range town.Workshops {
			WorkshopToControlPanel(cp, h)
		}
	case 4:
		for _, h := range town.Mines {
			MineToControlPanel(cp, h)
		}
	case 5:
		for _, h := range town.Factories {
			FactoryToControlPanel(cp, h)
		}
	case 6:
		for _, h := range town.Towers {
			TowerToControlPanel(cp, h)
		}
	case 7:
		// The map panel is not covered, it needs a graphics context
		c.ShowMenu()
	case 8:
		c.ShowDemolishController()
	case 9:
		c.ShowInfraController()
	case 10, 11:
		c.ShowBuildingControllerForType([]building.BuildingType{
			building.BuildingTypeFarm, building.BuildingTypeMine, building.BuildingTypeWorkshop, building.BuildingTypeFactory,
			building.BuildingTypeTower, building.BuildingTypeTownhall, building.BuildingTypeMarket}[r.Intn(7)])
	case 12:
		for _, trader := range town.Townhall.Traders {
			TraderToControlPanel(cp, trader)
		}
		for _, e := range town.Townhall.Expeditions {
			c.ActiveSupplier = e
			ExpeditionToControlPanel(cp, e)
		}
	case 13:
		var constructions []*building.Construction = town.Constructions
		for _, con := range constructions {
			ConstructionToControlPanel(cp, con)
		}
	}
}

// TestStressMonkey clicks randomly on the panels and on the map while the game is running.
func TestStressMonkey(t *testing.T) {
	if testing.Short() {
		t.Skip("stress test")
	}
	steps := 4000
	first := int64(1)
	if v, err := strconv.Atoi(os.Getenv("MEDVIL_STRESS_SEED")); err == nil {
		first = int64(v)
	}
	for seed := first; seed < first+3; seed++ {
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			r := rand.New(rand.NewSource(seed))
			c := newTestGame(t)
			for _, a := range artifacts.All {
				c.Map.Countries[0].Towns[0].Townhall.Household.Resources.Add(a, 1000)
			}
			keys := []glfw.Key{glfw.KeyQ, glfw.KeyE, glfw.KeyP, glfw.KeyW, glfw.KeyTab, glfw.KeyEscape, glfw.KeyEnter}
			for i := 0; i < steps; i++ {
				if i%10 == 0 {
					openRandomPanel(r, c)
				}
				c.X, c.Y = r.Float64()*ControlPanelSX, r.Float64()*ControlPanelSY
				c.ControlPanel.CaptureMove(c.X, c.Y)
				// The top panel is skipped, because it can open the map panel
				if c.ControlPanel.dynamicPanel != nil && !c.ControlPanel.IsMenuOpen() {
					c.ControlPanel.dynamicPanel.CaptureClick(c.X, c.Y)
				}
				// The menu is not clicked in every step, because starting and loading games is slow
				if c.ControlPanel.IsMenuOpen() && r.Intn(4) == 0 {
					c.X, c.Y = r.Float64()*float64(c.W), r.Float64()*float64(c.H)
					c.MouseButtonCallback(nil, glfw.MouseButton1, glfw.Press, 0)
				}
				if r.Intn(10) == 0 {
					press(c, keys[r.Intn(len(keys))])
				}
				if c.Map == nil {
					// The game was closed, continue it
					c.Load("latest_autosave.mdvl")
				}
				waitForMap(t, c)
				if c.Map == nil {
					t.Fatal("could not continue the game")
				}
				if c.ClickHandler != nil {
					b := c.Map.Countries[0].Towns[0].Townhall.Household.Building
					f := c.Map.GetField(uint16(int(b.X)+r.Intn(30)-15), uint16(int(b.Y)+r.Intn(30)-15))
					if r.Intn(5) == 0 {
						f = c.Map.Fields[r.Intn(int(c.Map.SX))][r.Intn(int(c.Map.SY))]
					}
					if f != nil {
						rf := &renderer.RenderedField{F: f}
						for _, af := range c.ClickHandler.GetActiveFields(c, rf) {
							if af == nil || af.Field() == nil {
								t.Fatalf("%T returned a nil field", c.ClickHandler)
							}
						}
						c.ClickHandler.HandleClick(c, rf)
					}
				}
				c.ControlPanel.GetHelperSuggestions()
				for j := 0; j < 5; j++ {
					c.Map.Calendar.Tick()
					c.Map.ElapseTime()
				}
				c.Refresh()
				c.RenderTick()
			}
		})
	}
}

// The buttons at the top need a map, clicking on them used to crash the main menu.
func TestTopButtonsAfterQuit(t *testing.T) {
	c := newTestGame(t)
	if len(c.ControlPanel.topPanel.Buttons) == 0 {
		t.Fatal("the game should have buttons")
	}
	buttons := append([]gui.Button{}, c.ControlPanel.topPanel.Buttons...)
	c.QuitGame()
	for _, b := range buttons {
		s, ok := b.(*gui.SimpleButton)
		if !ok {
			continue
		}
		c.X, c.Y = s.X+s.SX/2, s.Y+s.SY/2
		c.MouseButtonCallback(nil, glfw.MouseButton1, glfw.Press, 0)
	}
	if !c.ControlPanel.IsDynamicPanelType("MainMenu") {
		t.Error("the main menu should stay open")
	}
}

func TestFailedLoadReturnsToMainMenu(t *testing.T) {
	c := newTestController()
	c.ShowMenu()
	// This is what the load button does
	c.Load("missing.mdvl")
	CPActionCancel(c)
	waitForMap(t, c)
	if !c.ControlPanel.IsDynamicPanelType("MainMenu") {
		t.Error("the main menu should be open")
	}
	if c.ControlPanel.SelectedHelperPanel.IsEmpty() {
		t.Error("the error should be shown")
	}
}

func TestCameraGlidesToWholeTiles(t *testing.T) {
	for perspective := uint8(0); perspective < 4; perspective++ {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, -1}} {
			jump := &Controller{CenterX: 50, CenterY: 50, Perspective: perspective}
			jump.MoveCenter(d[0], d[1])

			c := &Controller{CenterX: 50, CenterY: 50, Perspective: perspective}
			c.MoveCamera(1)
			if c.CenterX != 50 || c.CenterY != 50 || c.Scrolling() {
				t.Fatal("the camera should not move without a key")
			}
			c.DX, c.DY = d[0], d[1]
			c.MoveCamera(0.4)
			if x, y := c.CameraOffset(); c.CenterX != 50 || c.CenterY != 50 || x != float64(d[0])*0.4 || y != float64(d[1])*0.4 {
				t.Errorf("wrong position after 0.4 tile: %d %d %v %v", c.CenterX, c.CenterY, x, y)
			}
			// The key is released, the camera finishes the tile
			c.DX, c.DY = 0, 0
			for i := 0; i < 5; i++ {
				c.MoveCamera(0.4)
			}
			x, y := c.CameraOffset()
			if c.CenterX != jump.CenterX || c.CenterY != jump.CenterY || x != 0 || y != 0 || c.Scrolling() {
				t.Errorf("the camera should stop at %d %d: %d %d %v %v", jump.CenterX, jump.CenterY, c.CenterX, c.CenterY, x, y)
			}
		}
	}
}

// clickMenu clicks on a button of the main menu given by its text or icon.
func clickMenu(t *testing.T, c *Controller, name string) {
	t.Helper()
	m := c.ControlPanel.dynamicPanel.(*MainMenu)
	panels := []*gui.Panel{m.menu, m.pageP}
	if m.help != nil {
		panels = append(panels, m.help.p)
	}
	for _, p := range panels {
		if p == nil {
			continue
		}
		for _, b := range p.Buttons {
			var g gui.ButtonGUI
			switch b := b.(type) {
			case *gui.MenuButton:
				g = b.ButtonGUI
				g.Icon = b.Text()
			case *gui.SimpleButton:
				g = b.ButtonGUI
			}
			if g.Icon == name {
				c.X, c.Y = g.X+g.SX/2, g.Y+g.SY/2
				c.MouseButtonCallback(nil, glfw.MouseButton1, glfw.Press, 0)
				return
			}
		}
	}
	t.Fatalf("no button %s", name)
}

func TestMainMenuFitsInWindow(t *testing.T) {
	for _, size := range [][2]int{{800, 600}, {1100, 650}, {1280, 720}, {1920, 1080}, {2560, 1440}, {3024, 1694}, {1000, 1600}} {
		for i := 0; i < 6; i++ {
			iconSize, inGame := uint8(i%3)+SizeSmall, i >= 3
			c := newTestController()
			c.W, c.H = size[0], size[1]
			c.ControlPanel.SetDims(iconSize)
			if inGame {
				c.Map = &model.Map{}
			}
			c.ShowMenu()
			m := c.ControlPanel.dynamicPanel.(*MainMenu)
			if inGame {
				side := math.Min(ControlPanelSX, float64(c.W)*0.35)
				if m.menu.X < 0 || m.menu.X+m.menu.SX > side || m.menu.Y < firstRowTop()+LargeIconS || m.menu.Y+m.menu.SY > float64(c.H)*0.96 {
					t.Errorf("the buttons are outside of the control panel in %v: %v %v %v %v", size, m.menu.X, m.menu.Y, m.menu.SX, m.menu.SY)
				}
				if m.pagePanel().X < side {
					t.Errorf("the page covers the control panel in %v", size)
				}
			}
			for page := MenuPageNone; page <= MenuPageConfirm; page++ {
				if page != MenuPageNone {
					m.ShowPage(page)
				}
				panels := []*gui.Panel{m.menu, m.pageP}
				if m.help != nil {
					panels = append(panels, m.help.p)
				}
				for _, p := range panels {
					if p == nil {
						continue
					}
					if p.X < 0 || p.Y < 0 || p.X+p.SX > float64(c.W) || p.Y+p.SY > float64(c.H) {
						t.Errorf("page %d is outside of the window %v: %v %v %v %v", page, size, p.X, p.Y, p.SX, p.SY)
					}
					if m.help != nil && p == m.help.p {
						for _, text := range []*gui.Panel{m.help.gp, m.help.cp} {
							last := text.Labels[len(text.Labels)-1].(*gui.MenuLabel)
							if last.Y+last.FontSize > p.Y+p.SY {
								t.Errorf("the help does not fit in %v", size)
							}
						}
					}
					for _, b := range p.Buttons {
						if mb, ok := b.(*gui.MenuButton); ok && (mb.X < p.X || mb.X+mb.SX > p.X+p.SX || mb.Y < p.Y || mb.Y+mb.SY > p.Y+p.SY) {
							t.Errorf("%s is outside of page %d in %v", mb.Text(), page, size)
						}
					}
				}
			}
		}
	}
}

// Pages should not jump around while switching between them.
func TestMainMenuPagesAreAligned(t *testing.T) {
	c := newTestController()
	m := c.ControlPanel.dynamicPanel.(*MainMenu)
	left := m.pagePanel().X + m.u*menuPageMargin
	for page := MenuPageNewGame; page <= MenuPageConfirm; page++ {
		m.ShowPage(page)
		p := m.pageP
		if p == nil {
			p = m.help.p
		}
		if e := m.pagePanel(); p.X != e.X || p.Y != e.Y || p.SX != e.SX || p.SY != e.SY {
			t.Errorf("page %d is in a different place", page)
		}
	}
	m.ShowPage(MenuPageHelp)
	top := m.help.gp.Labels[0].(*gui.MenuLabel).Y
	for i, p := range []*gui.Panel{m.help.gp, m.help.cp, m.help.ep} {
		if l := p.Labels[0].(*gui.MenuLabel); l.X != left || l.Y != top || l.FontSize != m.u {
			t.Errorf("the text of help page %d is at %v %v instead of %v %v", i, l.X, l.Y, left, top)
		}
	}
}

func TestMainMenuNewGame(t *testing.T) {
	c := newTestController()
	clickMenu(t, c, "New Game")
	// The first row is the size of the map
	clickMenu(t, c, "plus")
	clickMenu(t, c, "Start Game")
	if !c.Loading() {
		t.Fatal("the map should be generated")
	}
	page := c.ControlPanel.dynamicPanel.(*MainMenu).page
	clickMenu(t, c, "Settings")
	if c.ControlPanel.dynamicPanel.(*MainMenu).page != page {
		t.Error("the menu should not react while loading")
	}
	waitForMap(t, c)
	if c.Map == nil || c.Map.SX != 150 || c.ControlPanel.dynamicPanel != nil {
		t.Error("the game should start with a map of 150 fields")
	}
}

func TestMainMenuLoad(t *testing.T) {
	os.RemoveAll("saved")
	defer os.RemoveAll("saved")
	c := newTestController()
	clickMenu(t, c, "Continue")
	if c.Loading() {
		t.Error("there is nothing to continue")
	}
	clickMenu(t, c, "Load Game")

	os.Mkdir("saved", 0755)
	now := time.Now()
	for i := 0; i < 20; i++ {
		name := filepath.Join("saved", fmt.Sprintf("game%d.mdvl", i))
		ioutil.WriteFile(name, []byte("{}"), 0644)
		os.Chtimes(name, now, now.Add(-time.Duration(i)*time.Hour))
	}
	ioutil.WriteFile(filepath.Join("saved", "example a.mdvl"), []byte("{}"), 0644)
	games := SavedGames()
	if len(games) != 21 || games[0].File != "game0.mdvl" || games[19].File != "game19.mdvl" || !games[20].Example {
		t.Errorf("wrong order: %v", games)
	}
	c.ShowMenu()
	clickMenu(t, c, "Load Game")
	clickMenu(t, c, "Next")
	clickMenu(t, c, "Next")
	clickMenu(t, c, "example a")
	if !c.Loading() {
		t.Error("the game should be loading")
	}
	waitForMap(t, c)
}

func TestMainMenuSettings(t *testing.T) {
	defer os.Remove("settings.json")
	c := newTestController()
	clickMenu(t, c, "Settings")
	clickMenu(t, c, "Off")
	if !c.ViewSettings.ShowHouseIcons || !LoadSettings().ShowHouseIcons {
		t.Error("the setting should be on and saved")
	}
	c.KeyboardCallback(nil, glfw.KeyEscape, 0, glfw.Release, 0)
	if c.ControlPanel.dynamicPanel.(*MainMenu).page != MenuPageNone {
		t.Error("escape should close the page")
	}
}

func TestMenuDuringGame(t *testing.T) {
	os.RemoveAll("saved")
	os.Mkdir("saved", 0755)
	defer os.RemoveAll("saved")
	c := newTestGame(t)
	m := c.Map
	exists := func(file string) bool {
		_, err := os.Stat(filepath.Join("saved", file))
		return err == nil
	}

	// Escape opens and closes the menu, and the game stays paused if it was
	c.Paused = true
	c.DX = 1
	press(c, glfw.KeyEscape)
	if !c.ControlPanel.IsMenuOpen() || c.DX != 0 {
		t.Fatal("the menu should be open and the map should not scroll")
	}
	press(c, glfw.KeyEscape)
	if c.ControlPanel.IsMenuOpen() || !c.Paused || c.Map != m {
		t.Fatal("the game should be paused")
	}

	// Save, then overwrite
	for _, button := range []string{"Save", "Overwrite"} {
		press(c, glfw.KeyEscape)
		clickMenu(t, c, "Save Game")
		clickMenu(t, c, "Save")
		if !c.ControlPanel.IsMenuOpen() {
			t.Fatal("the name is missing")
		}
		if button == "Overwrite" {
			clickMenu(t, c, "ab 1")
		} else {
			for _, key := range []glfw.Key{glfw.KeyA, glfw.KeyB, glfw.KeyC, glfw.KeyBackspace, glfw.KeySpace, glfw.Key1} {
				press(c, key)
			}
		}
		clickMenu(t, c, button)
		if c.ControlPanel.IsMenuOpen() || !exists("ab 1.mdvl") {
			t.Fatal("the game should be saved and continue")
		}
	}

	// Loading and starting a new game have to be confirmed
	for _, answer := range []string{"No", "Yes"} {
		press(c, glfw.KeyEscape)
		clickMenu(t, c, "Load Game")
		clickMenu(t, c, "ab 1")
		if c.Loading() {
			t.Fatal("loading should be confirmed")
		}
		clickMenu(t, c, answer)
		if c.Loading() != (answer == "Yes") {
			t.Errorf("loading after %s: %v", answer, c.Loading())
		}
		waitForMap(t, c)
		if (c.Map != m) != (answer == "Yes") {
			t.Errorf("wrong map after %s", answer)
		}
		if answer == "No" {
			press(c, glfw.KeyEscape)
		}
	}

	press(c, glfw.KeyEscape)
	clickMenu(t, c, "Main Menu")
	if c.Map != nil || !exists(autosaveFile) || !c.ControlPanel.IsMenuOpen() {
		t.Error("the game should be saved and closed")
	}
}

func TestMenuBlocksGame(t *testing.T) {
	c := newTestGame(t)
	c.ShowMenu()
	for _, b := range c.ControlPanel.topPanel.Buttons {
		if s, ok := b.(*gui.SimpleButton); ok {
			c.X, c.Y = s.X+s.SX/2, s.Y+s.SY/2
			c.MouseButtonCallback(nil, glfw.MouseButton1, glfw.Press, 0)
			if !c.ControlPanel.IsMenuOpen() {
				t.Fatalf("%s works behind the menu", s.Icon)
			}
		}
	}
}

func TestQuitSavesGame(t *testing.T) {
	os.RemoveAll("saved")
	os.Mkdir("saved", 0755)
	defer os.RemoveAll("saved")
	c := newTestGame(t)
	press(c, glfw.KeyEscape)
	clickMenu(t, c, "Quit")
	if _, err := os.Stat(filepath.Join("saved", autosaveFile)); err != nil {
		t.Error(err)
	}
}

// Opening the panel of a workshop used to crash the game without a marketplace.
func TestWorkshopPanelWithoutMarketplace(t *testing.T) {
	c := newTestGame(t)
	town := c.Map.Countries[0].Towns[0]
	w := &social.Workshop{Household: &social.Household{Town: town, Building: town.Townhall.Household.Building, Resources: &artifacts.Resources{}}}
	w.Household.Resources.Init(100)
	town.DestroyBuilding(town.Marketplace.Building, c.Map)
	for _, m := range economy.AllManufacture {
		w.Manufacture = m
		WorkshopToControlPanel(c.ControlPanel, w)
		c.Refresh()
	}
}
