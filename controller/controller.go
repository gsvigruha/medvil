package controller

import (
	"encoding/json"
	"fmt"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/tfriedel6/canvas/backend/goglbackend"
	"io/ioutil"
	"log"
	"medvil/maps"
	"medvil/model"
	"medvil/model/building"
	"medvil/model/navigation"
	"medvil/model/social"
	"medvil/renderer"
	"medvil/view/gui"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
)

const PerspectiveNE uint8 = 0
const PerspectiveSE uint8 = 1
const PerspectiveSW uint8 = 2
const PerspectiveNW uint8 = 3

const MaxRenderCnt = 6

type Window interface {
	GetGLFWWindow() *glfw.Window
	Close()
	SetController(*Controller)
}

type ClickHandler interface {
	HandleClick(c *Controller, rf *renderer.RenderedField) bool
	GetActiveFields(c *Controller, rf *renderer.RenderedField) []navigation.FieldWithContext
}

type KeyHandler interface {
	CaptureKey(key glfw.Key)
}

const SizeAuto uint8 = 0
const SizeSmall uint8 = 1
const SizeMedium uint8 = 2
const SizeLarge uint8 = 3

const ResolutionHD uint8 = 0
const ResolutionFHD uint8 = 1
const ResolutionQHD uint8 = 2

func ResolutionStr(r uint8) string {
	if r == ResolutionHD {
		return "HD"
	} else if r == ResolutionFHD {
		return "FHD"
	} else if r == ResolutionQHD {
		return "QHD"
	}
	return ""
}

type ViewSettings struct {
	ShowHouseIcons      bool
	ShowAllocatedFields bool
	ShowLabels          bool
	ShowSuggestions     bool
	Size                uint8
	Resolution          uint8
	FullScreen          bool
}

type Controller struct {
	X                         float64
	Y                         float64
	Window                    Window
	DX                        int
	DY                        int
	W                         int
	H                         int
	CenterX                   int
	CenterY                   int
	Perspective               uint8
	ViewSettings              ViewSettings
	Map                       *model.Map
	MapLock                   sync.Mutex
	RenderedFields            []*renderer.RenderedField
	RenderedBuildingParts     []renderer.RenderedBuildingPart
	RenderedTravellers        []*renderer.RenderedTraveller
	TempRenderedFields        []*renderer.RenderedField
	TempRenderedBuildingParts []renderer.RenderedBuildingPart
	TempRenderedTravellers    []*renderer.RenderedTraveller
	SelectedField             *navigation.Field
	ActiveSupplier            social.Supplier
	SelectedFarm              *social.Farm
	SelectedWorkshop          *social.Workshop
	SelectedMine              *social.Mine
	SelectedFactory           *social.Factory
	SelectedTower             *social.Tower
	SelectedTownhall          *social.Townhall
	SelectedConstruction      *building.Construction
	SelectedMarketplace       *social.Marketplace
	SelectedTraveller         *navigation.Traveller
	SelectedTrader            *social.Trader
	SelectedExpedition        *social.Expedition
	HooveredBuilding          *building.Building
	ReverseReferences         *model.ReverseReferences
	ControlPanel              *ControlPanel
	Country                   *social.Country
	ClickHandler              ClickHandler
	KeyHandler                KeyHandler
	TimeSpeed                 int
	Paused                    bool
	RenderCnt                 int
	glideX                    int
	glideY                    int
	glide                     float64
	pendingMap                chan mapResult
	ctx                       *goglbackend.GLContext
}

func (c *Controller) MoveCenter(dViewX, dViewY int) {
	var dCenterX, dCenterY = 0, 0
	switch c.Perspective {
	case PerspectiveNE:
		dCenterX, dCenterY = -dViewX+dViewY, -dViewX-dViewY
	case PerspectiveSE:
		dCenterX, dCenterY = dViewX+dViewY, -dViewX+dViewY
	case PerspectiveSW:
		dCenterX, dCenterY = dViewX-dViewY, dViewX+dViewY
	case PerspectiveNW:
		dCenterX, dCenterY = -dViewX-dViewY, dViewX-dViewY
	}
	c.CenterX += dCenterX
	c.CenterY += dCenterY
}

