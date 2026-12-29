package maps

import (
	"io/ioutil"
	"medvil/model"
	"medvil/model/artifacts"
	"medvil/model/building"
	"medvil/model/economy"
	"medvil/model/social"
	"medvil/model/terrain"
	"medvil/model/vehicles"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func roundTrip(t *testing.T, m *model.Map) *model.Map {
	t.Helper()
	file := filepath.Join(t.TempDir(), "test.mdvl")
	if err := Serialize(m, file); err != nil {
		t.Fatal(err)
	}
	loaded, err := Deserialize(file)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SX != m.SX || *loaded.Calendar != *m.Calendar || len(loaded.Countries) != len(m.Countries) {
		t.Fatal("loaded map is different")
	}
	for i := range m.Countries {
		for j, town := range m.Countries[i].Towns {
			lt := loaded.Countries[i].Towns[j]
			if lt.Country != loaded.Countries[i] || lt.Townhall.Household.Town != lt || lt.Townhall.Household.Money != town.Townhall.Household.Money ||
				len(lt.Townhall.Household.Tasks) != len(town.Townhall.Household.Tasks) || len(lt.GetHouseholds()) != len(town.GetHouseholds()) {
				t.Fatalf("loaded town %d is different", i)
			}
		}
	}
	return loaded
}

func TestRoundTrip(t *testing.T) {
	m := smallMap()
	runTicks(m, 24*10)
	runTicks(roundTrip(t, m), 24*10)
}

// The task used to refer to the whole map, and the saved game could not be loaded.
func TestRoundTripWithTerraformTask(t *testing.T) {
	m := smallMap()
	th := playerTown(m).Townhall.Household
	f := m.GetField(th.Building.X, th.Building.Y+4)
	th.AddTask(&economy.TerraformTask{F: f, T: economy.TerraformTaskTypeLevelForBuilding})
	loaded := roundTrip(t, m)
	for _, task := range playerTown(loaded).Townhall.Household.Tasks {
		if tt, ok := task.(*economy.TerraformTask); ok {
			for i := 0; i <= economy.TerraformTaskMaxProgress; i++ {
				tt.Complete(loaded, false)
			}
			return
		}
	}
	t.Error("the task is missing")
}

// Types are saved by name, so all of them have to be found when loading.
func TestStaticTypesCanBeLoaded(t *testing.T) {
	var types []interface{}
	add := func(v interface{}) { types = append(types, v) }
	for _, v := range []*building.StatueType{building.FountainType, building.ObeliskType} {
		add(v)
	}
	for _, v := range []*building.RoadType{building.DirtRoadType, building.CobbleRoadType, building.BridgeRoadType} {
		add(v)
	}
	for _, v := range []*building.BuildingExtensionType{building.WaterMillWheel, building.Forge, building.Kiln, building.Cooker, building.Workshop, building.Deck} {
		add(v)
	}
	for _, v := range []*terrain.TerrainType{terrain.Water, terrain.Grass, terrain.Sand, terrain.Dirt, terrain.Canal} {
		add(v)
	}
	for _, v := range []*terrain.DepositType{terrain.Rock, terrain.Mud, terrain.IronBog, terrain.Gold} {
		add(v)
	}
	for _, v := range []*economy.EquipmentType{economy.NoEquipment, economy.Tool, economy.Weapon} {
		add(v)
	}
	for _, v := range []*vehicles.VehicleType{vehicles.Boat, vehicles.Cart, vehicles.TradingBoat, vehicles.TradingCart, vehicles.ExpeditionBoat, vehicles.ExpeditionCart} {
		add(v)
	}
	for _, v := range terrain.AllAnimalTypes {
		add(v)
	}
	for _, v := range terrain.AllCropTypes {
		add(v)
	}
	for _, v := range terrain.AllTreeTypes {
		add(v)
	}
	for _, v := range economy.AllVehicleConstruction {
		add(v)
	}
	for _, v := range economy.AllManufacture {
		add(v)
	}
	for _, v := range artifacts.All {
		add(v)
	}
	for _, v := range types {
		name := reflect.ValueOf(v).Elem().FieldByName("Name").String()
		if loaded := LoadStaticType(reflect.TypeOf(v), name); loaded.Pointer() != reflect.ValueOf(v).Pointer() {
			t.Errorf("%T %q can not be loaded", v, name)
		}
	}
}

func TestRoundTripWithNilKey(t *testing.T) {
	m := smallMap()
	b := playerTown(m).Townhall.Household.Building
	m.GetField(b.X, b.Y).Terrain.Resources.Artifacts = map[*artifacts.Artifact]uint16{nil: 0, artifacts.GetArtifact("log"): 3}
	playerTown(m).Stats.PendingT[nil] = 1
	playerTown(m).Townhall.Household.Tasks = append(playerTown(m).Townhall.Household.Tasks, nil)
	if loaded := roundTrip(t, m); loaded.GetField(b.X, b.Y).Terrain.Resources.Get(artifacts.GetArtifact("log")) != 3 {
		t.Error("artifacts are lost")
	}
}

func TestRoundTripWithObelisk(t *testing.T) {
	m := smallMap()
	b := playerTown(m).Townhall.Household.Building
	m.GetField(b.X, b.Y).Statue = &building.Statue{T: building.ObeliskType}
	runTicks(roundTrip(t, m), 48)
}

func TestSaveCreatesMissingDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "saved", "test.mdvl")
	if err := Serialize(smallMap(), file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file + ".tmp"); !os.IsNotExist(err) {
		t.Error("temporary file should be removed")
	}
}

