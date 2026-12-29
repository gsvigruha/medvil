package navigation

import (
	"medvil/model/building"
	"medvil/model/terrain"
)

func RampPossible(m IMap, x, y, x2, y2 uint16) bool {
	f := m.GetField(x, y)
	f2 := m.GetField(x2, y2)
	var d = 1
	if f.Building.Empty() {
		d = 2
	}
	if f2 != nil && !f2.Building.Empty() &&
		f2.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeWall &&
		len(f.Building.BuildingComponents)+d == len(f2.Building.BuildingComponents) {
		return true
	}
	if f2 != nil && !f2.Building.Empty() &&
		f2.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeGate &&
		(f2.Building.GetBuilding().Direction%2 == 0 && y == y2 || f2.Building.GetBuilding().Direction%2 == 1 && x == x2) &&
		len(f.Building.BuildingComponents)+d == len(f2.Building.BuildingComponents) {
		return true
	}
	return false
}

func IsRampPossible(m IMap, x, y uint16) bool {
	return GetRampDirection(m, x, y) != DirectionNone
}

func GetRampDirection(m IMap, x, y uint16) uint8 {
	if RampPossible(m, x, y, x, y-1) {
		return building.DirectionN
	} else if RampPossible(m, x, y, x+1, y) {
		return building.DirectionE
	} else if RampPossible(m, x, y, x, y+1) {
		return building.DirectionS
	} else if RampPossible(m, x, y, x-1, y) {
		return building.DirectionW
	}
	return DirectionNone
}

func SetRoadConnectionsForNeighbors(m IMap, f *Field) {
	for i := 0; i < 8; i++ {
		d := DirectionAllXY[i]
		of := m.GetNField(f.X, d[0], f.Y, d[1])
		if of != nil && of.Road != nil {
			SetRoadConnections(m, of)
		}
	}
}

// openDoor adds a door to a wall of the unit. Units have no wall on sides where
// they are connected to another unit of the same building.
func openDoor(unit *building.BuildingUnit, dir uint8) {
	if int(dir) < len(unit.Walls) && unit.Walls[dir] != nil {
		unit.Walls[dir].Door = true
	}
}

func SetRoadConnections(m IMap, f *Field) {
	for i := uint8(0); i < 4; i++ {
		d := DirectionOrthogonalXY[i]
		of := m.GetNField(f.X, d[0], f.Y, d[1])
		if of != nil {
			if of.Road != nil {
				f.Road.EdgeConnections[i] = true
				of.Road.EdgeConnections[(i+2)%4] = true
			}
			if f.Road.T.Bridge {
				f.Road.EdgeConnections[i] = (of.Terrain.T != terrain.Water || of.Road != nil)
			}
			if !of.Building.Empty() && f.Terrain.T != terrain.Water {
				f.Road.EdgeConnections[i] = true
				b := of.Building.GetBuilding()
				if b.Plan.BuildingType != building.BuildingTypeWall && b.Plan.BuildingType != building.BuildingTypeGate && b.Plan.BuildingType != building.BuildingTypeMarket {
					if unit, ok := of.Building.BuildingComponents[0].(*building.BuildingUnit); ok {
						i2 := building.OppDir(i)
						openDoor(unit, i2)
					}
				}
			}
		}
	}
	for i := 0; i < 4; i++ {
		d := DirectionDiagonalXY[i]
		of := m.GetField(uint16(int(f.X)+d[0]), uint16(int(f.Y)+d[1]))
		if of != nil && of.Road != nil {
			f.Road.CornerConnections[i] = true
			of.Road.CornerConnections[(i+2)%4] = true
		}
		if of != nil && !of.Building.Empty() {
			f.Road.CornerConnections[i] = true
		}
	}
}

func setWallConnectionsForFields(f *Field, of *Field, dir uint8) {
	if f.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeTower &&
		(of.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeWall ||
			of.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeGate) {
		ofH := len(of.Building.BuildingComponents)
		if len(f.Building.BuildingComponents) > ofH {
			if unit, ok := f.Building.BuildingComponents[ofH-1].(*building.BuildingUnit); ok {
				openDoor(unit, dir)
				for i := range unit.Walls {
					if unit.Walls[i] != nil {
						unit.Walls[i].Windows = building.WindowTypePlain
					}
				}
			}
		}
	}
}

func SetWallConnections(m IMap, f *Field) {
	for i := uint8(0); i < 4; i++ {
		d := DirectionOrthogonalXY[i]
		of := m.GetNField(f.X, d[0], f.Y, d[1])
		if of != nil {
			if of.Building.Empty() {
				if f.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeTower {
					if unit, ok := f.Building.BuildingComponents[0].(*building.BuildingUnit); ok {
						openDoor(unit, i)
					}
				} else if f.Building.GetBuilding().Plan.BuildingType != building.BuildingTypeWall && f.Building.GetBuilding().Plan.BuildingType != building.BuildingTypeGate {
					if f.Building.GetBuilding().Direction == i {
						if unit, ok := f.Building.BuildingComponents[0].(*building.BuildingUnit); ok {
							openDoor(unit, i)
						}
					}
				}
			} else {
				setWallConnectionsForFields(m.GetField(f.X, f.Y), of, i)
				setWallConnectionsForFields(of, f, building.OppDir(i))
			}
		}
	}
}

func SetBuildingDeck(m IMap, f *Field, of *Field, d int) {
	if f.Allocated {
		return
	}
	b := of.Building.GetBuilding()
	if b != nil &&
		!of.Building.IsBuildingExtension() &&
		f.Building.GetBuilding() == nil &&
		b.Plan.BuildingType != building.BuildingTypeWall &&
		b.Plan.BuildingType != building.BuildingTypeGate {

		i := f.X + 2 - b.X
		j := f.Y + 2 - b.Y
		if i < 5 && j < 5 {
			b.Plan.BaseShape[i][j] = &building.PlanUnits{Extension: &building.BuildingExtension{T: building.Deck}}
			f.Building.BuildingComponents = b.ToBuildingUnits(uint8(i), uint8(j), false)
			if unit, ok := of.Building.BuildingComponents[0].(*building.BuildingUnit); ok && unit.Walls != nil && len(unit.Walls) == 4 {
				openDoor(unit, uint8((d+2)%4))
			}
		}
	}
}

func SetBuildingDeckForNeighbors(m IMap, f *Field) {
	for i := 0; i < 4; i++ {
		d := DirectionOrthogonalXY[i]
		of := m.GetNField(f.X, d[0], f.Y, d[1])
		if f != nil && f.Terrain.T == terrain.Water && of != nil && of.Building.GetBuilding() != nil {
			SetBuildingDeck(m, f, of, i)
		}
		if of != nil && of.Terrain.T == terrain.Water && f != nil && f.Building.GetBuilding() != nil {
			SetBuildingDeck(m, of, f, (i+2)%4)
		}
	}
}

func GetZForField(f *Field) uint8 {
	if f.Building.Empty() {
		return 0
	}
	if f.Building.BuildingComponents[0].IsConstruction() {
		return 0
	}
	if f.Building.GetBuilding().Plan.BuildingType == building.BuildingTypeWall {
		return uint8(len(f.Building.BuildingComponents))
	}
	return 0
}
