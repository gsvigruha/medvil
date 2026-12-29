package screentest

import (
	"bytes"
	"github.com/go-gl/glfw/v3.3/glfw"
	"math"
	"medvil/controller"
	"medvil/model"
	"medvil/model/building"
	"medvil/model/social"
	"medvil/renderer"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const exampleVillage = "example small village.mdvl"

// TestScreen plays a game. The steps build on each other, so it stops at the
// first one that fails.
func TestScreen(t *testing.T) {
	steps := []struct {
		name string
		f    func(t *testing.T)
	}{
		{"MainMenu", testMainMenu},
		{"NewGame", testNewGame},
		{"Panels", testPanels},
		{"Map", testMap},
		{"Keyboard", testKeyboard},
		{"SelectTownhallAndField", testSelect},
		{"Build", testBuild},
		{"Play", testPlay},
		{"SaveQuitLoad", testSaveQuitLoad},
		{"LoadLatestWithKey", testLoadLatest},
		{"ExampleVillage", testExampleVillage},
		{"ScreenSizes", testScreenSizes},
		{"Resize", testResize},
		{"QuitMedville", testQuit},
	}
	for _, step := range steps {
		if !t.Run(step.name, step.f) {
			return
		}
	}
}

func testMainMenu(t *testing.T) {
	frames(t, settleFrames)
	last := checkScreen(t, "menu")
	for _, button := range []string{"New Game", "Load Game", "Settings", "How to Play", "Controls", "Economy", "artifacts/tools"} {
		clickButton(t, dynamicPanel, button)
		img := checkScreen(t, "menu_"+strings.ReplaceAll(filepath.Base(button), " ", "_"))
		if bytes.Equal(last.Pix, img.Pix) {
			t.Errorf("%s did not change the screen", button)
		}
		last = img
	}
	press(t, glfw.KeyEscape)
	checkScreen(t, "menu_closed")

	// The open page follows the size of the window
	wnd := game.Window.GetGLFWWindow()
	w, h := 0, 0
	onMain(t, func(*controller.Controller) { w, h = wnd.GetSize() })
	clickButton(t, dynamicPanel, "How to Play")
	for _, size := range [][2]int{{640, 360}, {w, h}} {
		onMain(t, func(*controller.Controller) { wnd.SetSize(size[0], size[1]) })
		waitFor(t, "the window is resized", func(c *controller.Controller) bool {
			gw, gh := wnd.GetSize()
			fbw, fbh := game.Window.FramebufferSize()
			return gw == size[0] && gh == size[1] && c.W == fbw && c.H == fbh
		})
		checkScreen(t, "menu_resized")
	}
	press(t, glfw.KeyEscape)
}

func testNewGame(t *testing.T) {
	clickButton(t, dynamicPanel, "New Game")
	clickButton(t, dynamicPanel, "Start Game")
	screenshot(t, "loading")
	waitFor(t, "new game", func(c *controller.Controller) bool { return c.Map != nil })
	checkScreen(t, "new_game")

	// There is no history yet for the charts
	onMain(t, func(c *controller.Controller) { c.Map.Countries[0].History.Elements = nil })
	clickButton(t, topPanel, "map")
	checkScreen(t, "new_game_map")
	clickButton(t, topPanel, "cancel")

	s := saveState(t)
	s.expect("width", s.num(s.root(), "SX"), 100)
	s.expect("columns", len(s.list(s.root(), "Fields")), 100)
	s.expect("rows", len(s.list(s.root(), "Fields", 0)), 100)
	s.expect("country type", s.num(s.root(), "Countries", 0, "T"), int(social.CountryTypePlayer))
	s.expect("towns", len(s.list(s.root(), "Countries", 0, "Towns")), 1)
	for _, list := range []string{"Farms", "Workshops", "Mines", "Constructions"} {
		s.expect(list, len(s.list(s.town(), list)), 0)
	}
	if len(s.list(s.town(), "Townhall", "Household", "People")) == 0 {
		t.Error("nobody lives in the townhall")
	}
	townhall := s.get(s.town(), "Townhall", "Household", "Building")
	s.expect("building type", s.num(townhall, "Plan", "BuildingType"), int(building.BuildingTypeTownhall))
}

func testPanels(t *testing.T) {
	for _, panel := range []struct{ icon, typeName string }{
		{"house", "BuildingsController"},
		{"infra", "InfraController"},
		{"demolish", "DemolishController"},
		{"map", "MapController"},
	} {
		clickButton(t, topPanel, panel.icon)
		check(t, panel.typeName+" is open", func(c *controller.Controller) bool {
			return c.ControlPanel.IsDynamicPanelType(panel.typeName)
		})
		checkScreen(t, "panel_"+panel.icon)
	}
	clickButton(t, topPanel, "cancel")
	check(t, "no panel is open", func(c *controller.Controller) bool { return panels(c, dynamicPanel) == nil })

	clickButton(t, topPanel, "library")
	checkScreen(t, "game_menu")
	for _, page := range []string{"Save Game", "Load Game", "Settings"} {
		clickButton(t, dynamicPanel, page)
		checkScreen(t, "game_menu_"+strings.ReplaceAll(page, " ", "_"))
	}
	var days uint32
	onMain(t, func(c *controller.Controller) { days = c.Map.Calendar.DaysElapsed() })
	frames(t, 100)
	check(t, "the menu stops the game", func(c *controller.Controller) bool { return c.Map.Calendar.DaysElapsed() == days })
	clickButton(t, dynamicPanel, "Resume")
	check(t, "the menu is closed", func(c *controller.Controller) bool { return panels(c, dynamicPanel) == nil })
}

// testMap moves the camera to the corner of the map and back to the town.
func testMap(t *testing.T) {
	clickButton(t, topPanel, "map")
	var left, top, fieldSize float64
	var townX, townY int
	onMain(t, func(c *controller.Controller) {
		left, top, fieldSize = controller.MapArea(c.Map)
		townX, townY = c.CenterX, c.CenterY
	})
	for _, target := range [][2]int{{5, 5}, {townX, townY}} {
		click(t, left+(float64(target[0])+0.5)*fieldSize, top+(float64(target[1])+0.5)*fieldSize)
		check(t, "the camera is moved", func(c *controller.Controller) bool {
			return c.CenterX == target[0] && c.CenterY == target[1]
		})
		checkScreen(t, "map_clicked")
	}
	clickButton(t, topPanel, "cancel")
}

func testKeyboard(t *testing.T) {
	press(t, glfw.KeyP)
	check(t, "the game is paused", func(c *controller.Controller) bool { return c.Paused })
	before := checkScreen(t, "rotation")
	for i := 1; i <= 4; i++ {
		press(t, glfw.KeyQ)
		check(t, "the map is rotated", func(c *controller.Controller) bool { return int(c.Perspective) == i%4 })
		if i < 4 && bytes.Equal(before.Pix, checkScreen(t, "rotation").Pix) {
			t.Error("the map looks the same after rotating it")
		}
	}
	var x, y int
	onMain(t, func(c *controller.Controller) { x, y = c.CenterX, c.CenterY })
	hold(t, glfw.KeyRight, 3)
	check(t, "the camera is moved", func(c *controller.Controller) bool { return c.CenterX != x || c.CenterY != y })
	hold(t, glfw.KeyLeft, 3)
	press(t, glfw.KeyP)
	check(t, "the game continues", func(c *controller.Controller) bool { return !c.Paused })
	for _, speed := range []int{5, 20, 1} {
		press(t, glfw.KeyTab)
		check(t, "the speed changes", func(c *controller.Controller) bool { return c.TimeSpeed == speed })
	}
	onMain(t, func(c *controller.Controller) { c.CenterX, c.CenterY = x, y })
	frames(t, settleFrames)
}

// scanWorld goes through points of the window outside the control panel, starting
// from the center, until f returns true.
func scanWorld(c *controller.Controller, f func(x, y float64) bool) bool {
	type point struct{ x, y, d float64 }
	var points []point
	cx, cy := (float64(c.W)+controller.ControlPanelSX)/2, float64(c.H)/2
	for y := 5.0; y < float64(c.H)-5; y += 5 {
		for x := controller.ControlPanelSX + 5; x < float64(c.W)-5; x += 5 {
			points = append(points, point{x, y, math.Hypot(x-cx, y-cy)})
		}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].d < points[j].d })
	for _, p := range points {
		if f(p.x, p.y) {
			return true
		}
	}
	return false
}

