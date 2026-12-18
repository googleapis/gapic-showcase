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
	"testing"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestEntityToPBConversions(t *testing.T) {
	t.Run("nil_and_empty", func(t *testing.T) {
		if got := valueToPB(nil); got != nil {
			t.Errorf("valueToPB(nil) = %v, want nil", got)
		}
		if got := entityToPB(nil); got != nil {
			t.Errorf("entityToPB(nil) = %v, want nil", got)
		}
		if diff := cmp.Diff(&pb.Entity{Properties: map[string]*pb.Value{}}, entityToPB(&harnesspb.EntitySpec{}), protocmp.Transform()); diff != "" {
			t.Errorf("entityToPB(empty) mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("all_value_types", func(t *testing.T) {
		ts := timestamppb.New(time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC))
		entity := &harnesspb.EntitySpec{
			Key: &harnesspb.KeySpec{
				Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
				Path: []*harnesspb.PathElementSpec{{Kind: "Item", IdType: &harnesspb.PathElementSpec_Name{Name: "e1"}}},
			},
			Properties: map[string]*harnesspb.ValueSpec{
				"null":   {ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}},
				"bool":   {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
				"int":    {ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: -9}},
				"double": {ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
				"ts":     {ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
				"key": {ValueType: &harnesspb.ValueSpec_KeyValue{KeyValue: &harnesspb.KeySpec{
					Path: []*harnesspb.PathElementSpec{{Kind: "Ref", IdType: &harnesspb.PathElementSpec_Id{Id: 42}}},
				}}},
				"str":  {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
				"blob": {ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: []byte{1, 2, 3}}},
				"geo":  {ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 1.5, Longitude: -2.5}}},
				"nested": {ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{
					Properties: map[string]*harnesspb.ValueSpec{"k": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "v"}}},
				}}},
				"vec": {ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1, 2.5}}}},
				"arr": {
					ExcludeFromIndexes: true,
					ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
						Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}}},
					}},
				},
				"opaque": {ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
			},
		}

		want := &pb.Entity{
			Key: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "Item", IdType: &pb.Key_PathElement_Name{Name: "e1"}}}},
			Properties: map[string]*pb.Value{
				"null":   {ValueType: &pb.Value_NullValue{NullValue: structpb.NullValue_NULL_VALUE}},
				"bool":   {ValueType: &pb.Value_BooleanValue{BooleanValue: true}},
				"int":    {ValueType: &pb.Value_IntegerValue{IntegerValue: -9}},
				"double": {ValueType: &pb.Value_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
				"ts":     {ValueType: &pb.Value_TimestampValue{TimestampValue: ts}},
				"key":    {ValueType: &pb.Value_KeyValue{KeyValue: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "Ref", IdType: &pb.Key_PathElement_Id{Id: 42}}}}}},
				"str":    {ValueType: &pb.Value_StringValue{StringValue: "hello"}},
				"blob":   {ValueType: &pb.Value_BlobValue{BlobValue: []byte{1, 2, 3}}},
				"geo":    {ValueType: &pb.Value_GeoPointValue{GeoPointValue: &latlng.LatLng{Latitude: 1.5, Longitude: -2.5}}},
				"nested": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
					Properties: map[string]*pb.Value{"k": {ValueType: &pb.Value_StringValue{StringValue: "v"}}},
				}}},
				"vec": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
					Properties: map[string]*pb.Value{
						"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
						"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
							Values: []*pb.Value{
								{ValueType: &pb.Value_DoubleValue{DoubleValue: 1}},
								{ValueType: &pb.Value_DoubleValue{DoubleValue: 2.5}},
							},
						}}},
					},
				}}},
				"arr": {
					ExcludeFromIndexes: false,
					ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
						Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "a"}, ExcludeFromIndexes: true}},
					}},
				},
				"opaque": {},
			},
		}

		got := entityToPB(entity)
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("entityToPB() mismatch (-want +got):\n%s", diff)
		}
	})
}

func valueToPB(v *harnesspb.ValueSpec) *pb.Value {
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
		out.ValueType = &pb.Value_KeyValue{KeyValue: keyToPB(vt.KeyValue)}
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
		out.ValueType = &pb.Value_EntityValue{EntityValue: entityToPB(vt.EntityValue)}
	case *harnesspb.ValueSpec_ArrayValue:
		// Per Datastore wire protocol, ArrayValue.exclude_from_indexes stays false; elements carry it.
		out.ExcludeFromIndexes = false
		var vals []*pb.Value
		if vt.ArrayValue != nil {
			vals = make([]*pb.Value, 0, len(vt.ArrayValue.Values))
			for _, elem := range vt.ArrayValue.Values {
				pbElem := valueToPB(elem)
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

func entityToPB(e *harnesspb.EntitySpec) *pb.Entity {
	if e == nil {
		return nil
	}
	out := &pb.Entity{
		Key:        keyToPB(e.Key),
		Properties: make(map[string]*pb.Value, len(e.Properties)),
	}
	for k, v := range e.Properties {
		out.Properties[k] = valueToPB(v)
	}
	return out
}
