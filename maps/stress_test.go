package maps

import (
	"fmt"
	"math/rand"
	"medvil/model"
	"medvil/model/artifacts"
	"medvil/model/building"
	"medvil/model/economy"
	"medvil/model/social"
	"os"
	"strconv"
	"testing"
)

// stressTicks is the number of simulated hours per scenario. Override it with
// MEDVIL_STRESS_TICKS to run longer soak tests.
func stressTicks(def int) int {
	if v, err := strconv.Atoi(os.Getenv("MEDVIL_STRESS_TICKS")); err == nil {
		return v
	}
	return def
}

// stressSeed is the first random seed used. Override it with MEDVIL_STRESS_SEED
// to explore different games.
func stressSeed() int64 {
	if v, err := strconv.Atoi(os.Getenv("MEDVIL_STRESS_SEED")); err == nil {
		return int64(v)
	}
	return 1
}

func tick(m *model.Map) {
	m.Calendar.Tick()
	m.ElapseTime()
}

func allPlans() []*building.BuildingPlan {
	var plans []*building.BuildingPlan
	for _, bt := range []building.BuildingType{
		building.BuildingTypeFarm, building.BuildingTypeMine, building.BuildingTypeWorkshop,
		building.BuildingTypeFactory, building.BuildingTypeTower, building.BuildingTypeTownhall,
		building.BuildingTypeMarket,
	} {
		for _, p := range building.DefaultPlans(bt) {
			plans = append(plans, p.P)
		}
	}
	return plans
}

// randomAction performs one random player action, using the same validity
// checks as the controllers. Coordinates cover the whole map, including edges.
func randomAction(r *rand.Rand, m *model.Map, plans []*building.BuildingPlan) {
	country := m.Countries[0]
	town := country.Towns[r.Intn(len(country.Towns))]
	th := town.Townhall.Household
	x, y := uint16(r.Intn(int(m.SX))), uint16(r.Intn(int(m.SY)))
	if r.Intn(4) > 0 {
		// Mostly build close to the town
		x, y = uint16(int(th.Building.X)+r.Intn(30)-15), uint16(int(th.Building.Y)+r.Intn(30)-15)
	}
	f := m.GetField(x, y)
	if f == nil {
		return
	}
	switch r.Intn(12) {
	case 0, 1, 2:
		plan := plans[r.Intn(len(plans))]
		if plan.BuildingType == building.BuildingTypeMarket && !town.BuildMarketplaceEnabled() {
			return
		}
		m.AddBuildingConstruction(town, x, y, plan, uint8(r.Intn(4)))
	case 3, 4:
		if f.RoadCompatible() {
			m.AddRoadConstruction(town, x, y, building.DirtRoadType)
		} else if m.Shore(x, y) && f.Road == nil {
			m.AddRoadConstruction(town, x, y, building.BridgeRoadType)
		}
	case 5:
		if f.WallCompatible() {
			m.AddBuildingConstruction(town, x, y, building.StoneWall1Type, building.DirectionNone)
		}
	case 6:
		m.AddWallRampConstruction(town, x, y)
	case 7:
		if f.Building.GetBuilding() != nil || f.Road != nil {
			town.CreateDemolishTask(f.Building.GetBuilding(), f.Road, f, m)
		}
	case 8:
		m.AddLevelingTask(town, x, y, economy.TerraformTaskTypeLevelForBuilding)
	case 9:
		if f.StatueCompatible() && f.Statue == nil {
			m.AddStatueConstruction(town, x, y, building.StatueTypes[r.Intn(len(building.StatueTypes))])
			return
		}
		if f.Buildable() {
			m.AddInfraConstruction(town, x, y, building.CanalType)
		}
	case 10:
		for _, vc := range economy.AllVehicleConstruction {
			factory := social.PickFactory(town.Factories, vc.BuildingExtensionType, th.Building, m)
			if factory == nil {
				continue
			}
			if order := factory.CreateOrder(vc, th); order != nil {
				if vc.Output.Trader {
					th.AddTask(&economy.CreateTraderTask{Townhall: town.Townhall, PickupD: factory.Household.Destination(building.NonExtension), Order: order})
				} else if vc.Output.Expedition {
					th.AddTask(&economy.CreateExpeditionTask{Townhall: town.Townhall, PickupD: factory.Household.Destination(building.NonExtension), Order: order})
				}
			}
		}
	case 11:
		for _, farm := range town.Farms {
			ut := uint8(r.Intn(8))
			if !f.Allocated && farm.FieldWithinDistance(f) && farm.FieldUsableFor(m, f, ut) {
				farm.Land = append(farm.Land, social.FarmLand{X: x, Y: y, UseType: ut, F: f})
				f.Allocated = true
			}
			if len(farm.Land) > 0 {
				l := &farm.Land[r.Intn(len(farm.Land))]
				if farm.FieldUsableFor(m, l.F, ut) {
					l.UseType = ut
				}
			}
			farm.AutoSwitch = r.Intn(2) == 0
		}
		for _, e := range town.Townhall.Expeditions {
			e.TargetNumPeople = uint16(r.Intn(4))
			e.StorageTarget[artifacts.All[r.Intn(len(artifacts.All))]] = r.Intn(40) - 20
			if e.CheckDestinationField(f) {
				e.DestinationField = f
			}
		}
		for _, t := range town.Townhall.Traders {
			t.TargetExchange = country.Towns[r.Intn(len(country.Towns))].Marketplace
		}
		for _, h := range town.GetHouseholds() {
			h.TargetNumPeople = uint16(r.Intn(4))
		}
		for _, w := range town.Workshops {
			names := economy.GetManufactureNames(w.Household.Building.Plan.GetExtensions())
			if len(names) > 0 {
				w.Manufacture = economy.GetManufacture(names[r.Intn(len(names))])
			}
			w.AutoSwitch = r.Intn(2) == 0
		}
	}
}

func enrich(m *model.Map) {
	h := m.Countries[0].Towns[0].Townhall.Household
	h.Money += 100000
	h.TargetNumPeople = 30
	h.Resources.VolumeCapacity = 1000000
	for _, a := range artifacts.All {
		h.Resources.Add(a, 2000)
	}
	for len(h.People) < 30 {
		h.People = append(h.People, h.NewPerson(m))
	}
}

// TestStressRandomPlay plays random games and checks that the simulation survives.
func TestStressRandomPlay(t *testing.T) {
	if testing.Short() {
		t.Skip("stress test")
	}
	plans := allPlans()
	first := stressSeed()
	for seed := first; seed < first+4; seed++ {
		seed := seed
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewSource(seed))
			m := NewMap(MapConfig{Size: 100, Hills: 5, Lakes: 5, Trees: 5, Resources: 5})
			enrich(m)
			ticks := stressTicks(12000)
			for i := 0; i < ticks; i++ {
				if i%(ticks/3+1) == ticks/3 {
					// Continue from a saved game
					m = roundTrip(t, m)
				}
				if i%5 == 0 {
					randomAction(r, m, plans)
				}
				tick(m)
			}
		})
	}
}
