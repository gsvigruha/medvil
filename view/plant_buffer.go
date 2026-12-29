package view

import (
	"github.com/tfriedel6/canvas"
	"math/rand"
	"medvil/controller"
	"medvil/model/terrain"
	gametime "medvil/model/time"
	"medvil/renderer"
	"strconv"
	"time"
)

const DefaultPlantBufferW = 200
const DefaultPlantBufferH = 300

func getPlantBufferSize(p *terrain.Plant) (float64, float64) {
	if !p.IsTree() {
		return DX * 2, DY*2 + 50
	} else if p.T.TreeT == &terrain.Oak {
		return 150, 200
	} else if p.T.TreeT == &terrain.Apple {
		return 120, 150
	} else {
		return DefaultPlantBufferW, DefaultPlantBufferH
	}
}

// Trees that change on a new day are redrawn gradually, at most this many per frame.
const MaxPlantRedrawsPerFrame = 5

type PlantImageCache struct {
	redraws int
	entries map[string]*CacheEntry
	pool    *bufferPool
}

// plantCacheKey identifies the look of a plant. It only contains the day while
// leaves, flowers, fruits or snow are changing, see DrawBranch. The second result is
// false if the plant changes every day.
func plantCacheKey(p *terrain.Plant, calendar *gametime.CalendarType) (string, bool) {
	if !p.IsTree() {
		return p.T.Name, true
	}
	key := p.CacheKey(calendar) + "#" + strconv.Itoa(int(calendar.Month))
	switch calendar.Month {
	case 1, 5, 7, 10:
		return key, true
	case 6, 8:
		if !p.T.TreeT.Blooms {
			return key, true
		}
	}
	return key + "#" + strconv.Itoa(int(calendar.Day)), false
}

func (ic *PlantImageCache) RenderPlantOnBuffer(p *terrain.Plant, rf renderer.RenderedField, c *controller.Controller) *canvas.Canvas {
	keyByShape, steady := plantCacheKey(p, c.Map.Calendar)
	keyByLoc := strconv.Itoa(int(rf.F.X)) + "#" + strconv.Itoa(int(rf.F.Y))
	t := time.Now().UnixNano()
	nt := t - int64(rand.Intn(PlantRenderBufferTimeMs/2)*1000*1000) + int64(PlantRenderBufferTimeMs/4*1000*1000)
	plantBufferW, plantBufferH := getPlantBufferSize(p)
	xMin, yMin, _, _ := rf.BoundingBox()
	bufferedRF := rf.Move(-xMin, -yMin+plantBufferH)
	if ce, ok := ic.entries[keyByShape]; ok {
		ic.entries[keyByLoc] = ce
		return ce.cv
	}
	if ce, ok := ic.entries[keyByLoc]; ok {
		if t-ce.createdTime <= int64(PlantRenderBufferTimeMs)*1000*1000 || ic.redraws >= MaxPlantRedrawsPerFrame {
			return ce.cv
		}
		ic.redraws++
	}
	e := ic.pool.get(plantBufferW, plantBufferH, nt)
	RenderPlant(e.cv, p, bufferedRF, c)
	e.steady = steady
	ic.entries[keyByShape] = e
	ic.entries[keyByLoc] = e
	return e.cv
}
