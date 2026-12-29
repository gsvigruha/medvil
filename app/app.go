// Package app contains the main loop of the game. It is used by the game itself
// and by the screen tests.
package app

import (
	"github.com/tfriedel6/canvas"
	"log"
	"medvil/controller"
	"medvil/view"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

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

// Frame renders one frame and advances the game.
func (a *App) Frame() {
	c, cv := a.Controller, a.Canvas
	c.ApplyPendingMap()
	if c.Map != nil {
		start := time.Now()
		c.MapLock.Lock()
		view.Render(a.ic, cv, *c.Map, c)
		c.MapLock.Unlock()

		c.Refresh()
		a.ic.Clean()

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
		if elapsed.Nanoseconds() < FrameRenderTimeNs {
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

// Run runs the game until the window is closed.
func (a *App) Run() {
	a.Window.MainLoop(a.Frame)
}
