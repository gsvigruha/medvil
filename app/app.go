// Package app contains the main loop of the game. It is used by the game itself
// and by the screen tests.
package app

import (
	"github.com/tfriedel6/canvas"
	"log"
	"math"
	"medvil/controller"
	"medvil/view"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// FrameRenderTimeNs is the time between two steps of the game.
var FrameRenderTimeNs int64 = 25000000

func init() {
	if val, exists := os.LookupEnv("MEDVIL_FRAME_RENDER_TIME_MS"); exists {
		if time, err := strconv.Atoi(val); err == nil {
			FrameRenderTimeNs = int64(time) * 1000 * 1000
		}
	}
}

type App struct {
	Window     *view.Window
	Canvas     *canvas.Canvas
	Controller *controller.Controller
	ic         *view.ImageCache
	lastStep   time.Time
	lastFrame  time.Time
}

// New opens the window with the main menu. It has to be called on the main thread.
func New(title string) (*App, error) {
	wnd, cv, ctx, viewSettings, err := view.CreateWindow(title)
	if err != nil {
		return nil, err
	}
	ic := view.NewImageCache(ctx)

	c := controller.Link(wnd, ctx)
	c.ViewSettings = *viewSettings
	controller.LibraryToControlPanel(c.ControlPanel)
	return &App{Window: wnd, Canvas: cv, Controller: c, ic: ic}, nil
}

// Frame renders one frame and advances the game. While the map is scrolling, frames
// are rendered as fast as the screen refreshes, so there can be more than one between
// two steps of the game.
func (a *App) Frame() {
	c, cv := a.Controller, a.Canvas
	c.ApplyPendingMap()
	if c.Map != nil {
		start := time.Now()
		a.moveCamera(start)
		c.MapLock.Lock()
		view.Render(a.ic, cv, *c.Map, c)
		c.MapLock.Unlock()

		c.Refresh()
		a.ic.Clean()

		if c.Scrolling() && !a.stepDue(start) {
			if c.RenderCnt == 0 {
				// The control panel is redrawn once per step
				c.RenderCnt = 1
			}
			return
		}
		a.lastStep = start

		if !c.Paused {
			for i := 0; i < c.TimeSpeed; i++ {
				c.MapLock.Lock()
				c.Map.Calendar.Tick()
				c.Map.ElapseTime()
				c.MapLock.Unlock()
			}
		}

		elapsed := time.Since(start)
		if os.Getenv("MEDVIL_VERBOSE") == "2" {
			log.Printf("Cycle took %s (fps %v)", elapsed, a.Window.FPS())
			log.Printf("%v", c.Map.Calendar)
		}
		if !c.Scrolling() && elapsed.Nanoseconds() < FrameRenderTimeNs {
			time.Sleep(time.Duration(FrameRenderTimeNs-elapsed.Nanoseconds()) * time.Nanosecond)
		}
	} else {
		c.ControlPanel.HelperPanel.Clear()
		c.ControlPanel.CaptureMove(c.X, c.Y)
		cv.DrawImage(filepath.FromSlash("icon/gui/background.png"), controller.ControlPanelSX, 0, float64(cv.Width())-controller.ControlPanelSX, float64(cv.Height()))
		c.ControlPanel.Render(cv, c)
	}
	c.RenderTick()
}

// moveCamera scrolls one tile in every step of the game.
func (a *App) moveCamera(now time.Time) {
	step := 1.0
	if FrameRenderTimeNs > 0 {
		step = math.Min(float64(now.Sub(a.lastFrame).Nanoseconds())/float64(FrameRenderTimeNs), 1.0)
	}
	a.lastFrame = now
	a.Controller.MoveCamera(step)
}

// stepDue returns true if it is time for the next step of the game. The frames are
// not exactly in sync with the steps, so a step can be slightly early.
func (a *App) stepDue(now time.Time) bool {
	return now.Sub(a.lastStep).Nanoseconds() >= FrameRenderTimeNs*9/10
}

// Run runs the game until the window is closed.
func (a *App) Run() {
	a.Window.MainLoop(a.Frame)
}
