package screentest

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"medvil/controller"
	"medvil/maps"
	"reflect"
	"regexp"
	"sort"
	"testing"
)

type object = map[string]interface{}

// savedGame is the raw content of a saved game. It is read without the loader of
// the game, so the tests notice if saving and loading are wrong in the same way.
// Objects are stored by their ids, and "0" is the map.
type savedGame struct {
	t       *testing.T
	objects map[string]interface{}
}

var idRegexp = regexp.MustCompile(`^[0-9]{6,}$`)

func readSavedGame(t *testing.T, file string) *savedGame {
	t.Helper()
	content, err := ioutil.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	s := &savedGame{t: t}
	if err := json.Unmarshal(content, &s.objects); err != nil {
		t.Fatalf("%s is not a valid JSON: %v", file, err)
	}
	for id, o := range s.objects {
		s.checkIds(o, "object "+id)
	}
	return s
}

// saveState saves the running game outside of the saved games of the player.
func saveState(t *testing.T) *savedGame {
	t.Helper()
	var err error
	onMain(t, func(c *controller.Controller) { err = maps.Serialize(c.Map, "state.json") })
	if err != nil {
		t.Fatal(err)
	}
	return readSavedGame(t, "state.json")
}

// checkIds checks that every referenced object is saved.
func (s *savedGame) checkIds(v interface{}, path string) {
	s.t.Helper()
	switch v := v.(type) {
	case string:
		if idRegexp.MatchString(v) && s.objects[v] == nil {
			s.t.Fatalf("%s refers to the missing object %s", path, v)
		}
	case []interface{}:
		for i, e := range v {
			s.checkIds(e, fmt.Sprintf("%s[%d]", path, i))
		}
	case object:
		for k, e := range v {
			s.checkIds(k, path+" key")
			s.checkIds(e, path+"."+k)
		}
	}
}

func (s *savedGame) deref(v interface{}) interface{} {
	if id, ok := v.(string); ok && idRegexp.MatchString(id) {
		return s.objects[id]
	}
	return v
}

// get follows a path of field names and indices.
func (s *savedGame) get(v interface{}, path ...interface{}) interface{} {
	s.t.Helper()
	v = s.deref(v)
	for _, p := range path {
		switch p := p.(type) {
		case string:
			o, ok := v.(object)
			if !ok {
				s.t.Fatalf("no object at %v of %v", p, path)
			}
			if v, ok = o[p]; !ok {
				s.t.Fatalf("no field %v of %v", p, path)
			}
		case int:
			l, ok := v.([]interface{})
			if !ok || p >= len(l) {
				s.t.Fatalf("no element %v of %v", p, path)
			}
			v = l[p]
		}
		v = s.deref(v)
	}
	return v
}

func (s *savedGame) num(v interface{}, path ...interface{}) int {
	s.t.Helper()
	n, ok := s.get(v, path...).(float64)
	if !ok {
		s.t.Fatalf("%v is not a number", path)
	}
	return int(n)
}

func (s *savedGame) list(v interface{}, path ...interface{}) []interface{} {
	s.t.Helper()
	l, ok := s.get(v, path...).([]interface{})
	if !ok {
		s.t.Fatalf("%v is not a list", path)
	}
	return l
}

func (s *savedGame) root() interface{} { return s.objects["0"] }

func (s *savedGame) town() interface{} {
	s.t.Helper()
	return s.get(s.root(), "Countries", 0, "Towns", 0)
}

func (s *savedGame) field(x, y int) interface{} {
	s.t.Helper()
	return s.get(s.root(), "Fields", x, y)
}

func (s *savedGame) days() int {
	s.t.Helper()
	calendar := s.get(s.root(), "Calendar")
	return s.num(calendar, "Year")*360 + s.num(calendar, "Month")*30 + s.num(calendar, "Day")
}

func (s *savedGame) expect(name string, got, want interface{}) {
	s.t.Helper()
	if !reflect.DeepEqual(got, want) {
		s.t.Errorf("saved %s: got %v, want %v", name, got, want)
	}
}

// diff compares everything reachable from the map, and returns the path of the
// first difference. The ids are memory addresses, so they are different in every
// saved game, but the references have to form the same graph.
func diff(a, b *savedGame) string {
	ids, reverse := make(map[string]string), make(map[string]string)
	type pair struct {
		a, b interface{}
		path string
	}
	queue := []pair{{a.root(), b.root(), "Map"}}
	// Maps with objects as keys have no order, they are compared at the end when
	// it is known which objects belong together
	var objectMaps []pair
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		ida, oka := p.a.(string)
		idb, okb := p.b.(string)
		if oka && okb && idRegexp.MatchString(ida) && idRegexp.MatchString(idb) {
			seenB, seen := ids[ida]
			seenA, seenReverse := reverse[idb]
			if seen != seenReverse || (seen && (seenB != idb || seenA != ida)) {
				return p.path + ": refers to a different object"
			}
			if seen {
				continue
			}
			ids[ida], reverse[idb] = idb, ida
			p.a, p.b = a.objects[ida], b.objects[idb]
		}
		switch va := p.a.(type) {
		case object:
			vb, ok := p.b.(object)
			if !ok || len(va) != len(vb) {
				return fmt.Sprintf("%s: %v != %v", p.path, p.a, p.b)
			}
			var keys []string
			var objectKeys = false
			for k := range va {
				keys = append(keys, k)
				objectKeys = objectKeys || idRegexp.MatchString(k)
			}
			if objectKeys {
				objectMaps = append(objectMaps, p)
				continue
			}
			sort.Strings(keys)
			for _, k := range keys {
				e, ok := vb[k]
				if !ok {
					return p.path + "." + k + ": missing"
				}
				queue = append(queue, pair{va[k], e, p.path + "." + k})
			}
		case []interface{}:
			vb, ok := p.b.([]interface{})
			if !ok || len(va) != len(vb) {
				return fmt.Sprintf("%s: %v != %v", p.path, p.a, p.b)
			}
			for i := range va {
				queue = append(queue, pair{va[i], vb[i], fmt.Sprintf("%s[%d]", p.path, i)})
			}
		default:
			if !reflect.DeepEqual(p.a, p.b) {
				return fmt.Sprintf("%s: %v != %v", p.path, p.a, p.b)
			}
		}
	}
	for _, p := range objectMaps {
		va, vb := p.a.(object), p.b.(object)
		unknownA, unknownB := 0, 0
		for k, e := range va {
			if other, seen := ids[k]; !seen {
				unknownA++
			} else if eb, ok := vb[other]; !ok || !reflect.DeepEqual(e, eb) {
				return fmt.Sprintf("%s: different value for object %s", p.path, k)
			}
		}
		for k := range vb {
			if _, seen := reverse[k]; !seen {
				unknownB++
			}
		}
		if unknownA != unknownB {
			return p.path + ": different objects"
		}
	}
	return ""
}
