// Package screentest plays the real game in its real window. Clicks and keys go
// through the same callbacks as the mouse and the keyboard of a player.
//
// The tests need a display, so they only run if MEDVIL_SCREEN_TESTS=1 is set.
// Screenshots are written to MEDVIL_SCREENSHOT_DIR if it is set.
package screentest

import (
	"fmt"
	"github.com/go-gl/gl/v3.2-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"image"
	"image/png"
	"io/ioutil"
	"math/rand"
	"medvil/app"
	"medvil/controller"
	"medvil/view/gui"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

// The control panel is only redrawn in every MaxRenderCnt-th frame
const settleFrames = controller.MaxRenderCnt + 2

const settings = `{"ShowHouseIcons":true,"ShowAllocatedFields":false,"ShowLabels":true,"ShowSuggestions":true,"Size":0,"Resolution":0,"FullScreen":false}`

var (
	game          *app.App
	actions       = make(chan func())
	closed        = make(chan struct{})
	screenshotDir string
	screenshotCnt int
)

func init() {
	// The window has to be used on the main thread
	runtime.LockOSThread()
}

func TestMain(m *testing.M) {
	if os.Getenv("MEDVIL_SCREEN_TESTS") != "1" {
		fmt.Println("Screen tests are skipped, set MEDVIL_SCREEN_TESTS=1 to run them")
		os.Exit(0)
	}
	os.Exit(runGame(m))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// runGame runs the game on the main thread, and the tests on another one. The
// game uses a temporary directory, so it never touches settings or saved games.
func runGame(m *testing.M) int {
	root, err := filepath.Abs("..")
	must(err)
	if dir := os.Getenv("MEDVIL_SCREENSHOT_DIR"); dir != "" {
		screenshotDir, err = filepath.Abs(dir)
		must(err)
		must(os.MkdirAll(screenshotDir, 0755))
	}
	dir, err := ioutil.TempDir("", "medvil")
	must(err)
	defer os.RemoveAll(dir)
	for _, assets := range []string{"icon", "texture", "samples"} {
		must(os.Symlink(filepath.Join(root, assets), filepath.Join(dir, assets)))
	}
	must(os.Mkdir(filepath.Join(dir, "saved"), 0755))
	village, err := ioutil.ReadFile(filepath.Join(root, "saved", exampleVillage))
	must(err)
	must(ioutil.WriteFile(filepath.Join(dir, "saved", exampleVillage), village, 0644))
	must(ioutil.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0644))
	must(os.Chdir(dir))
	defer os.Chdir(root)

	// Render as fast as possible
	app.FrameRenderTimeNs = 0
	rand.Seed(1)
	game, err = app.New("Medville screen test")
	must(err)
	// Ignore the real mouse and keyboard
	wnd := game.Window.GetGLFWWindow()
	wnd.SetKeyCallback(nil)
	wnd.SetMouseButtonCallback(nil)
	wnd.SetCursorPosCallback(nil)

	result := make(chan int, 1)
	go func() {
		result <- m.Run()
		game.Window.Close()
	}()
	game.Window.MainLoop(func() {
		game.Frame()
		select {
		case action := <-actions:
			action()
		default:
		}
	})
	close(closed)
	return <-result
}

// onMain runs f on the main thread after a frame is rendered.
func onMain(t *testing.T, f func(c *controller.Controller)) {
	t.Helper()
	done := make(chan struct{})
	select {
	case actions <- func() { defer close(done); f(game.Controller) }:
		<-done
	case <-closed:
		t.Fatal("the game is closed")
	}
}

func frames(t *testing.T, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		onMain(t, func(*controller.Controller) {})
	}
}

// check evaluates a condition on the main thread.
func check(t *testing.T, msg string, cond func(c *controller.Controller) bool) {
	t.Helper()
	var ok bool
	onMain(t, func(c *controller.Controller) { ok = cond(c) })
	if !ok {
		screenshot(t, "failed")
		t.Fatalf("expected: %s", msg)
	}
}

func waitFor(t *testing.T, msg string, cond func(c *controller.Controller) bool) {
	t.Helper()
	for deadline := time.Now().Add(90 * time.Second); time.Now().Before(deadline); {
		var ok bool
		onMain(t, func(c *controller.Controller) { ok = cond(c) })
		if ok {
			frames(t, settleFrames)
			return
		}
	}
	screenshot(t, "timeout")
	t.Fatalf("timeout: %s", msg)
}

// moveTo moves the mouse to a point given in framebuffer pixels.
func moveTo(c *controller.Controller, x, y float64) {
	wnd := game.Window.GetGLFWWindow()
	w, h := wnd.GetSize()
	fbw, fbh := wnd.GetFramebufferSize()
	c.MouseMoveCallback(wnd, x*float64(w)/float64(fbw), y*float64(h)/float64(fbh))
}

func click(t *testing.T, x, y float64) {
	t.Helper()
	onMain(t, func(c *controller.Controller) { moveTo(c, x, y) })
	// Render the hover state before clicking
	frames(t, 1)
	onMain(t, func(c *controller.Controller) {
		wnd := game.Window.GetGLFWWindow()
		c.MouseButtonCallback(wnd, glfw.MouseButton1, glfw.Press, 0)
		c.MouseButtonCallback(wnd, glfw.MouseButton1, glfw.Release, 0)
	})
	frames(t, settleFrames)
}

func press(t *testing.T, key glfw.Key) {
	t.Helper()
	hold(t, key, 1)
	frames(t, settleFrames)
}

