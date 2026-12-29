package view

import (
	"github.com/tfriedel6/canvas"
	"medvil/controller"
	"medvil/model/building"
	"medvil/renderer"
	"medvil/view/buildings"
	"strconv"
	"time"
)

var Buffer = 12.0
var BuildingBufferW = DX*2 + Buffer*2
var BuildingBufferH = DY*3 + buildings.DZ*buildings.BuildingUnitHeight
var BuildingExtensionBufferH = 200.0

type BuildingImageCache struct {
	unitEntries      map[string]*CacheEntry
	roofEntries      map[string]*CacheEntry
	extensionEntries map[string]*CacheEntry
	pool             *bufferPool
}

func (ic *BuildingImageCache) RenderBuildingRoofOnBuffer(
	roof *building.RoofUnit,
	rf renderer.RenderedField,
	numUnits int,
	c *controller.Controller) (*canvas.Canvas, renderer.RenderedBuildingRoof, float64, float64) {

	t := time.Now().UnixNano()
	key := roof.CacheKey() + "#" + strconv.Itoa(int(c.Perspective)) + "#" + rf.F.CacheKey()
	z := float64((numUnits+1)*buildings.BuildingUnitHeight) * buildings.DZ
	xMin, yMin, _, _ := rf.BoundingBox()
	bufferedRF := rf.Move(-xMin+Buffer, -yMin+z)

	if ce, ok := ic.roofEntries[key]; ok {
		return ce.cv, buildings.RenderBuildingRoof(nil, roof, bufferedRF, numUnits, c).Move(xMin-Buffer, yMin-z), xMin - Buffer, yMin - z
	} else {
		ce := ic.pool.get(BuildingBufferW, BuildingBufferH, t)
		cv := ce.cv
		rbr := buildings.RenderBuildingRoof(cv, roof, bufferedRF, numUnits, c)
		ic.roofEntries[key] = ce
		return cv, rbr.Move(xMin-Buffer, yMin-z), xMin - Buffer, yMin - z
	}
}

func CacheKeyFromWorkshop(unit *building.BuildingUnit, c *controller.Controller) string {
	workshop := c.ReverseReferences.BuildingToWorkshop[unit.Building()]
	if workshop != nil && workshop.Manufacture != nil {
		return workshop.Manufacture.Name
	}
	return ""
}

func (ic *BuildingImageCache) RenderBuildingUnitOnBuffer(
	unit *building.BuildingUnit,
	rf renderer.RenderedField,
	numUnits int,
	c *controller.Controller) (*canvas.Canvas, renderer.RenderedBuildingUnit, float64, float64) {

	t := time.Now().UnixNano()
	key := unit.CacheKey() + "#" + strconv.Itoa(int(c.Perspective)) + "#" + rf.F.CacheKey() + "#" + CacheKeyFromWorkshop(unit, c)
	z := float64((numUnits+1)*buildings.BuildingUnitHeight) * buildings.DZ
	xMin, yMin, _, _ := rf.BoundingBox()
	bufferedRF := rf.Move(-xMin, -yMin+z)

	if ce, ok := ic.unitEntries[key]; ok {
		return ce.cv, buildings.RenderBuildingUnit(nil, unit, bufferedRF, numUnits, c).Move(xMin, yMin-z), xMin, yMin - z
	} else {
		ce := ic.pool.get(BuildingBufferW, BuildingBufferH, t)
		cv := ce.cv
		rbu := buildings.RenderBuildingUnit(cv, unit, bufferedRF, numUnits, c)
		ic.unitEntries[key] = ce
		return cv, rbu.Move(xMin, yMin-z), xMin, yMin - z
	}
}

func (ic *BuildingImageCache) RenderBuildingExtensionOnBuffer(
	extension *building.ExtensionUnit,
	rf renderer.RenderedField,
	numUnits int,
	c *controller.Controller) (*canvas.Canvas, float64, float64) {

	t := time.Now().UnixNano()
	phase := (c.Map.Calendar.Hour + rf.F.Building.GetBuilding().Shape*3) % buildings.BuildingAnimationMaxPhase
	key := extension.CacheKey() + "#" + strconv.Itoa(int(c.Perspective)) + "#" + strconv.Itoa(int(phase))
	z := BuildingExtensionBufferH / 2
	xMin, yMin, _, _ := rf.BoundingBox()
	bufferedRF := rf.Move(-xMin, -yMin+z)

	if ce, ok := ic.extensionEntries[key]; ok {
		return ce.cv, xMin, yMin - z
	} else {
		ce := ic.pool.get(BuildingBufferW, BuildingExtensionBufferH, t)
		cv := ce.cv
		buildings.RenderBuildingExtension(cv, extension, bufferedRF, numUnits, phase, c)
		ic.extensionEntries[key] = ce
		return cv, xMin, yMin - z
	}
}
