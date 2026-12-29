package maps

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"medvil/model"
	"reflect"
	"strconv"
)

// Deserialize loads a saved game. Missing, corrupt or incomplete files are
// reported as errors.
func Deserialize(file string) (result *model.Map, err error) {
	byteValue, err := ioutil.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var jsonData map[string]json.RawMessage
	if err := json.Unmarshal(byteValue, &jsonData); err != nil {
		return nil, fmt.Errorf("%s is not a valid saved game: %w", file, err)
	}
	// Reflection panics if the data does not match the types
	defer func() {
		if r := recover(); r != nil {
			result, err = nil, fmt.Errorf("cannot load %s: %v", file, r)
		}
	}()
	var objects map[string]reflect.Value = make(map[string]reflect.Value)
	log.Printf("Objects to load %d", len(jsonData))
	value := DeserializeObject(jsonData["0"], reflect.TypeOf(model.Map{}), jsonData, objects, nil)
	m := value.Addr().Interface().(*model.Map)
	if err := validateMap(m); err != nil {
		return nil, fmt.Errorf("cannot load %s: %w", file, err)
	}
	for _, country := range m.Countries {
		for _, town := range country.Towns {
			if town.Marketplace != nil {
				town.Marketplace.LimitPrices()
			}
		}
	}
	/*
		dist := make(map[string]int)
		for _, o := range objects {
			if cnt, ok := dist[o.Type().String()]; ok {
				dist[o.Type().String()] = cnt + 1
			} else {
				dist[o.Type().String()] = 1
			}
		}
		fmt.Println(dist)
	*/
	return m, nil
}

// validateMap checks the parts of the map the game can not run without.
func validateMap(m *model.Map) error {
	if m.SX == 0 || m.SY == 0 || len(m.Fields) != int(m.SX) {
		return errors.New("invalid map size")
	}
	for _, column := range m.Fields {
		if len(column) != int(m.SY) {
			return errors.New("invalid map size")
		}
		for _, f := range column {
			if f == nil || f.Terrain.T == nil {
				return errors.New("missing field")
			}
		}
	}
	if m.Calendar == nil {
		return errors.New("missing calendar")
	}
	if len(m.Countries) == 0 {
		return errors.New("missing country")
	}
	for _, country := range m.Countries {
		if country == nil || len(country.Towns) == 0 {
			return errors.New("missing town")
		}
		for _, town := range country.Towns {
			if town == nil || town.Townhall == nil || town.Townhall.Household == nil || town.Townhall.Household.Building == nil {
				return errors.New("missing townhall")
			}
		}
	}
	return nil
}

func DeserializeObject(m json.RawMessage, t reflect.Type, jsonData map[string]json.RawMessage, objects map[string]reflect.Value, objKey *string) reflect.Value {
	switch t.Kind() {
	case reflect.Slice:
		var mData []json.RawMessage
		if err := json.Unmarshal(m, &mData); err != nil {
			fmt.Println("Error when loading slice "+t.Name()+": ", err)
		}
		v := reflect.MakeSlice(t, 0, 0)
		for i := 0; i < len(mData); i++ {
			x := DeserializeObject(mData[i], t.Elem(), jsonData, objects, nil)
			v = reflect.Append(v, x)
		}
		return v
	case reflect.Array:
		var mData []json.RawMessage
		if err := json.Unmarshal(m, &mData); err != nil {
			fmt.Println("Error when loading array "+t.Name()+": ", err)
		}
		v := reflect.New(t).Elem()
		for i := 0; i < len(mData) && i < v.Len(); i++ {
			v.Index(i).Set(DeserializeObject(mData[i], t.Elem(), jsonData, objects, nil))
		}
		return v
	case reflect.Map:
		var mData map[string]json.RawMessage
		if err := json.Unmarshal(m, &mData); err != nil {
			fmt.Println("Error when loading map "+t.Name()+"["+t.Key().Name()+"]"+t.Elem().Name()+": ", err)
		}
		v := reflect.MakeMap(t)
		for rk, rv := range mData {
			v.SetMapIndex(
				DeserializeObject([]byte("\""+rk+"\""), t.Key(), jsonData, objects, nil),
				DeserializeObject(rv, t.Elem(), jsonData, objects, nil),
			)
		}
		return v
	case reflect.Ptr:
		var objKey string
		if err := json.Unmarshal(m, &objKey); err != nil {
			fmt.Println("Error when loading string "+string(m)+": ", err)
		}
		if objKey == "" {
			// Hacky way of testing for null
			return reflect.Zero(t)
		} else {
			if StaticType(t) {
				return LoadStaticType(t, objKey)
			} else {
				if _, ok := objects[objKey]; !ok {
					objects[objKey] = reflect.New(t.Elem())
					objects[objKey].Elem().Set(DeserializeObject(jsonData[objKey], t.Elem(), jsonData, objects, &objKey))
				}
				return objects[objKey]
			}
		}
	case reflect.Interface:
		var objKey string
		if err := json.Unmarshal(m, &objKey); err != nil {
			fmt.Println("Error when loading string "+string(m)+": ", err)
		}
		if objKey == "" {
			// Hacky way of testing for null
			return reflect.Zero(t)
		} else {
			if StaticType(t) {
				return LoadStaticType(t, objKey)
			} else {
				if _, ok := objects[objKey]; !ok {
					referencedType := GetClassType(jsonData[objKey])
					objects[objKey] = reflect.New(referencedType)
					objects[objKey].Elem().Set(DeserializeObject(jsonData[objKey], referencedType, jsonData, objects, &objKey))
				}
				return objects[objKey]
			}
		}
	case reflect.Struct:
		var mData map[string]json.RawMessage
		if err := json.Unmarshal(m, &mData); err != nil {
			fmt.Println("Error when loading struct "+t.Name()+": ", err)
		}
		v := reflect.New(t)
		if objKey != nil {
			objects[*objKey] = v
		}
		for i := 0; i < t.NumField(); i++ {
			sf := v.Elem().Field(i)
			if sf.Kind() == reflect.Func {
				fmt.Println(t.Field(i).Name)
			}
			if sf.CanInterface() {
				fv := DeserializeObject(mData[t.Field(i).Name], t.Field(i).Type, jsonData, objects, nil)
				sf.Set(fv)
			} else {
				if t.Field(i).Tag.Get("ser") != "false" {
					fmt.Println("Cannot serialize: " + t.Name() + "." + t.Field(i).Name)
				}
			}
		}
		return v.Elem()
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Int:
		i, err := strconv.ParseInt(string(m), 10, 64)
		if err != nil {
			fmt.Println("err int " + string(m))
		}
		return reflect.ValueOf(i).Convert(t)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		i, err := strconv.ParseUint(string(m), 10, 64)
		if err != nil {
			fmt.Println("err uint " + string(m))
		}
		return reflect.ValueOf(i).Convert(t)
	case reflect.Bool:
		var s string
		if err := json.Unmarshal(m, &s); err != nil {
			fmt.Println("err bool " + string(m))
		}
		i, err := strconv.ParseBool(s)
		if err != nil {
			fmt.Println("err bool " + string(m))
		}
		return reflect.ValueOf(i)
	case reflect.String:
		var s string
		if err := json.Unmarshal(m, &s); err != nil {
			fmt.Println("err string " + string(m))
		}
		return reflect.ValueOf(s)
	case reflect.Float64:
		i, err := strconv.ParseFloat(string(m), 64)
		if err != nil {
			fmt.Println("err float " + string(m))
		}
		return reflect.ValueOf(i).Convert(t)
	}
	panic("Invalid type " + t.Name())
}
