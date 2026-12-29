package view

import (
	"github.com/tfriedel6/canvas"
	"github.com/tfriedel6/canvas/backend/goglbackend"
	"log"
	"os"
	"time"
)

type CacheEntry struct {
	cv          *canvas.Canvas
	createdTime int64
	pool        *bufferPool
	size        bufferSize
	released    bool
	// steady is true if the image is not expected to change soon
	steady bool
}

type bufferSize struct{ w, h int }

// bufferPool reuses the offscreen canvases of expired cache entries. Creating them
// is slow, and each canvas loads its own copy of the textures, which are never
// freed by the canvas library.
type bufferPool struct {
	free map[bufferSize][]*canvas.Canvas
	ctx  *goglbackend.GLContext
}

func newBufferPool(ctx *goglbackend.GLContext) *bufferPool {
	return &bufferPool{free: make(map[bufferSize][]*canvas.Canvas), ctx: ctx}
}

// get returns an entry with an empty canvas.
func (p *bufferPool) get(w, h float64, createdTime int64) *CacheEntry {
	size := bufferSize{int(w), int(h)}
	var cv *canvas.Canvas
	if free := p.free[size]; len(free) > 0 {
		cv = free[len(free)-1]
		p.free[size] = free[:len(free)-1]
		// Back to the default colors, line width etc.
		cv.Restore()
	} else {
		offscreen, _ := goglbackend.NewOffscreen(size.w, size.h, true, p.ctx)
		cv = canvas.New(offscreen)
	}
	cv.Save()
	cv.BeginPath()
	cv.ClearRect(0, 0, w, h)
	return &CacheEntry{cv: cv, createdTime: createdTime, pool: p, size: size}
}

// release makes the canvas available for new entries. The entry must not be used
// after this. Plants store the same entry with multiple keys.
func (ce *CacheEntry) release() {
	if !ce.released {
		ce.released = true
		ce.pool.free[ce.size] = append(ce.pool.free[ce.size], ce.cv)
	}
}

type ImageCache struct {
	Pic *PlantImageCache
	Fic *FieldImageCache
	Bic *BuildingImageCache
	Tic *TravellerImageCache
}

func NewImageCache(ctx *goglbackend.GLContext) *ImageCache {
	pool := newBufferPool(ctx)
	return &ImageCache{
		Fic: &FieldImageCache{
			entries: make(map[string]*CacheEntry),
			pool:    pool,
		},
		Pic: &PlantImageCache{
			entries: make(map[string]*CacheEntry),
			pool:    pool,
		},
		Bic: &BuildingImageCache{
			unitEntries:      make(map[string]*CacheEntry),
			roofEntries:      make(map[string]*CacheEntry),
			extensionEntries: make(map[string]*CacheEntry),
			pool:             pool,
		},
		Tic: &TravellerImageCache{
			entries: make(map[string]*CacheEntry),
			ctx:     ctx,
		},
	}
}

func (ic *ImageCache) Clean() {
	t := time.Now().UnixNano()
	ic.Pic.redraws = 0
	for k, v := range ic.Pic.entries {
		lifetimeMs := PlantRenderBufferTimeMs
		if v.steady {
			lifetimeMs = RenderBufferTimeMs
		}
		if t-v.createdTime > int64(lifetimeMs)*1000*1000 {
			v.release()
			delete(ic.Pic.entries, k)
		}
	}
	for k, v := range ic.Fic.entries {
		if t-v.createdTime > int64(RenderBufferTimeMs)*1000*1000 {
			v.release()
			delete(ic.Fic.entries, k)
		}
	}
	for k, v := range ic.Bic.roofEntries {
		if t-v.createdTime > int64(RenderBufferTimeMs)*1000*1000 {
			v.release()
			delete(ic.Bic.roofEntries, k)
		}
	}
	for k, v := range ic.Bic.unitEntries {
		if t-v.createdTime > int64(RenderBufferTimeMs)*1000*1000 {
			v.release()
			delete(ic.Bic.unitEntries, k)
		}
	}
	for k, v := range ic.Bic.extensionEntries {
		if t-v.createdTime > int64(RenderBufferTimeMs)*1000*1000 {
			v.release()
			delete(ic.Bic.extensionEntries, k)
		}
	}
	if os.Getenv("MEDVIL_VERBOSE") == "2" {
		log.Printf("Buffer sizes: Plant %d, Fields %d, Building roofs %d, Building units %d, Building extensions %d",
			len(ic.Pic.entries), len(ic.Fic.entries), len(ic.Bic.roofEntries), len(ic.Bic.unitEntries), len(ic.Bic.extensionEntries))
	}
}