func (c *Controller) KeyboardCallback(wnd *glfw.Window, key glfw.Key, code int, action glfw.Action, mod glfw.ModifierKey) {
	if c.KeyHandler != nil {
		if action == glfw.Release {
			c.KeyHandler.CaptureKey(key)
		}
		return
	}
	if key == glfw.KeyEnter && action == glfw.Release {
		c.Perspective = (c.Perspective + 1) % 4
	}
	if action == glfw.Press {
		if key == glfw.KeyQ {
			c.Perspective = (c.Perspective + 1) % 4
		}
		if key == glfw.KeyE {
			c.Perspective = (c.Perspective - 1) % 4
		}
		if key == glfw.KeyP {
			CPActionTimeScalePause(c)
		}
		if key == glfw.KeyUp || key == glfw.KeyW {
			c.DY = -1
		}
		if key == glfw.KeyDown || key == glfw.KeyS {
			c.DY = 1
		}
		if key == glfw.KeyLeft || key == glfw.KeyA {
			c.DX = -1
		}
		if key == glfw.KeyRight || key == glfw.KeyD {
			c.DX = 1
		}
		if key == glfw.KeyTab {
			CPActionTimeScaleChange(c)
		}
		if key == glfw.KeyL {
			c.Load(GetLatestFile())
		}
		if key == glfw.KeyEscape {
			c.Paused = true
			c.ControlPanel.popup = gui.CreatePopup("Do you want to quit your game?", float64(c.W), float64(c.H), LargeIconS,
				func() {
					c.Paused = false
					c.ControlPanel.popup = nil
					c.QuitGame()
				},
				func() {
					c.Paused = false
					c.ControlPanel.popup = nil
				})
		}
	}
	if action == glfw.Release {
		if key == glfw.KeyUp || key == glfw.KeyW {
			c.DY = 0
		}
		if key == glfw.KeyDown || key == glfw.KeyS {
			c.DY = 0
		}
		if key == glfw.KeyLeft || key == glfw.KeyA {
			c.DX = 0
		}
		if key == glfw.KeyRight || key == glfw.KeyD {
			c.DX = 0
		}
	}
}

func (c *Controller) ShowBuildingController() {
	c.Reset()
	BuildingsToControlPanel(c.ControlPanel)
}

func (c *Controller) ShowBuildingControllerForType(bt building.BuildingType) {
	c.Reset()
	SetupBuildingsController(c.ControlPanel, bt)
}

// ShowLibraryController opens the panel to load and save games, or the main menu if
// there is no game in progress.
func (c *Controller) ShowLibraryController() {
	c.Reset()
	if c.Map == nil {
		MainMenuToControlPanel(c.ControlPanel)
	} else {
		LibraryToControlPanel(c.ControlPanel)
	}
}

func (c *Controller) ShowMapController() {
	c.Reset()
	MapToControlPanel(c.ControlPanel)
}

func (c *Controller) ShowInfraController() {
	c.Reset()
	InfraToControlPanel(c.ControlPanel)
}

func (c *Controller) ShowDemolishController() {
	c.Reset()
	if c.GetActiveTownhall() != nil {
		DemolishToControlPanel(c.ControlPanel, c.GetActiveTownhall())
	}
}

func (c *Controller) GetActiveTownhall() *social.Townhall {
	if c.SelectedTownhall != nil {
		return c.SelectedTownhall
	}
	if c.ActiveSupplier != nil {
		if town, ok := c.ActiveSupplier.(*social.Town); ok {
			return town.Townhall
		}
	}
	return nil
}

func (c *Controller) Refresh() {
	c.ReverseReferences = c.Map.ReverseReferences()
	c.ControlPanel.Refresh()
}

func (c *Controller) Reset() {
	c.SelectedField = nil
	c.SelectedFarm = nil
	c.SelectedMine = nil
	c.SelectedFactory = nil
	c.SelectedTower = nil
	c.SelectedWorkshop = nil
	c.SelectedTownhall = nil
	c.SelectedTraveller = nil
	c.SelectedTrader = nil
	c.SelectedExpedition = nil
	c.ClickHandler = nil
	c.KeyHandler = nil
	c.ControlPanel.GetHelperPanel(true)
	c.ControlPanel.SelectedHelperPanel.Clear()
}

func (c *Controller) CaptureRenderedField(x, y float64) *renderer.RenderedField {
	for i := range c.RenderedFields {
		rf := c.RenderedFields[i]
		if rf.Contains(c.X, c.Y) {
			return rf
		}
	}
	return nil
}

