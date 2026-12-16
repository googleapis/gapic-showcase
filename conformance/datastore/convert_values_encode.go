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
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ValueToPB converts a harness ValueSpec into a wire datastorepb.Value,
// encoding vector_value via __vector__ entities and placing array exclude flags on elements.
func ValueToPB(v *harnesspb.ValueSpec) *pb.Value {
	if v == nil {
		return nil
	}
	out := &pb.Value{
		ExcludeFromIndexes: v.ExcludeFromIndexes,
		Meaning:            v.Meaning,
	}
	switch vt := v.ValueType.(type) {
	case *harnesspb.ValueSpec_IsNull:
		out.ValueType = &pb.Value_NullValue{NullValue: structpb.NullValue_NULL_VALUE}
	case *harnesspb.ValueSpec_BooleanValue:
		out.ValueType = &pb.Value_BooleanValue{BooleanValue: vt.BooleanValue}
	case *harnesspb.ValueSpec_IntegerValue:
		out.ValueType = &pb.Value_IntegerValue{IntegerValue: vt.IntegerValue}
	case *harnesspb.ValueSpec_DoubleValue:
		out.ValueType = &pb.Value_DoubleValue{DoubleValue: vt.DoubleValue}
	case *harnesspb.ValueSpec_TimestampValue:
		if vt.TimestampValue != nil {
			out.ValueType = &pb.Value_TimestampValue{TimestampValue: timestamppb.New(vt.TimestampValue.AsTime())}
		}
	case *harnesspb.ValueSpec_KeyValue:
		out.ValueType = &pb.Value_KeyValue{KeyValue: KeyToPB(vt.KeyValue)}
	case *harnesspb.ValueSpec_StringValue:
		out.ValueType = &pb.Value_StringValue{StringValue: vt.StringValue}
	case *harnesspb.ValueSpec_BlobValue:
		out.ValueType = &pb.Value_BlobValue{BlobValue: bytes.Clone(vt.BlobValue)}
	case *harnesspb.ValueSpec_GeoPointValue:
		if vt.GeoPointValue != nil {
			out.ValueType = &pb.Value_GeoPointValue{
				GeoPointValue: &latlng.LatLng{
					Latitude:  vt.GeoPointValue.Latitude,
					Longitude: vt.GeoPointValue.Longitude,
				},
			}
		}
	case *harnesspb.ValueSpec_EntityValue:
		out.ValueType = &pb.Value_EntityValue{EntityValue: EntityToPB(vt.EntityValue)}
	case *harnesspb.ValueSpec_ArrayValue:
		// Per Datastore wire protocol, ArrayValue.exclude_from_indexes stays false; elements carry it.
		out.ExcludeFromIndexes = false
		var vals []*pb.Value
		if vt.ArrayValue != nil {
			vals = make([]*pb.Value, 0, len(vt.ArrayValue.Values))
			for _, elem := range vt.ArrayValue.Values {
				pbElem := ValueToPB(elem)
				if v.ExcludeFromIndexes && pbElem != nil {
					pbElem.ExcludeFromIndexes = true
				}
				vals = append(vals, pbElem)
			}
		}
		out.ValueType = &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{Values: vals}}
	case *harnesspb.ValueSpec_VectorValue:
		out.ValueType = &pb.Value_EntityValue{EntityValue: vectorEntityToPB(vt.VectorValue, v.ExcludeFromIndexes)}
	case *harnesspb.ValueSpec_OpaqueUnknown:
		// Unset ValueType represents an unrecognized/opaque wire Value variant.
		out.ValueType = nil
	}
	return out
}

func vectorEntityToPB(vec *harnesspb.VectorSpec, excludeFromIndexes bool) *pb.Entity {
	var vals []*pb.Value
	if vec != nil {
		vals = make([]*pb.Value, 0, len(vec.Elements))
		for _, el := range vec.Elements {
			vals = append(vals, &pb.Value{
				ExcludeFromIndexes: excludeFromIndexes,
				ValueType:          &pb.Value_DoubleValue{DoubleValue: el},
			})
		}
	}
	return &pb.Entity{
		Properties: map[string]*pb.Value{
			"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
			"value":    {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{Values: vals}}},
		},
	}
}

// EntityToPB converts a harness EntitySpec into a wire datastorepb.Entity.
func EntityToPB(e *harnesspb.EntitySpec) *pb.Entity {
	if e == nil {
		return nil
	}
	out := &pb.Entity{
		Key:        KeyToPB(e.Key),
		Properties: make(map[string]*pb.Value, len(e.Properties)),
	}
	for k, v := range e.Properties {
		out.Properties[k] = ValueToPB(v)
	}
	return out
}
