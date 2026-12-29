package economy

import (
	"medvil/model/artifacts"
	"medvil/model/navigation"
	"medvil/model/terrain"
	"medvil/model/time"
	"testing"
)

type testMap struct {
	navigation.IMap
	calendar *time.CalendarType
}

func (m *testMap) GetCalendar() *time.CalendarType {
	return m.calendar
}

// Not all plants have a yield. An oak tree is harvested if the use of the field is
// changed to forestry while a harvesting task is pending. It used to add a nil
// artifact, which made saved games invalid.
func TestHarvestPlantsWithoutYield(t *testing.T) {
	m := &testMap{calendar: &time.CalendarType{Year: 1000, Month: 9, Day: 1}}
	for _, taskType := range []uint8{AgriculturalTaskHarvesting, AgriculturalTaskReedCutting, AgriculturalTaskTreeCutting} {
		var plants = []*terrain.PlantType{nil}
		plants = append(plants, terrain.AllTreeTypes[:]...)
		plants = append(plants, terrain.AllCropTypes[:]...)
		for _, plantType := range plants {
			f := &navigation.Field{}
			f.Terrain.T = terrain.Grass
			f.Terrain.Resources = &artifacts.Resources{}
			if plantType != nil {
				f.Plant = &terrain.Plant{T: plantType}
			}
			task := &AgriculturalTask{T: taskType, F: f}
			for i := 0; i < 10000 && !task.Complete(m, false); i++ {
			}
			for a := range f.Terrain.Resources.Artifacts {
				if a == nil {
					t.Errorf("task %d on %s added a nil artifact", taskType, plantType.Name)
				}
			}
		}
	}
}

func TestManufacturesAreComplete(t *testing.T) {
	names := make(map[string]bool)
	for _, m := range AllManufacture {
		if names[m.Name] {
			t.Errorf("duplicate name %s", m.Name)
		}
		names[m.Name] = true
		// The time in days is a divisor
		if m.Time/24 == 0 {
			t.Errorf("%s has no time", m.Name)
		}
		for _, as := range append(append(m.Inputs[:0:0], m.Inputs...), m.Outputs...) {
			if as.A == nil {
				t.Errorf("%s has an unknown artifact", m.Name)
			}
		}
	}
	if GetManufacture("no such manufacture") != nil || GetVehicleConstruction("no such vehicle") != nil || GetEquipmentType("") != nil {
		t.Error("expected nil")
	}
}