func (c *Controller) GetActiveFields() []navigation.FieldWithContext {
	if c.ClickHandler != nil {
		rf := c.CaptureRenderedField(c.X, c.Y)
		if rf != nil {
			return c.ClickHandler.GetActiveFields(c, rf)
		}
	} else if c.SelectedTraveller != nil {
		return c.SelectedTraveller.GetPathFields(c.Map)
	} else {
		c.HooveredBuilding = nil
		rf := c.CaptureRenderedField(c.X, c.Y)
		if rf != nil && rf.F.Building.GetBuilding() != nil {
			c.HooveredBuilding = rf.F.Building.GetBuilding()
			var fields []navigation.FieldWithContext
			for _, coords := range rf.F.Building.GetBuilding().GetBuildingXYs(true) {
				fields = append(fields, c.Map.GetField(coords[0], coords[1]))
			}
			return fields
		}
	}
	return nil
}

func (c *Controller) MouseButtonCallback(wnd *glfw.Window, button glfw.MouseButton, action glfw.Action, mod glfw.ModifierKey) {
	if action == glfw.Press && button == glfw.MouseButton1 {
		c.RenderCnt = MaxRenderCnt
		c.ControlPanel.CaptureClick(c.X, c.Y)
		if c.Map == nil {
			return
		}
		if c.X < ControlPanelSX {
			return
		}
		rf := c.CaptureRenderedField(c.X, c.Y)
		if c.ClickHandler != nil && rf != nil {
			if c.ClickHandler.HandleClick(c, rf) {
				return
			}
		}
		var rbp renderer.RenderedBuildingPart
		for _, rbpI := range c.RenderedBuildingParts {
			if rbpI.Contains(c.X, c.Y) {
				rbp = rbpI
			}
		}
		if rbp != nil {
			c.Reset()
			c.SelectedTownhall = c.ReverseReferences.BuildingToTownhall[rbp.GetBuilding()]
			if c.SelectedTownhall != nil && c.SelectedTownhall.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedTownhall.Household.Town
				TownhallToControlPanel(c.ControlPanel, c.SelectedTownhall)
			}
			c.SelectedMarketplace = c.ReverseReferences.BuildingToMarketplace[rbp.GetBuilding()]
			if c.SelectedMarketplace != nil && c.SelectedMarketplace.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedMarketplace.Town
				MarketplaceToControlPanel(c.ControlPanel, c.SelectedMarketplace)
			}
			c.SelectedFarm = c.ReverseReferences.BuildingToFarm[rbp.GetBuilding()]
			if c.SelectedFarm != nil && c.SelectedFarm.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedFarm.Household.Town
				FarmToControlPanel(c.ControlPanel, c.SelectedFarm)
			}
			c.SelectedWorkshop = c.ReverseReferences.BuildingToWorkshop[rbp.GetBuilding()]
			if c.SelectedWorkshop != nil && c.SelectedWorkshop.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedWorkshop.Household.Town
				WorkshopToControlPanel(c.ControlPanel, c.SelectedWorkshop)
			}
			c.SelectedMine = c.ReverseReferences.BuildingToMine[rbp.GetBuilding()]
			if c.SelectedMine != nil && c.SelectedMine.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedMine.Household.Town
				MineToControlPanel(c.ControlPanel, c.SelectedMine)
			}
			c.SelectedFactory = c.ReverseReferences.BuildingToFactory[rbp.GetBuilding()]
			if c.SelectedFactory != nil && c.SelectedFactory.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedFactory.Household.Town
				FactoryToControlPanel(c.ControlPanel, c.SelectedFactory)
			}
			c.SelectedTower = c.ReverseReferences.BuildingToTower[rbp.GetBuilding()]
			if c.SelectedTower != nil && c.SelectedTower.Household.Town.Country.T == social.CountryTypePlayer {
				c.ActiveSupplier = c.SelectedTower.Household.Town
				TowerToControlPanel(c.ControlPanel, c.SelectedTower)
			}
			c.SelectedConstruction = c.ReverseReferences.BuildingToConstruction[rbp.GetBuilding()]
			if c.SelectedConstruction != nil {
				ConstructionToControlPanel(c.ControlPanel, c.SelectedConstruction)
			}
			return
		}
		for i := range c.RenderedTravellers {
			rt := c.RenderedTravellers[i]
			if rt.Contains(c.X, c.Y) {
				c.Reset()
				c.SelectedTraveller = rt.Traveller
				person := c.ReverseReferences.TravellerToPerson[c.SelectedTraveller]
				if person != nil && person.Home.GetTown().Country.T == social.CountryTypePlayer {
					PersonToControlPanel(c.ControlPanel, person)
				}
				trader := c.ReverseReferences.TravellerToTrader[c.SelectedTraveller]
				if trader != nil && trader.Town.Country.T == social.CountryTypePlayer {
					c.SelectedTrader = trader
					TraderToControlPanel(c.ControlPanel, trader)
				}
				expedition := c.ReverseReferences.TravellerToExpedition[c.SelectedTraveller]
				if expedition != nil && expedition.Town.Country.T == social.CountryTypePlayer {
					c.SelectedExpedition = expedition
					c.ActiveSupplier = expedition
					ExpeditionToControlPanel(c.ControlPanel, expedition)
				}
				return
			}
		}
		if c.ClickHandler == nil && rf != nil {
			c.Reset()
			c.SelectedField = rf.F
			FieldToControlPanel(c.ControlPanel, c.SelectedField)
			return
		}
	}
}