func hold(t *testing.T, key glfw.Key, n int) {
	t.Helper()
	wnd := game.Window.GetGLFWWindow()
	onMain(t, func(c *controller.Controller) { c.KeyboardCallback(wnd, key, 0, glfw.Press, 0) })
	frames(t, n)
	onMain(t, func(c *controller.Controller) { c.KeyboardCallback(wnd, key, 0, glfw.Release, 0) })
}

// Panels of the control panel. They are private, the tests read them to find out
// where the buttons are on the screen.
const (
	topPanel     = "topPanel"
	dynamicPanel = "dynamicPanel"
	popup        = "popup"
)

var panelType = reflect.TypeOf(&gui.Panel{})

func panels(c *controller.Controller, name string) []*gui.Panel {
	v := reflect.ValueOf(c.ControlPanel).Elem().FieldByName(name)
	if v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	if !v.IsValid() || v.IsNil() {
		return nil
	}
	asPanel := func(v reflect.Value) *gui.Panel { return (*gui.Panel)(unsafe.Pointer(v.Pointer())) }
	if v.Type() == panelType {
		return []*gui.Panel{asPanel(v)}
	}
	var result []*gui.Panel
	for i := 0; i < v.Elem().NumField(); i++ {
		if f := v.Elem().Field(i); f.Type() == panelType && !f.IsNil() {
			result = append(result, asPanel(f))
		} else if f.Kind() == reflect.Ptr && !f.IsNil() && f.Type().Elem().Name() == "Splash" {
			// The help of the main menu
			for j := 0; j < f.Elem().NumField(); j++ {
				if g := f.Elem().Field(j); g.Type() == panelType && !g.IsNil() {
					result = append(result, asPanel(g))
				}
			}
		}
	}
	return result
}

// buttonPos returns the icon or the text, and the center of a button.
func buttonPos(b gui.Button) (icon string, x, y float64) {
	if mb, ok := b.(*gui.MenuButton); ok {
		return mb.Text(), mb.X + mb.SX/2, mb.Y + mb.SY/2
	}
	v := reflect.Indirect(reflect.ValueOf(b))
	for _, name := range []string{"ButtonGUI", "b"} {
		if f := v.FieldByName(name); f.IsValid() {
			f = reflect.Indirect(f)
			num := func(field string) float64 { return f.FieldByName(field).Float() }
			return f.FieldByName("Icon").String(), num("X") + num("SX")/2, num("Y") + num("SY")/2
		}
	}
	return "", 0, 0
}

// clickButton clicks on the first button with the given icon or text.
func clickButton(t *testing.T, panel string, icon string) {
	t.Helper()
	var x, y float64
	var found, enabled bool
	onMain(t, func(c *controller.Controller) {
		for _, p := range panels(c, panel) {
			for _, b := range p.Buttons {
				if i, bx, by := buttonPos(b); i == icon && !found {
					x, y, found, enabled = bx, by, true, b.Enabled()
				}
			}
		}
	})
	if !found || !enabled {
		screenshot(t, "failed")
		t.Fatalf("button %s in %s: found %v, enabled %v", icon, panel, found, enabled)
	}
	click(t, x, y)
}

// selectFile picks a saved game from the drop down of the library.
func selectFile(t *testing.T, file string) {
	t.Helper()
	var dropDown gui.DropDown
	onMain(t, func(c *controller.Controller) {
		for _, p := range panels(c, dynamicPanel) {
			for _, d := range p.DropDowns {
				dropDown = *d
			}
		}
	})
	for i, option := range dropDown.Options {
		if option == file {
			x := dropDown.X + dropDown.SX/2
			click(t, x, dropDown.Y+dropDown.SY/2)
			click(t, x, dropDown.Y+dropDown.SY*(float64(i)+1.5))
			return
		}
	}
	t.Fatalf("%s is not in the list %v", file, dropDown.Options)
}

// screenshot saves the current frame.
func screenshot(t *testing.T, name string) *image.RGBA {
	t.Helper()
	var img *image.RGBA
	onMain(t, func(*controller.Controller) {
		fbw, fbh := game.Window.FramebufferSize()
		pixels := make([]uint8, fbw*fbh*4)
		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
		gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
		gl.ReadPixels(0, 0, int32(fbw), int32(fbh), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
		img = image.NewRGBA(image.Rect(0, 0, fbw, fbh))
		// OpenGL starts with the bottom row
		for y := 0; y < fbh; y++ {
			copy(img.Pix[y*img.Stride:(y+1)*img.Stride], pixels[(fbh-1-y)*fbw*4:])
		}
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = 255
		}
	})
	if screenshotDir != "" {
		screenshotCnt++
		f, err := os.Create(filepath.Join(screenshotDir, fmt.Sprintf("%02d_%s.png", screenshotCnt, name)))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	return img
}

func countColors(img *image.RGBA, r image.Rectangle) int {
	colors := make(map[[3]uint8]bool)
	for y := r.Min.Y; y < r.Max.Y; y += 3 {
		for x := r.Min.X; x < r.Max.X; x += 3 {
			p := img.RGBAAt(x, y)
			colors[[3]uint8{p.R, p.G, p.B}] = true
		}
	}
	return len(colors)
}

// checkScreen saves a screenshot, and checks that both the control panel and the
// rest of the window are drawn.
func checkScreen(t *testing.T, name string) *image.RGBA {
	t.Helper()
	img := screenshot(t, name)
	b := img.Bounds()
	split := int(controller.ControlPanelSX)
	if n := countColors(img, image.Rect(0, 0, split, b.Max.Y)); n < 50 {
		t.Errorf("%s: the control panel is blank (%d colors)", name, n)
	}
	if n := countColors(img, image.Rect(split, 0, b.Max.X, b.Max.Y)); n < 50 {
		t.Errorf("%s: the map is blank (%d colors)", name, n)
	}
	return img
}
