package navigation

import (
	"medvil/model/building"
	"medvil/model/terrain"
	"testing"
	"time"
)

// testMap is a small grass map. Methods that are not implemented panic.
type testMap struct {
	IMap
	fields    [][]*Field
	shortPath func() *Path
}

func newTestMap(size int) *testMap {
	m := &testMap{fields: make([][]*Field, size)}
	for i := range m.fields {
		m.fields[i] = make([]*Field, size)
		for j := range m.fields[i] {
			m.fields[i][j] = &Field{X: uint16(i), Y: uint16(j)}
			m.fields[i][j].Terrain.T = terrain.Grass
		}
	}
	return m
}

func (m *testMap) GetField(x, y uint16) *Field {
	if int(x) >= len(m.fields) || int(y) >= len(m.fields) {
		return nil
	}
	return m.fields[x][y]
}

func (m *testMap) GetNField(x uint16, dx int, y uint16, dy int) *Field {
	return m.GetField(uint16(int(x)+dx), uint16(int(y)+dy))
}

func (m *testMap) ShortPath(start Location, dest Destination, pathType PathType) *Path {
	return m.shortPath()
}

func TestDestinationsWithNil(t *testing.T) {
	tr := &Traveller{}
	for _, d := range []Destination{
		&Location{}, &Field{}, &TravellerDestination{T: tr}, &BuildingDestination{}, &BuildingDestination{B: &building.Building{}},
	} {
		if d.Check(nil) {
			t.Errorf("%T: nil can not be the destination", d)
		}
		if tr.IsAtDestination(d) {
			t.Errorf("%T: traveller without a path element can not be at the destination", d)
		}
		d.DestHint()
	}
}

func TestDemolishedBuildingIsNotOnEmptyField(t *testing.T) {
	if (&BuildingDestination{}).Check(&Field{}) {
		t.Error("the field has no building")
	}
}

func TestPathConsume(t *testing.T) {
	p := &Path{}
	if p.LastElement() != nil {
		t.Error("empty path has no last element")
	}
	if rest, e := p.ConsumeElement(); rest != nil || e != nil {
		t.Error("nothing to consume")
	}
	a, b := &Field{X: 1}, &Field{X: 2}
	p = &Path{P: []PathElement{a, b}}
	if p.LastElement() != b {
		t.Error("wrong last element")
	}
	p, e := p.ConsumeElement()
	if e != a || len(p.P) != 1 {
		t.Error("wrong first element")
	}
	if p, e = p.ConsumeElement(); p != nil || e != b {
		t.Error("path should be finished")
	}
}

func TestFindPath(t *testing.T) {
	m := newTestMap(10)
	for name, find := range map[string]func(IMap, Location, Destination, PathType) []PathElement{
		"bfs": FindShortPathBFS, "targeted": FindShortPathTargeted,
	} {
		if p := find(m, Location{X: 1, Y: 1}, m.fields[4][1], PathTypePedestrian); len(p) != 4 {
			t.Errorf("%s: expected 4 fields, got %d", name, len(p))
		}
		if p := find(m, Location{X: 0, Y: 0}, m.fields[9][9], PathTypePedestrian); p == nil {
			t.Errorf("%s: corners should be connected", name)
		}
		if p := find(m, Location{X: 100, Y: 100}, m.fields[4][1], PathTypePedestrian); p != nil {
			t.Errorf("%s: start is outside of the map", name)
		}
		if p := find(m, Location{X: 1, Y: 1}, &Location{X: 100, Y: 100}, PathTypePedestrian); p != nil {
			t.Errorf("%s: destination is outside of the map", name)
		}
		if p := find(m, Location{X: 1, Y: 1}, m.fields[4][1], PathTypeBoat); p != nil {
			t.Errorf("%s: there is no water", name)
		}
		// The wall the traveller was standing on is gone
		if p := find(m, Location{X: 1, Y: 1, Z: 3}, m.fields[4][1], PathTypePedestrian); p == nil {
			t.Errorf("%s: traveller should continue from the ground", name)
		}
	}
}

func TestMoveAtMapEdges(t *testing.T) {
	m := newTestMap(2)
	for d := uint8(0); d < 4; d++ {
		tr := &Traveller{}
		m.fields[0][0].RegisterTraveller(tr)
		for i := 0; i < 5*MaxPX; i++ {
			tr.MoveToDir(d, false, m)
		}
		f := m.GetField(tr.FX, tr.FY)
		if f == nil {
			t.Fatalf("direction %d: traveller left the map", d)
		}
		if len(f.Travellers) != 1 {
			t.Errorf("direction %d: traveller is not registered", d)
		}
		f.UnregisterTraveller(tr)
	}
}

func TestMoveWithEmptyPath(t *testing.T) {
	m := newTestMap(2)
	tr := &Traveller{PathComp: PathComp{Path: &Path{}}}
	m.fields[0][0].RegisterTraveller(tr)
	tr.Move(m)
}

// A panic on the path finding goroutine can not be recovered by the main loop.
func TestEnsurePathSurvivesPanic(t *testing.T) {
	m := newTestMap(2)
	m.shortPath = func() *Path { panic("map changed") }
	tr := &Traveller{}
	done := make(chan bool)
	go func() {
		tr.EnsurePath(m.fields[1][1], m)
		hasPath, computing := tr.EnsurePath(m.fields[1][1], m)
		done <- !hasPath && !computing
	}()
	select {
	case ok := <-done:
		if !ok {
			t.Error("expected no path")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("traveller is stuck waiting for the path")
	}
	m.shortPath = func() *Path { return &Path{P: []PathElement{m.fields[1][1]}} }
	tr.EnsurePath(m.fields[1][1], m)
	if hasPath, _ := tr.EnsurePath(m.fields[1][1], m); !hasPath {
		t.Error("traveller should find a path later")
	}
}

func TestRoadsAtMapEdges(t *testing.T) {
	m := newTestMap(4)
	for i := range m.fields {
		for _, f := range m.fields[i] {
			f.Road = &building.Road{T: building.DirtRoadType}
		}
	}
	for i := range m.fields {
		for _, f := range m.fields[i] {
			SetRoadConnections(m, f)
			SetRoadConnectionsForNeighbors(m, f)
			GetRampDirection(m, f.X, f.Y)
		}
	}
	if m.fields[0][0].Road.EdgeConnections != [4]bool{false, true, true, false} {
		t.Errorf("wrong connections in the corner: %v", m.fields[0][0].Road.EdgeConnections)
	}
}

// Sides of a unit connected to the same building have no wall to put a door on.
func TestRoadNextToMissingWall(t *testing.T) {
	m := newTestMap(4)
	b := &building.Building{Plan: building.BuildingPlan{BuildingType: building.BuildingTypeFarm}}
	m.fields[1][1].Building.BuildingComponents = []building.BuildingComponent{
		&building.BuildingUnit{BuildingComponentBase: building.BuildingComponentBase{B: b}, Walls: make([]*building.BuildingWall, 4)}}
	m.fields[2][1].Road = &building.Road{T: building.DirtRoadType}
	SetRoadConnections(m, m.fields[2][1])
}

func TestBuildingComponentBounds(t *testing.T) {
	var o FieldBuildingObjects
	if o.GetBuildingComponent(0) != nil || o.GetBuildingComponent(255) != nil || o.GetBuilding() != nil || o.IsBuildingExtension() {
		t.Error("expected no building")
	}
}
