package maps

import (
	"medvil/model"
	"medvil/model/artifacts"
	"medvil/model/building"
	"medvil/model/economy"
	"medvil/model/navigation"
	"medvil/model/social"
	"medvil/model/vehicles"
	"testing"
)

func smallMap() *model.Map {
	return NewMap(MapConfig{Size: 100, Hills: 3, Lakes: 5, Trees: 3, Resources: 5})
}

func playerTown(m *model.Map) *social.Town {
	return m.Countries[0].Towns[0]
}

func runTicks(m *model.Map, n int) {
	for i := 0; i < n; i++ {
		tick(m)
	}
}

// Clicking on two fields of the market creates two tasks for the same building.
func TestDemolishMarketplaceTwice(t *testing.T) {
	m := smallMap()
	town := playerTown(m)
	b := town.Marketplace.Building
	town.DestroyBuilding(b, m)
	if town.Marketplace != nil || m.GetField(b.X, b.Y).Building.GetBuilding() != nil {
		t.Fatal("marketplace should be demolished")
	}
	town.DestroyBuilding(b, m)
	runTicks(m, 24*40)
}

func TestDemolishMarketplaceOfOtherTown(t *testing.T) {
	m := smallMap()
	town := playerTown(m)
	other := &building.Building{Plan: town.Marketplace.Building.Plan, X: 1, Y: 1}
	town.DestroyBuilding(other, m)
	if town.Marketplace == nil {
		t.Error("the marketplace of this town should be kept")
	}
}

func addTrader(m *model.Map, town *social.Town) *social.Trader {
	b := town.Townhall.Household.Building
	v := &vehicles.Vehicle{T: vehicles.TradingCart, Traveller: &navigation.Traveller{FX: b.X, FY: b.Y, T: navigation.TravellerTypeTradingCart}}
	m.GetField(b.X, b.Y).RegisterTraveller(v.Traveller)
	town.Townhall.CreateTrader(v, town.Townhall.Household.People[0])
	return town.Townhall.Traders[0]
}

func TestTraderWithoutMarketplace(t *testing.T) {
	m := smallMap()
	town := playerTown(m)
	mp := town.Marketplace
	town.DestroyBuilding(mp.Building, m)
	trader := addTrader(m, town)
	trader.TargetExchange = mp
	runTicks(m, 24*60)
	if trader.SourceExchange != nil {
		t.Error("there is no marketplace")
	}
	town.Marketplace = mp
	runTicks(m, 1)
	if trader.SourceExchange != mp {
		t.Error("trader should use the new marketplace")
	}
}

func TestTraderAfterMarketplaceIsDemolished(t *testing.T) {
	m := smallMap()
	town := playerTown(m)
	addTrader(m, town)
	town.DestroyBuilding(town.Marketplace.Building, m)
	runTicks(m, 24*60)
}

// A workshop can have only a deck as an extension, then there is nothing to manufacture.
func TestAutoSwitchWithoutManufacture(t *testing.T) {
	m := smallMap()
	town := playerTown(m)
	b := &building.Building{X: town.Townhall.Household.Building.X, Y: town.Townhall.Household.Building.Y}
	b.Plan.BuildingType = building.BuildingTypeWorkshop
	b.Plan.BaseShape[2][2] = &building.PlanUnits{Extension: &building.BuildingExtension{T: building.WaterMillWheel}}
	b.Plan.BaseShape[2][3] = &building.PlanUnits{Extension: &building.BuildingExtension{T: building.Deck}}
	for _, ext := range []*building.BuildingExtensionType{building.Deck, building.WaterMillWheel, building.Workshop} {
		b.Plan.BaseShape[2][2].Extension.T = ext
		w := &social.Workshop{Household: &social.Household{Building: b, Town: town, Resources: &artifacts.Resources{}}, AutoSwitch: true}
		w.Household.Resources.VolumeCapacity = 100
		w.Household.Resources.Add(social.Paper, 1)
		calendar := *m.Calendar
		calendar.Month, calendar.Day, calendar.Hour = 3, 30, 0
		w.ElapseTime(&calendar, m)
	}
}

func TestShortPathEdgeCases(t *testing.T) {
	m := smallMap()
	b := playerTown(m).Townhall.Household.Building
	dest := &navigation.BuildingDestination{B: b, ET: building.NonExtension}
	if m.ShortPath(navigation.Location{X: 60000, Y: 60000}, dest, navigation.PathTypePedestrian) != nil {
		t.Error("start is outside of the map")
	}
	if m.ShortPath(navigation.Location{X: b.X, Y: b.Y}, &navigation.Location{X: b.X, Y: b.Y}, navigation.PathTypePedestrian) != nil {
		t.Error("already at the destination")
	}
	// Traveller on top of a wall that was demolished
	m.ShortPath(navigation.Location{X: b.X + 2, Y: b.Y + 2, Z: 2}, dest, navigation.PathTypePedestrian)
}

func TestGetFieldBounds(t *testing.T) {
	m := smallMap()
	for _, xy := range [][2]uint16{{m.SX, 0}, {0, m.SY}, {65535, 65535}} {
		if m.GetField(xy[0], xy[1]) != nil {
			t.Errorf("%v is outside of the map", xy)
		}
	}
	if m.GetNField(0, -1, 0, -1) != nil {
		t.Error("negative coordinates are outside of the map")
	}
}

func TestBuildAtMapEdges(t *testing.T) {
	m := smallMap()
	for _, p := range allPlans() {
		for _, xy := range [][2]uint16{{0, 0}, {m.SX - 1, 0}, {0, m.SY - 1}, {m.SX - 1, m.SY - 1}, {m.SX + 1, m.SY + 1}} {
			m.AddBuildingConstruction(playerTown(m), xy[0], xy[1], p, building.DirectionN)
		}
	}
	for _, xy := range [][2]uint16{{0, 0}, {m.SX - 1, 0}, {0, m.SY - 1}, {m.SX - 1, m.SY - 1}} {
		if m.GetField(xy[0], xy[1]).Road == nil {
			m.AddRoadConstruction(playerTown(m), xy[0], xy[1], building.DirtRoadType)
		}
	}
	runTicks(m, 24*10)
}

func TestMiningTaskDescription(t *testing.T) {
	for ut := 0; ut < 256; ut++ {
		if (&economy.MiningTask{UseType: uint8(ut)}).Description() == "" {
			t.Errorf("no description for %d", ut)
		}
	}
}

func TestNoPlaceForHouse(t *testing.T) {
	m := smallMap()
	if _, _, ok := pickHouseCoord(-100, -100, 2, 4, m); ok {
		t.Error("there is no place outside of the map")
	}
}

func TestNewMapConfigs(t *testing.T) {
	sizes := []int{100, 150, 200}
	if testing.Short() {
		sizes = sizes[:1]
	}
	for _, size := range sizes {
		for _, v := range []int{3, 10} {
			m := NewMap(MapConfig{Size: size, Hills: v, Lakes: v, Trees: v, Resources: v})
			if err := validateMap(m); err != nil {
				t.Errorf("size %d: %v", size, err)
			}
			runTicks(m, 24)
		}
	}
}