func buildingAt(c *controller.Controller, x, y float64) *building.Building {
	var b *building.Building
	for _, part := range c.RenderedBuildingParts {
		if part.Contains(x, y) {
			b = part.GetBuilding()
		}
	}
	return b
}

// clickBuilding clicks on a visible building.
func clickBuilding(t *testing.T, b *building.Building) bool {
	t.Helper()
	var x, y float64
	var found bool
	onMain(t, func(c *controller.Controller) {
		found = scanWorld(c, func(px, py float64) bool {
			x, y = px, py
			return buildingAt(c, px, py) == b
		})
	})
	if found {
		click(t, x, y)
	}
	return found
}

// clickField clicks on the first visible field accepted by f, and returns
// its coordinates.
func clickField(t *testing.T, f func(c *controller.Controller, rf *renderer.RenderedField) bool) (fx, fy int) {
	t.Helper()
	var x, y float64
	var found bool
	onMain(t, func(c *controller.Controller) {
		found = scanWorld(c, func(px, py float64) bool {
			x, y = px, py
			if buildingAt(c, px, py) != nil {
				return false
			}
			for _, rt := range c.RenderedTravellers {
				if rt.Contains(px, py) {
					return false
				}
			}
			// The game picks the first one too
			for _, rf := range c.RenderedFields {
				if rf.Contains(px, py) {
					fx, fy = int(rf.F.X), int(rf.F.Y)
					return f(c, rf)
				}
			}
			return false
		})
	})
	if !found {
		screenshot(t, "failed")
		t.Fatal("there is no suitable field on the screen")
	}
	click(t, x, y)
	return fx, fy
}

