// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package goharness

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"time"

	ds "cloud.google.com/go/datastore"
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type dynamicEntity struct {
	Key   *ds.Key
	Props []ds.Property
}

// LoadKey implements ds.KeyLoader.
func (d *dynamicEntity) LoadKey(k *ds.Key) error { d.Key = k; return nil }

// Load implements ds.PropertyLoadSaver.
func (d *dynamicEntity) Load(ps []ds.Property) error {
	d.Props = slices.Clone(ps)
	return nil
}

// Save implements ds.PropertyLoadSaver.
func (d *dynamicEntity) Save() ([]ds.Property, error) { return d.Props, nil }

func entityToDynamic(entry *clientEntry, e *harnesspb.EntitySpec, defaultNS string) (*ds.Key, *dynamicEntity, error) {
	if e == nil {
		return nil, &dynamicEntity{}, nil
	}
	props := make([]ds.Property, 0, len(e.Properties))
	for _, name := range slices.Sorted(maps.Keys(e.Properties)) {
		vs := e.Properties[name]
		val, err := valueFromSpec(entry, vs, defaultNS)
		if err != nil {
			return nil, nil, err
		}
		props = append(props, ds.Property{Name: name, Value: val, NoIndex: vs.GetExcludeFromIndexes()})
	}
	k, err := keyFromSpec(entry, e.Key, defaultNS)
	if err != nil {
		return nil, nil, err
	}
	return k, &dynamicEntity{Key: k, Props: props}, nil
}

func dynamicToEntitySpec(d *dynamicEntity) *harnesspb.EntitySpec {
	if d == nil {
		return nil
	}
	props := make(map[string]*harnesspb.ValueSpec, len(d.Props))
	for _, p := range d.Props {
		props[p.Name] = valueToSpec(p.Value, p.NoIndex)
	}
	return &harnesspb.EntitySpec{Key: keyToSpec(d.Key), Properties: props}
}

func valueFromSpec(entry *clientEntry, v *harnesspb.ValueSpec, defaultNS string) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch vt := v.ValueType.(type) {
	case *harnesspb.ValueSpec_IsNull:
		return nil, nil
	case *harnesspb.ValueSpec_BooleanValue:
		return vt.BooleanValue, nil
	case *harnesspb.ValueSpec_IntegerValue:
		return vt.IntegerValue, nil
	case *harnesspb.ValueSpec_DoubleValue:
		return vt.DoubleValue, nil
	case *harnesspb.ValueSpec_TimestampValue:
		if vt.TimestampValue == nil {
			return nil, nil
		}
		return vt.TimestampValue.AsTime().UTC(), nil
	case *harnesspb.ValueSpec_KeyValue:
		return keyFromSpec(entry, vt.KeyValue, "")
	case *harnesspb.ValueSpec_StringValue:
		return vt.StringValue, nil
	case *harnesspb.ValueSpec_BlobValue:
		return bytes.Clone(vt.BlobValue), nil
	case *harnesspb.ValueSpec_GeoPointValue:
		return ds.GeoPoint{Lat: vt.GeoPointValue.Latitude, Lng: vt.GeoPointValue.Longitude}, nil
	case *harnesspb.ValueSpec_EntityValue:
		if vt.EntityValue == nil {
			return nil, nil
		}
		k, dyn, err := entityToDynamic(entry, vt.EntityValue, "")
		if err != nil {
			return nil, err
		}
		return &ds.Entity{Key: k, Properties: dyn.Props}, nil
	case *harnesspb.ValueSpec_ArrayValue:
		vals := make([]any, 0, len(vt.ArrayValue.GetValues()))
		for _, elem := range vt.ArrayValue.GetValues() {
			gv, err := valueFromSpec(entry, elem, defaultNS)
			if err != nil {
				return nil, err
			}
			vals = append(vals, gv)
		}
		return vals, nil
	case *harnesspb.ValueSpec_VectorValue:
		return nil, fmt.Errorf("%w: cloud.google.com/go/datastore does not have a native Vector type", errFeatureNotImplemented)
	default:
		return nil, nil
	}
}

func valueToSpec(v any, noIndex bool) *harnesspb.ValueSpec {
	out := &harnesspb.ValueSpec{ExcludeFromIndexes: noIndex}
	switch x := v.(type) {
	case nil:
		out.ValueType = &harnesspb.ValueSpec_IsNull{IsNull: true}
	case bool:
		out.ValueType = &harnesspb.ValueSpec_BooleanValue{BooleanValue: x}
	case int:
		out.ValueType = &harnesspb.ValueSpec_IntegerValue{IntegerValue: int64(x)}
	case int32:
		out.ValueType = &harnesspb.ValueSpec_IntegerValue{IntegerValue: int64(x)}
	case int64:
		out.ValueType = &harnesspb.ValueSpec_IntegerValue{IntegerValue: x}
	case float32:
		out.ValueType = &harnesspb.ValueSpec_DoubleValue{DoubleValue: float64(x)}
	case float64:
		out.ValueType = &harnesspb.ValueSpec_DoubleValue{DoubleValue: x}
	case time.Time:
		out.ValueType = &harnesspb.ValueSpec_TimestampValue{TimestampValue: timestamppb.New(x.UTC())}
	case *ds.Key:
		if x == nil {
			out.ValueType = &harnesspb.ValueSpec_IsNull{IsNull: true}
			break
		}
		out.ValueType = &harnesspb.ValueSpec_KeyValue{KeyValue: keyToSpec(x)}
	case string:
		out.ValueType = &harnesspb.ValueSpec_StringValue{StringValue: x}
	case []byte:
		out.ValueType = &harnesspb.ValueSpec_BlobValue{BlobValue: bytes.Clone(x)}
	case ds.GeoPoint:
		out.ValueType = &harnesspb.ValueSpec_GeoPointValue{
			GeoPointValue: &harnesspb.LatLngSpec{Latitude: x.Lat, Longitude: x.Lng},
		}
	case *ds.Entity:
		props := make(map[string]*harnesspb.ValueSpec, len(x.Properties))
		for _, p := range x.Properties {
			props[p.Name] = valueToSpec(p.Value, p.NoIndex)
		}
		out.ValueType = &harnesspb.ValueSpec_EntityValue{
			EntityValue: &harnesspb.EntitySpec{Key: keyToSpec(x.Key), Properties: props},
		}
	case []any:
		vals := make([]*harnesspb.ValueSpec, len(x))
		for i, elem := range x {
			vals[i] = valueToSpec(elem, false)
		}
		out.ValueType = &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{Values: vals}}
	}
	return out
}

func aggPBValueToSpec(v *pb.Value) *harnesspb.ValueSpec {
	if v == nil {
		return nil
	}
	switch vt := v.ValueType.(type) {
	case *pb.Value_IntegerValue:
		return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: vt.IntegerValue}}
	case *pb.Value_DoubleValue:
		return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: vt.DoubleValue}}
	case *pb.Value_NullValue:
		return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}}
	default:
		return &harnesspb.ValueSpec{}
	}
}