func (c *Controller) RenderTick() {
	c.RenderCnt++
	if c.RenderCnt >= MaxRenderCnt {
		c.RenderCnt = 0
	}
}

// MoveCamera scrolls the map by a fraction of a tile while the keys are held down.
// The camera always finishes the current tile, so the map stops at whole tiles.
func (c *Controller) MoveCamera(step float64) {
	if !c.Scrolling() {
		return
	}
	if c.glideX == 0 && c.glideY == 0 {
		c.glideX, c.glideY = c.DX, c.DY
	}
	c.glide += step
	if c.glide >= 1 {
		c.MoveCenter(c.glideX, c.glideY)
		c.glideX, c.glideY = c.DX, c.DY
		if c.Scrolling() {
			c.glide -= 1
		} else {
			c.glide = 0
		}
	}
}

// Scrolling returns true while the camera is moving.
func (c *Controller) Scrolling() bool {
	return c.DX != 0 || c.DY != 0 || c.glideX != 0 || c.glideY != 0
}

// CameraOffset returns the distance from the center field in tiles.
func (c *Controller) CameraOffset() (float64, float64) {
	return float64(c.glideX) * c.glide, float64(c.glideY) * c.glide
}

func (c *Controller) MouseMoveCallback(wnd *glfw.Window, x float64, y float64) {
	w, h := wnd.GetSize()
	fbw, fbh := wnd.GetFramebufferSize()
	c.X = x * float64(fbw) / float64(w)
	c.Y = y * float64(fbh) / float64(h)
	c.ControlPanel.CaptureMove(c.X, c.Y)
}

func (c *Controller) MouseScrollCallback(wnd *glfw.Window, x float64, y float64) {
}

func Link(window Window, ctx *goglbackend.GLContext) *Controller {
	wnd := window.GetGLFWWindow()
	W, H := wnd.GetFramebufferSize()
	controlPanel := &ControlPanel{}
	c := &Controller{H: H, W: W, Window: window, ControlPanel: controlPanel, TimeSpeed: 1}
	controlPanel.Setup(c, ctx)
	wnd.SetKeyCallback(c.KeyboardCallback)
	wnd.SetMouseButtonCallback(c.MouseButtonCallback)
	wnd.SetCursorPosCallback(c.MouseMoveCallback)
	wnd.SetScrollCallback(c.MouseScrollCallback)
	c.ctx = ctx
	window.SetController(c)
	return c
}

func (c *Controller) SwapRenderedObjects() {
	c.RenderedFields = c.TempRenderedFields
	c.RenderedBuildingParts = c.TempRenderedBuildingParts
	c.RenderedTravellers = c.TempRenderedTravellers
	c.TempRenderedFields = []*renderer.RenderedField{}
	c.TempRenderedBuildingParts = []renderer.RenderedBuildingPart{}
	c.TempRenderedTravellers = []*renderer.RenderedTraveller{}
}

func (c *Controller) AddRenderedField(rf *renderer.RenderedField) {
	c.TempRenderedFields = append(c.TempRenderedFields, rf)
}

func (c *Controller) AddRenderedBuildingPart(rbp renderer.RenderedBuildingPart) {
	c.TempRenderedBuildingParts = append(c.TempRenderedBuildingParts, rbp)
}