func pause(t *testing.T, paused bool) {
	t.Helper()
	// People and icons do not move while the game is paused
	onMain(t, func(c *controller.Controller) { c.Paused = paused })
	frames(t, 2)
}

func town(c *controller.Controller) *social.Town {
	return c.Map.Countries[0].Towns[0]
}

func testSelect(t *testing.T) {
	pause(t, true)
	var townhall *building.Building
	onMain(t, func(c *controller.Controller) { townhall = town(c).Townhall.Household.Building })
	if !clickBuilding(t, townhall) {
		t.Fatal("the townhall is not on the screen")
	}
	check(t, "the townhall is selected", func(c *controller.Controller) bool {
		return c.SelectedTownhall == town(c).Townhall && panels(c, dynamicPanel) != nil
	})
	checkScreen(t, "townhall")
	clickButton(t, topPanel, "cancel")
	clickField(t, func(*controller.Controller, *renderer.RenderedField) bool { return true })
	check(t, "a field is selected", func(c *controller.Controller) bool {
		return c.SelectedField != nil && c.SelectedTownhall == nil
	})
	checkScreen(t, "field")
	clickButton(t, topPanel, "cancel")
	pause(t, false)
}

func testBuild(t *testing.T) {
	pause(t, true)
	before := saveState(t)
	var constructions int
	count := func(c *controller.Controller) int { return len(town(c).Constructions) }
	onMain(t, func(c *controller.Controller) { constructions = count(c) })

	clickButton(t, topPanel, "house")
	clickButton(t, dynamicPanel, "farm")
	clickButton(t, dynamicPanel, "blueprint")
	checkScreen(t, "farm_plan")
	farmX, farmY := clickField(t, func(c *controller.Controller, rf *renderer.RenderedField) bool {
		bc := c.ClickHandler.(*controller.BuildingsController)
		fields, ok := c.Map.GetBuildingBaseFields(rf.F.X, rf.F.Y, bc.Plan, building.DirectionNone)
		return ok && len(fields) > 0 && town(c).FieldWithinDistance(rf.F)
	})
	check(t, "the farm is under construction", func(c *controller.Controller) bool {
		cs := town(c).Constructions
		return count(c) == constructions+1 && cs[len(cs)-1].T == building.BuildingTypeFarm
	})
	checkScreen(t, "farm_placed")

	clickButton(t, topPanel, "infra")
	clickButton(t, dynamicPanel, "infra/dirt_road")
	roadX, roadY := clickField(t, func(c *controller.Controller, rf *renderer.RenderedField) bool {
		return len(c.ClickHandler.GetActiveFields(c, rf)) > 0
	})
	check(t, "the road is under construction", func(c *controller.Controller) bool {
		cs := town(c).Constructions
		return count(c) == constructions+2 && cs[len(cs)-1].T == building.BuildingTypeRoad
	})
	checkScreen(t, "road_placed")
	clickButton(t, topPanel, "cancel")

	s := saveState(t)
	cs := s.list(s.town(), "Constructions")
	if len(cs) != 2 {
		t.Fatalf("saved constructions: got %d, want 2", len(cs))
	}
	farm, road := cs[0], cs[1]
	s.expect("farm type", s.num(farm, "T"), int(building.BuildingTypeFarm))
	s.expect("farm plan", s.num(farm, "Building", "Plan", "BuildingType"), int(building.BuildingTypeFarm))
	s.expect("farm position", []int{s.num(farm, "Building", "X"), s.num(farm, "Building", "Y")}, []int{farmX, farmY})
	s.expect("farm progress", s.num(farm, "Progress"), 0)
	if s.num(farm, "MaxProgress") == 0 || len(s.list(farm, "Cost")) == 0 {
		t.Error("the farm should cost work and materials")
	}
	s.expect("road type", s.num(road, "T"), int(building.BuildingTypeRoad))
	s.expect("road position", []int{s.num(road, "X"), s.num(road, "Y")}, []int{roadX, roadY})
	s.expect("road on the field", s.get(s.field(roadX, roadY), "Road", "T"), "dirt_road")
	s.expect("road construction", s.get(s.field(roadX, roadY), "Road", "Construction"), "true")
	s.expect("road before", before.get(before.field(roadX, roadY), "Road"), nil)
	s.expect("farms", len(s.list(s.town(), "Farms")), 0)
	s.expect("day while paused", s.days(), before.days())
	s.expect("money while paused", s.num(s.town(), "Townhall", "Household", "Money"), before.num(before.town(), "Townhall", "Household", "Money"))
	pause(t, false)
}

