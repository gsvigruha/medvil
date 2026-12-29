package artifacts

import "testing"

func TestZeroValueResources(t *testing.T) {
	var r Resources
	log := GetArtifact("log")
	if r.Get(log) != 0 || r.Remove(log, 5) != 0 || !r.IsEmpty() || r.HasArtifact(log) || r.HasRealArtifacts() {
		t.Error("zero value should be empty")
	}
	r.Add(log, 3)
	if r.Get(log) != 3 {
		t.Errorf("expected 3 logs, got %d", r.Get(log))
	}
}

func TestRemoveMoreThanAvailable(t *testing.T) {
	var r Resources
	log := GetArtifact("log")
	r.Add(log, 3)
	if q := r.Remove(log, 10); q != 3 {
		t.Errorf("expected to remove 3, got %d", q)
	}
	if r.Get(log) != 0 {
		t.Errorf("quantity must not wrap around, got %d", r.Get(log))
	}
}

func TestRemoveAllNeedsEverything(t *testing.T) {
	var r Resources
	log, bread := GetArtifact("log"), GetArtifact("bread")
	r.Add(log, 3)
	if r.RemoveAll([]Artifacts{{A: log, Quantity: 1}, {A: bread, Quantity: 1}}) {
		t.Error("bread is missing")
	}
	if r.Get(log) != 3 {
		t.Error("nothing should be removed on failure")
	}
}

func TestAddNil(t *testing.T) {
	var r Resources
	r.Add(nil, 1)
	r.AddAll([]Artifacts{{}})
	if len(r.Artifacts) != 0 {
		t.Error("nil is not an artifact")
	}
}

func TestUnknownArtifact(t *testing.T) {
	if GetArtifact("no such thing") != nil {
		t.Error("expected nil")
	}
}

// Transport quantities and vehicle capacities are divided by the volume.
func TestArtifactsHaveVolume(t *testing.T) {
	for _, a := range All {
		if a.V == 0 {
			t.Errorf("%s has no volume", a.Name)
		}
	}
}