func (c *Controller) AddRenderedTraveller(rt *renderer.RenderedTraveller) {
	c.TempRenderedTravellers = append(c.TempRenderedTravellers, rt)
}

// Save writes the current game to a file and returns true if it succeeded. It has
// to be called on the main thread, since the UI modifies the map there.
func (c *Controller) Save(fileName string) bool {
	if c.Map == nil {
		return true
	}
	c.MapLock.Lock()
	err := maps.Serialize(c.Map, filepath.FromSlash("saved/"+fileName))
	c.MapLock.Unlock()
	if err != nil {
		log.Printf("Saving failed: %v", err)
		c.ControlPanel.SelectedHelperMessage("Could not save the game")
		return false
	}
	return true
}

// QuitGame saves and closes the current game. The game stays open if it could not
// be saved.
func (c *Controller) QuitGame() {
	saved := c.Save("latest_autosave.mdvl")
	if saved {
		c.Map = nil
		// These buttons only work if there is a map
		c.ControlPanel.topPanel.Clear()
	}
	c.ShowLibraryController()
	if !saved {
		c.ControlPanel.SelectedHelperMessage("Could not save the game")
	}
}

type mapResult struct {
	m   *model.Map
	err error
}

// startMapTask creates a map in the background. The result is picked up on the
// main thread by ApplyPendingMap, because swapping the map and the panels while
// they are being rendered is not safe.
func (c *Controller) startMapTask(create func() (*model.Map, error)) {
	if c.pendingMap != nil {
		// Already loading
		return
	}
	pending := make(chan mapResult, 1)
	c.pendingMap = pending
	go func() {
		var result mapResult
		defer func() {
			if r := recover(); r != nil {
				result = mapResult{err: fmt.Errorf("%v\n%s", r, debug.Stack())}
			}
			pending <- result
		}()
		result.m, result.err = create()
	}()
}

// Loading returns true while a map is being loaded or generated.
func (c *Controller) Loading() bool {
	return c.pendingMap != nil
}

// takePendingMap returns the finished map, if there is any.
func (c *Controller) takePendingMap() (mapResult, bool) {
	select {
	case result := <-c.pendingMap:
		c.pendingMap = nil
		return result, true
	default:
		return mapResult{}, false
	}
}

// ApplyPendingMap switches to the map being loaded or generated once it is ready.
// It has to be called on the main thread.
func (c *Controller) ApplyPendingMap() {
	result, ok := c.takePendingMap()
	if !ok {
		return
	}
	if result.err != nil {
		log.Printf("Loading failed: %v", result.err)
		if c.Map == nil {
			c.ShowLibraryController()
		}
		c.ControlPanel.SelectedHelperMessage("Could not start the game")
		return
	}
	c.MapLock.Lock()
	c.Map = result.m
	c.LinkMap()
	c.MapLock.Unlock()
	c.Reset()
	c.ControlPanel.dynamicPanel = nil
}

func (c *Controller) Load(fileName string) {
	if fileName == "" {
		return
	}
	c.startMapTask(func() (*model.Map, error) {
		m, err := maps.Deserialize(filepath.FromSlash("saved/" + fileName))
		if err != nil {
			return nil, err
		}
		maps.SetSeasonIndex(m)
		return m, nil
	})
}

func (c *Controller) NewMap(config maps.MapConfig) {
	c.startMapTask(func() (*model.Map, error) {
		return maps.NewMap(config), nil
	})
}

func (c *Controller) LinkMap() {
	c.Country = c.Map.Countries[0]
	town := c.Map.Countries[0].Towns[0]
	c.CenterX = int(town.Townhall.Household.Building.X)
	c.CenterY = int(town.Townhall.Household.Building.Y)
	c.ActiveSupplier = town
	c.ControlPanel.GenerateButtons()
	c.Refresh()
}

func LoadSettings() *ViewSettings {
	jsonFile, err := os.Open(filepath.FromSlash("settings.json"))
	if err != nil {
		fmt.Println(err)
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	viewSettings := &ViewSettings{}
	json.Unmarshal(byteValue, viewSettings)
	return viewSettings
}

func (c *Controller) SaveSettings() {
	content, err := json.Marshal(c.ViewSettings)
	if err != nil {
		fmt.Println(err)
	}
	err = ioutil.WriteFile(filepath.FromSlash("settings.json"), content, 0644)
	if err != nil {
		fmt.Println(err)
	}
}