func TestSaveReportsErrors(t *testing.T) {
	dir := t.TempDir()
	notDir := filepath.Join(dir, "file")
	ioutil.WriteFile(notDir, []byte("x"), 0644)
	if err := Serialize(&model.Map{}, filepath.Join(notDir, "test.mdvl")); err == nil {
		t.Error("expected an error")
	}
	if err := Serialize(&model.Map{}, dir); err == nil {
		t.Error("expected an error when the target is a directory")
	}
}

func TestLoadInvalidFiles(t *testing.T) {
	dir := t.TempDir()
	if _, err := Deserialize(filepath.Join(dir, "missing.mdvl")); err == nil {
		t.Error("expected an error for a missing file")
	}
	if _, err := Deserialize(dir); err == nil {
		t.Error("expected an error for a directory")
	}
	for i, content := range []string{
		"", "null", "[]", "{}", "not json", `{"0": null}`, `{"0": 5}`, `{"0": {}}`,
		`{"0": {"SX": 1, "SY": 1, "Fields": [[]], "Countries": []}}`,
		`{"0": {"SX": 1, "SY": 1, "Fields": [["1"]]}}`,
		`{"0": {"SX": 1, "SY": 1, "Fields": [["1"]]}, "1": {"Surroundings": [1, 2, 3, 4, 5, 6]}}`,
		`{"0": {"SX": 1, "SY": 1, "Fields": [["1"]]}, "1": {"Building": {"BuildingComponents": ["2"]}}, "2": {"$type": "Unknown"}}`,
	} {
		file := filepath.Join(dir, "bad.mdvl")
		ioutil.WriteFile(file, []byte(content), 0644)
		if m, err := Deserialize(file); err == nil || m != nil {
			t.Errorf("expected an error for invalid file %d", i)
		}
	}
}

func TestLoadTruncatedFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.mdvl")
	if err := Serialize(smallMap(), file); err != nil {
		t.Fatal(err)
	}
	content, _ := ioutil.ReadFile(file)
	for _, l := range []int{1, len(content) / 2, len(content) - 1} {
		ioutil.WriteFile(file, content[:l], 0644)
		if _, err := Deserialize(file); err == nil {
			t.Errorf("expected an error when truncated to %d bytes", l)
		}
	}
}

func TestLoadLimitsPrices(t *testing.T) {
	m := smallMap()
	wool, log := artifacts.GetArtifact("wool"), artifacts.GetArtifact("log")
	prices := playerTown(m).Marketplace.Prices
	prices[wool], prices[log] = 1421, 15
	prices = playerTown(roundTrip(t, m)).Marketplace.Prices
	if prices[wool] != social.MaxPrice || prices[log] != 15 {
		t.Errorf("wrong prices: %d, %d", prices[wool], prices[log])
	}
}

func TestStressExampleSaves(t *testing.T) {
	if testing.Short() {
		t.Skip("stress test")
	}
	files, _ := filepath.Glob("saved/example*.mdvl")
	if len(files) == 0 {
		t.Fatal("no example saves found")
	}
	for _, file := range files {
		file := file
		t.Run(strings.TrimSuffix(filepath.Base(file), ".mdvl"), func(t *testing.T) {
			t.Parallel()
			m, err := Deserialize(file)
			if err != nil {
				t.Fatal(err)
			}
			runTicks(m, stressTicks(2000))
		})
	}
}
