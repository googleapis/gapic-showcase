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

package datastore

import (
	"bytes"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ValueFromPB converts a wire datastorepb.Value into a harness ValueSpec,
// decoding __vector__ entities into vector_value and unset types to OpaqueUnknown.
func ValueFromPB(v *pb.Value) *harnesspb.ValueSpec {
	if v == nil {
		return nil
	}
	out := &harnesspb.ValueSpec{
		ExcludeFromIndexes: v.ExcludeFromIndexes,
		Meaning:            v.Meaning,
	}
	switch vt := v.ValueType.(type) {
	case *pb.Value_NullValue:
		out.ValueType = &harnesspb.ValueSpec_IsNull{IsNull: true}
	case *pb.Value_BooleanValue:
		out.ValueType = &harnesspb.ValueSpec_BooleanValue{BooleanValue: vt.BooleanValue}
	case *pb.Value_IntegerValue:
		out.ValueType = &harnesspb.ValueSpec_IntegerValue{IntegerValue: vt.IntegerValue}
	case *pb.Value_DoubleValue:
		out.ValueType = &harnesspb.ValueSpec_DoubleValue{DoubleValue: vt.DoubleValue}
	case *pb.Value_TimestampValue:
		if vt.TimestampValue != nil {
			out.ValueType = &harnesspb.ValueSpec_TimestampValue{TimestampValue: timestamppb.New(vt.TimestampValue.AsTime())}
		}
	case *pb.Value_KeyValue:
		out.ValueType = &harnesspb.ValueSpec_KeyValue{KeyValue: KeyFromPB(vt.KeyValue)}
	case *pb.Value_StringValue:
		out.ValueType = &harnesspb.ValueSpec_StringValue{StringValue: vt.StringValue}
	case *pb.Value_BlobValue:
		out.ValueType = &harnesspb.ValueSpec_BlobValue{BlobValue: bytes.Clone(vt.BlobValue)}
	case *pb.Value_GeoPointValue:
		if vt.GeoPointValue != nil {
			out.ValueType = &harnesspb.ValueSpec_GeoPointValue{
				GeoPointValue: &harnesspb.LatLngSpec{
					Latitude:  vt.GeoPointValue.Latitude,
					Longitude: vt.GeoPointValue.Longitude,
				},
			}
		}
	case *pb.Value_EntityValue:
		if vec, ok := vectorFromEntityPB(vt.EntityValue); ok {
			out.ValueType = &harnesspb.ValueSpec_VectorValue{VectorValue: vec}
			break
		}
		out.ValueType = &harnesspb.ValueSpec_EntityValue{EntityValue: EntityFromPB(vt.EntityValue)}
	case *pb.Value_ArrayValue:
		var vals []*harnesspb.ValueSpec
		anyExcluded := false
		if vt.ArrayValue != nil {
			vals = make([]*harnesspb.ValueSpec, 0, len(vt.ArrayValue.Values))
			for _, elem := range vt.ArrayValue.Values {
				fe := ValueFromPB(elem)
				if fe != nil && fe.ExcludeFromIndexes {
					anyExcluded = true
				}
				vals = append(vals, fe)
			}
		}
		if anyExcluded {
			out.ExcludeFromIndexes = true
		}
		out.ValueType = &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{Values: vals}}
	case nil:
		out.ValueType = &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}
	}
	return out
}

func vectorFromEntityPB(e *pb.Entity) (*harnesspb.VectorSpec, bool) {
	if e == nil || e.Key != nil || len(e.Properties) != 2 {
		return nil, false
	}
	typeVal, ok := e.Properties["__type__"]
	if !ok || typeVal.GetStringValue() != "__vector__" {
		return nil, false
	}
	arrVal, ok := e.Properties["value"]
	if !ok || arrVal.GetArrayValue() == nil {
		return nil, false
	}
	elems := make([]float64, 0, len(arrVal.GetArrayValue().Values))
	for _, item := range arrVal.GetArrayValue().Values {
		switch item.ValueType.(type) {
		case *pb.Value_DoubleValue:
			elems = append(elems, item.GetDoubleValue())
		case *pb.Value_IntegerValue:
			elems = append(elems, float64(item.GetIntegerValue()))
		default:
			return nil, false
		}
	}
	return &harnesspb.VectorSpec{Elements: elems}, true
}

// EntityFromPB converts a wire datastorepb.Entity into a harness EntitySpec.
func EntityFromPB(e *pb.Entity) *harnesspb.EntitySpec {
	if e == nil {
		return nil
	}
	out := &harnesspb.EntitySpec{
		Key:        KeyFromPB(e.Key),
		Properties: make(map[string]*harnesspb.ValueSpec, len(e.Properties)),
	}
	for k, v := range e.Properties {
		out.Properties[k] = ValueFromPB(v)
	}
	return out
}