func testPlay(t *testing.T) {
	days := func(c *controller.Controller) uint32 { return c.Map.Calendar.DaysElapsed() }
	before := saveState(t)
	var start uint32
	onMain(t, func(c *controller.Controller) { start = days(c); c.TimeSpeed = 20 })
	frames(t, 200)
	check(t, "time passes", func(c *controller.Controller) bool { return days(c) > start+100 })
	onMain(t, func(c *controller.Controller) { c.TimeSpeed = 1 })
	checkScreen(t, "played")

	pause(t, true)
	s := saveState(t)
	if s.days() <= before.days()+100 {
		t.Errorf("saved days: %d after %d", s.days(), before.days())
	}
	// The farm and the road are either finished or being built
	finished := len(s.list(s.town(), "Farms")) + len(s.list(s.town(), "Roads")) - len(before.list(before.town(), "Roads"))
	s.expect("finished and planned constructions", finished+len(s.list(s.town(), "Constructions")), 2)
	t.Logf("%d of 2 constructions are finished", finished)
	if finished == 0 {
		t.Error("nothing was built")
	}
	pause(t, false)
}

func saveAs(t *testing.T, name string) {
	t.Helper()
	clickButton(t, topPanel, "library")
	clickButton(t, dynamicPanel, "Save Game")
	for _, r := range name {
		press(t, glfw.Key(r-'a')+glfw.KeyA)
	}
	checkScreen(t, "save")
	clickButton(t, dynamicPanel, "Save")
	if _, err := os.Stat(filepath.Join("saved", name+".mdvl")); err != nil {
		t.Fatal(err)
	}
}

func testSaveQuitLoad(t *testing.T) {
	pause(t, true)
	var constructions int
	var days uint32
	onMain(t, func(c *controller.Controller) {
		constructions, days = len(town(c).Constructions), c.Map.Calendar.DaysElapsed()
	})
	before := saveState(t)
	saveAs(t, "screentest")
	saved := readSavedGame(t, "saved/screentest.mdvl")
	if d := diff(before, saved); d != "" {
		t.Errorf("the game changed while saving it: %s", d)
	}

	press(t, glfw.KeyEscape)
	press(t, glfw.KeyEscape)
	check(t, "the game continues", func(c *controller.Controller) bool { return c.Map != nil && panels(c, dynamicPanel) == nil })
	press(t, glfw.KeyEscape)
	// The menu stops the game
	before = saveState(t)
	clickButton(t, dynamicPanel, "Main Menu")
	check(t, "the game is closed", func(c *controller.Controller) bool { return c.Map == nil && panels(c, dynamicPanel) != nil })
	if d := diff(before, readSavedGame(t, "saved/latest_autosave.mdvl")); d != "" {
		t.Errorf("the autosave is different from the game: %s", d)
	}
	check(t, "the buttons of the game are gone", func(c *controller.Controller) bool {
		return len(panels(c, topPanel)[0].Buttons) == 0
	})
	checkScreen(t, "menu_after_quit")

	onMain(t, func(c *controller.Controller) { c.Paused = true })
	clickButton(t, dynamicPanel, "Load Game")
	checkScreen(t, "menu_load")
	clickButton(t, dynamicPanel, "screentest")
	waitFor(t, "the saved game is loaded", func(c *controller.Controller) bool { return c.Map != nil })
	check(t, "the saved game is loaded", func(c *controller.Controller) bool {
		return len(town(c).Constructions) == constructions && c.Map.Calendar.DaysElapsed() == days
	})
	if d := diff(saved, saveState(t)); d != "" {
		t.Errorf("the loaded game is different from the saved one: %s", d)
	}
	checkScreen(t, "loaded")
	pause(t, false)
}

