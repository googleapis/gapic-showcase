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

func TestValueFromPB(t *testing.T) {
	ts := timestamppb.New(time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC))
	for _, test := range []struct {
		name string
		in   *pb.Value
		want *harnesspb.ValueSpec
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "opaque_unknown",
			in:   &pb.Value{},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
		},
		{
			name: "null",
			in:   &pb.Value{ValueType: &pb.Value_NullValue{NullValue: structpb.NullValue_NULL_VALUE}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}},
		},
		{
			name: "bool",
			in:   &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: true}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
		},
		{
			name: "integer",
			in:   &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: -9}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: -9}},
		},
		{
			name: "double_with_metadata",
			in:   &pb.Value{ValueType: &pb.Value_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
		},
		{
			name: "timestamp",
			in:   &pb.Value{ValueType: &pb.Value_TimestampValue{TimestampValue: ts}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
		},
		{
			name: "key",
			in:   &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "Ref", IdType: &pb.Key_PathElement_Id{Id: 42}}}}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_KeyValue{KeyValue: &harnesspb.KeySpec{
				Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
				Path: []*harnesspb.PathElementSpec{{Kind: "Ref", IdType: &harnesspb.PathElementSpec_Id{Id: 42}}},
			}}},
		},
		{
			name: "string",
			in:   &pb.Value{ValueType: &pb.Value_StringValue{StringValue: "hello"}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
		},
		{
			name: "blob",
			in:   &pb.Value{ValueType: &pb.Value_BlobValue{BlobValue: []byte{1, 2, 3}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: []byte{1, 2, 3}}},
		},
		{
			name: "geo_point",
			in:   &pb.Value{ValueType: &pb.Value_GeoPointValue{GeoPointValue: &latlng.LatLng{Latitude: 1.5, Longitude: -2.5}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 1.5, Longitude: -2.5}}},
		},
		{
			name: "entity",
			in: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{"k": {ValueType: &pb.Value_StringValue{StringValue: "v"}}},
			}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{
				Properties: map[string]*harnesspb.ValueSpec{"k": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "v"}}},
			}}},
		},
		{
			name: "vector",
			in: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
					"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
						Values: []*pb.Value{
							{ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
							{ValueType: &pb.Value_DoubleValue{DoubleValue: 2.5}},
						},
					}}},
				},
			}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1, 2.5}}}},
		},
		{
			name: "non_vector_entity",
			in: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "custom"}},
					"value":    {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
				},
			}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{
				Properties: map[string]*harnesspb.ValueSpec{
					"__type__": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "custom"}},
					"value":    {ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 1}},
				},
			}}},
		},
		{
			name: "vector_with_nil_element",
			in: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
					"value":    {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{Values: []*pb.Value{nil}}}},
				},
			}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{
				Properties: map[string]*harnesspb.ValueSpec{
					"__type__": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "__vector__"}},
					"value":    {ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{nil}}}},
				},
			}}},
		},
		{
			name: "array_propagates_exclude_from_indexes",
			in: &pb.Value{ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
				Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "a"}, ExcludeFromIndexes: true}},
			}}},
			want: &harnesspb.ValueSpec{
				ExcludeFromIndexes: true,
				ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
					Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}, ExcludeFromIndexes: true}},
				}},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := valueFromPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestEntityFromPB(t *testing.T) {
	for _, test := range []struct {
		name string
		in   *pb.Entity
		want *harnesspb.EntitySpec
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "empty",
			in:   &pb.Entity{},
			want: &harnesspb.EntitySpec{Properties: map[string]*harnesspb.ValueSpec{}},
		},
		{
			name: "populated",
			in: &pb.Entity{
				Key:        &pb.Key{Path: []*pb.Key_PathElement{{Kind: "Item", IdType: &pb.Key_PathElement_Name{Name: "e1"}}}},
				Properties: map[string]*pb.Value{"str": {ValueType: &pb.Value_StringValue{StringValue: "hello"}}},
			},
			want: &harnesspb.EntitySpec{
				Key: &harnesspb.KeySpec{
					Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
					Path: []*harnesspb.PathElementSpec{{Kind: "Item", IdType: &harnesspb.PathElementSpec_Name{Name: "e1"}}},
				},
				Properties: map[string]*harnesspb.ValueSpec{
					"str": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := entityFromPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func valueFromPB(v *pb.Value) *harnesspb.ValueSpec {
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
		out.ValueType = &harnesspb.ValueSpec_KeyValue{KeyValue: keyFromPB(vt.KeyValue)}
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
		out.ValueType = &harnesspb.ValueSpec_EntityValue{EntityValue: entityFromPB(vt.EntityValue)}
	case *pb.Value_ArrayValue:
		var vals []*harnesspb.ValueSpec
		if vt.ArrayValue != nil {
			vals = make([]*harnesspb.ValueSpec, 0, len(vt.ArrayValue.Values))
			for _, elem := range vt.ArrayValue.Values {
				fe := valueFromPB(elem)
				if fe != nil && fe.ExcludeFromIndexes {
					out.ExcludeFromIndexes = true
				}
				vals = append(vals, fe)
			}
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
		if item == nil {
			return nil, false
		}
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

func entityFromPB(e *pb.Entity) *harnesspb.EntitySpec {
	if e == nil {
		return nil
	}
	out := &harnesspb.EntitySpec{
		Key:        keyFromPB(e.Key),
		Properties: make(map[string]*harnesspb.ValueSpec, len(e.Properties)),
	}
	for k, v := range e.Properties {
		out.Properties[k] = valueFromPB(v)
	}
	return out
}
