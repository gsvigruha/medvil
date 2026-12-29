package building

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasUnitOutOfBounds(t *testing.T) {
	p := Farm1Plan.P
	for _, xy := range [][2]uint8{{255, 0}, {0, 255}, {5, 5}, {255, 255}} {
		if p.HasUnit(xy[0], xy[1], 0) || p.HasUnitOrRoof(xy[0], xy[1], 0) {
			t.Errorf("%v is outside of the plan", xy)
		}
	}
	if p.HasUnit(2, 2, 255) {
		t.Error("floor is out of bounds")
	}
	// Coordinates around the corners wrap around
	p.HasNeighborUnit(0, 0, 0)
	p.HasNeighborUnit(4, 4, 0)
}

func TestEmptyPlan(t *testing.T) {
	var p BuildingPlan
	if p.IsComplete() || p.Area() != 0 || len(p.ConstructionCost()) != 0 || len(p.GetExtensions()) != 0 || p.GetExtension(Deck) != nil {
		t.Error("plan should be empty")
	}
	b := &Building{Plan: p}
	if len(b.ToBuildingUnits(0, 0, false)) != 0 || len(b.GetBuildingXYs(true)) != 0 {
		t.Error("building should have no units")
	}
}

func checkComponents(t *testing.T, b *Building) {
	for i := uint8(0); i < BuildingBaseMaxSize; i++ {
		for j := uint8(0); j < BuildingBaseMaxSize; j++ {
			for _, c := range b.ToBuildingUnits(i, j, true) {
				if c.Building() != b || !c.IsConstruction() {
					t.Error("invalid component")
				}
				for d := uint8(0); d < 4; d++ {
					c.Connection(d)
				}
			}
		}
	}
}

// A missing roof used to be stored as a typed nil, which is not equal to nil and
// crashes on the first method call.
func TestUnitsWithoutRoof(t *testing.T) {
	b := &Building{X: 10, Y: 10}
	b.Plan.BaseShape[2][2] = &PlanUnits{Floors: []Floor{WoodFloor}}
	b.Plan.BaseShape[0][0] = &PlanUnits{}
	checkComponents(t, b)
}

func TestDefaultPlansOnAllSides(t *testing.T) {
	for _, bt := range []BuildingType{BuildingTypeFarm, BuildingTypeMine, BuildingTypeWorkshop, BuildingTypeFactory,
		BuildingTypeTower, BuildingTypeTownhall, BuildingTypeMarket} {
		for _, p := range DefaultPlans(bt) {
			for d := uint8(0); d < 4; d++ {
				checkComponents(t, &Building{Plan: *p.P.Copy(), X: 10, Y: 10, Direction: d})
			}
		}
	}
}

func TestPlanCopyIsIndependent(t *testing.T) {
	c := Farm1Plan.P.Copy()
	c.BaseShape[2][2].Roof.RoofType = RoofTypeRamp
	c.BaseShape[2][2] = nil
	if Farm1Plan.P.BaseShape[2][2] == nil || Farm1Plan.P.BaseShape[2][2].Roof.RoofType == RoofTypeRamp {
		t.Error("the original plan was modified")
	}
}

func TestPlanFromMissingOrInvalidFile(t *testing.T) {
	if p := BuildingPlanFromJSON("no_such_file.json"); p.IsComplete() {
		t.Error("expected an empty plan")
	}
	file := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(file, []byte(`{"baseShape": [[["wood"`), 0644)
	if p := BuildingPlanFromJSON(file); p.IsComplete() {
		t.Error("expected an empty plan")
	}
}

func TestPlanLargerThanAllowed(t *testing.T) {
	file := filepath.Join(t.TempDir(), "large.json")
	os.WriteFile(file, []byte(`{"baseShape": [[["wood","tile"],null,null,null,null,["wood","tile"]],[],[],[],[],[["wood","tile"]]]}`), 0644)
	if p := BuildingPlanFromJSON(file); p.BaseArea() != 1 {
		t.Errorf("units outside of the base should be ignored, area: %d", p.BaseArea())
	}
}