// loadGame loads a saved game using the menu of the current game.
func loadGame(t *testing.T, name string) {
	t.Helper()
	var old *model.Map
	onMain(t, func(c *controller.Controller) { old = c.Map })
	clickButton(t, topPanel, "library")
	clickButton(t, dynamicPanel, "Load Game")
	clickButton(t, dynamicPanel, name)
	checkScreen(t, "confirm_load")
	clickButton(t, dynamicPanel, "Yes")
	waitFor(t, name+" is loaded", func(c *controller.Controller) bool { return c.Map != nil && c.Map != old })
}

func testLoadLatest(t *testing.T) {
	var old *model.Map
	onMain(t, func(c *controller.Controller) { old = c.Map })
	press(t, glfw.KeyL)
	waitFor(t, "the latest game is loaded", func(c *controller.Controller) bool { return c.Map != old })
	checkScreen(t, "latest_loaded")
}

// testExampleVillage opens the panel of every kind of building.
func testExampleVillage(t *testing.T) {
	loadGame(t, strings.TrimSuffix(exampleVillage, ".mdvl"))
	pause(t, true)
	checkScreen(t, "example_village")
	example, s := readSavedGame(t, filepath.Join("saved", exampleVillage)), saveState(t)
	for _, list := range []string{"Farms", "Workshops", "Mines", "Roads", "Constructions"} {
		s.expect(list, len(s.list(s.town(), list)), len(example.list(example.town(), list)))
	}

	type target struct {
		name     string
		b        *building.Building
		selected func(c *controller.Controller) bool
	}
	var targets []target
	onMain(t, func(c *controller.Controller) {
		tw := town(c)
		targets = append(targets, target{"townhall", tw.Townhall.Household.Building,
			func(c *controller.Controller) bool { return c.SelectedTownhall != nil }})
		targets = append(targets, target{"market", tw.Marketplace.Building,
			func(c *controller.Controller) bool { return c.SelectedMarketplace != nil }})
		for _, h := range tw.Farms {
			targets = append(targets, target{"farm", h.Household.Building,
				func(c *controller.Controller) bool { return c.SelectedFarm != nil }})
		}
		for _, h := range tw.Workshops {
			targets = append(targets, target{"workshop", h.Household.Building,
				func(c *controller.Controller) bool { return c.SelectedWorkshop != nil }})
		}
	})
	opened := make(map[string]bool)
	for _, target := range targets {
		if opened[target.name] {
			continue
		}
		onMain(t, func(c *controller.Controller) { c.CenterX, c.CenterY = int(target.b.X), int(target.b.Y) })
		frames(t, 2)
		if !clickBuilding(t, target.b) {
			// Hidden behind others, try the next one
			continue
		}
		opened[target.name] = true
		check(t, target.name+" is selected", target.selected)
		check(t, "the panel is open", func(c *controller.Controller) bool { return panels(c, dynamicPanel) != nil })
		checkScreen(t, "village_"+target.name)
		clickButton(t, topPanel, "cancel")
	}
	for _, name := range []string{"townhall", "market", "farm", "workshop"} {
		if !opened[name] {
			t.Errorf("%s was not found", name)
		}
	}
	pause(t, false)
	frames(t, 50)
}

func testResize(t *testing.T) {
	var w, h int
	onMain(t, func(c *controller.Controller) {
		w, h = c.W, c.H
		game.Window.GetGLFWWindow().SetSize(1100, 650)
	})
	waitFor(t, "the window is smaller", func(c *controller.Controller) bool {
		fbw, fbh := game.Window.FramebufferSize()
		return c.W < w && c.H < h && c.W == fbw && c.H == fbh
	})
	clickButton(t, topPanel, "infra")
	checkScreen(t, "resized")
	clickButton(t, topPanel, "cancel")
}

func testQuit(t *testing.T) {
	clickButton(t, topPanel, "library")
	var x, y float64
	onMain(t, func(c *controller.Controller) {
		for _, b := range panels(c, dynamicPanel)[0].Buttons {
			if icon, bx, by := buttonPos(b); icon == "Quit" {
				x, y = bx, by
			}
		}
		moveTo(c, x, y)
	})
	onMain(t, func(c *controller.Controller) {
		c.MouseButtonCallback(game.Window.GetGLFWWindow(), glfw.MouseButton1, glfw.Press, 0)
	})
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Error("the window is still open")
	}
}
