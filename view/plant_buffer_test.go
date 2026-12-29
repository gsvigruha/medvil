package view

import (
	"bytes"
	"github.com/tfriedel6/canvas"
	"github.com/tfriedel6/canvas/backend/softwarebackend"
	"medvil/controller"
	"medvil/model"
	"medvil/model/terrain"
	"medvil/model/time"
	"medvil/renderer"
	"os"
	"testing"
)

// TestSameKeySameTree draws trees on every day of a year, and checks that the cached
// image is only reused if the tree looks the same.
func TestSameKeySameTree(t *testing.T) {
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir("view")
	calendar := &time.CalendarType{Year: 1000, Month: 1, Day: 1}
	c := &controller.Controller{Map: &model.Map{Calendar: calendar}}
	for _, tree := range terrain.AllTreeTypes {
		for _, shape := range []uint8{0, 1, 6, 11} {
			plant := &terrain.Plant{T: tree, Shape: shape, BirthDateDays: 1000*360 - 5*360 + 100}
			w, h := getPlantBufferSize(plant)
			images := make(map[string][]byte)
			different := 0
			var last []byte
			for month := uint8(1); month <= 12; month++ {
				for day := uint8(1); day <= 30; day++ {
					calendar.Month, calendar.Day = month, day
					backend := softwarebackend.New(int(w), int(h))
					cv := canvas.New(backend)
					RenderPlant(cv, plant, renderer.RenderedField{}, c)
					key, _ := plantCacheKey(plant, calendar)
					if old, ok := images[key]; ok && !bytes.Equal(old, backend.Image.Pix) {
						t.Fatalf("%s %d changes on %d-%d, but the key is still %s", tree.Name, shape, month, day, key)
					}
					images[key] = backend.Image.Pix
					if !bytes.Equal(last, backend.Image.Pix) {
						different++
					}
					last = backend.Image.Pix
				}
			}
			t.Logf("%s %d: %d images a year instead of 360, it changes %d times", tree.Name, shape, len(images), different)
			if different < 10 {
				t.Errorf("%s %d should change during the year", tree.Name, shape)
			}
		}
	}
}
