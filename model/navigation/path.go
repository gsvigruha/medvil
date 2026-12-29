package navigation

type PathElement interface {
	GetLocation() Location
	GetNeighbors(IMap) []PathElement
	GetSpeed() float64
	Walkable() bool
	Sailable() bool
	Drivable() bool
	TravellerVisible() bool
	Crowded(m IMap) bool
	LocationXY() (uint16, uint16)
}

// StartElement returns the path element at the start location. If the building
// under a traveller was demolished it falls back to the field below.
func StartElement(m IMap, start Location) PathElement {
	f := m.GetField(start.X, start.Y)
	if f == nil {
		return nil
	}
	if pe := f.GetPathElement(start.Z); pe != nil {
		return pe
	}
	return f
}

type Path struct {
	P []PathElement
}

func (p *Path) ConsumeElement() (*Path, PathElement) {
	if len(p.P) > 1 {
		removed := p.P[0]
		p.P = p.P[1:]
		return p, removed
	}
	if len(p.P) == 1 {
		return nil, p.P[0]
	}
	return nil, nil
}

func (p *Path) LastElement() PathElement {
	if len(p.P) == 0 {
		return nil
	}
	return p.P[len(p.P)-1]
}
