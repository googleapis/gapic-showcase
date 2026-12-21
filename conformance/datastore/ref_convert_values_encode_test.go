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

func TestValueToPB_Scalars(t *testing.T) {
	ts := timestamppb.New(time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC))
	for _, test := range []struct {
		name string
		in   *harnesspb.ValueSpec
		want *pb.Value
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: &harnesspb.ValueSpec{}, want: &pb.Value{}},
		{
			name: "null",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}},
			want: &pb.Value{ValueType: &pb.Value_NullValue{NullValue: structpb.NullValue_NULL_VALUE}},
		},
		{
			name: "bool",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
			want: &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: true}},
		},
		{
			name: "integer",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: -9}},
			want: &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: -9}},
		},
		{
			name: "double_with_metadata",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
			want: &pb.Value{ValueType: &pb.Value_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
		},
		{
			name: "timestamp",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
			want: &pb.Value{ValueType: &pb.Value_TimestampValue{TimestampValue: ts}},
		},
		{
			name: "string",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
			want: &pb.Value{ValueType: &pb.Value_StringValue{StringValue: "hello"}},
		},
		{
			name: "blob",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: []byte{1, 2, 3}}},
			want: &pb.Value{ValueType: &pb.Value_BlobValue{BlobValue: []byte{1, 2, 3}}},
		},
		{
			name: "geo_point",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 1.5, Longitude: -2.5}}},
			want: &pb.Value{ValueType: &pb.Value_GeoPointValue{GeoPointValue: &latlng.LatLng{Latitude: 1.5, Longitude: -2.5}}},
		},
		{
			name: "opaque_unknown",
			in:   &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
			want: &pb.Value{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := valueToPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValueToPB_Key(t *testing.T) {
	want := &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: &pb.Key{
		Path: []*pb.Key_PathElement{{Kind: "Ref", IdType: &pb.Key_PathElement_Id{Id: 42}}},
	}}}
	got := valueToPB(&harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_KeyValue{KeyValue: &harnesspb.KeySpec{
		Path: []*harnesspb.PathElementSpec{{Kind: "Ref", IdType: &harnesspb.PathElementSpec_Id{Id: 42}}},
	}}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestValueToPB_Entity(t *testing.T) {
	want := &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
		Properties: map[string]*pb.Value{"k": {ValueType: &pb.Value_StringValue{StringValue: "v"}}},
	}}}
	got := valueToPB(&harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{
		Properties: map[string]*harnesspb.ValueSpec{"k": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "v"}}},
	}}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestValueToPB_Vector(t *testing.T) {
	want := &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
		Properties: map[string]*pb.Value{
			"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
			"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
				Values: []*pb.Value{
					{ValueType: &pb.Value_DoubleValue{DoubleValue: 1}},
					{ValueType: &pb.Value_DoubleValue{DoubleValue: 2.5}},
				},
			}}},
		},
	}}}
	got := valueToPB(&harnesspb.ValueSpec{
		ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1, 2.5}}},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestValueToPB_VectorNil(t *testing.T) {
	want := &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
		Properties: map[string]*pb.Value{
			"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
			"value":    {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{}}},
		},
	}}}
	got := valueToPB(&harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: nil}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestValueToPB_ArrayPropagatesExcludeFromIndexes(t *testing.T) {
	want := &pb.Value{
		ExcludeFromIndexes: false,
		ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
			Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "a"}, ExcludeFromIndexes: true}},
		}},
	}
	got := valueToPB(&harnesspb.ValueSpec{
		ExcludeFromIndexes: true,
		ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
			Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}}},
		}},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestEntityToPB_Nil(t *testing.T) {
	if got := entityToPB(nil); got != nil {
		t.Errorf("entityToPB(nil) = %v, want nil", got)
	}
}

func TestEntityToPB_Empty(t *testing.T) {
	want := &pb.Entity{Properties: map[string]*pb.Value{}}
	got := entityToPB(&harnesspb.EntitySpec{})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestEntityToPB_Populated(t *testing.T) {
	want := &pb.Entity{
		Key: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "Item", IdType: &pb.Key_PathElement_Name{Name: "e1"}}}},
		Properties: map[string]*pb.Value{
			"str": {ValueType: &pb.Value_StringValue{StringValue: "hello"}},
		},
	}
	got := entityToPB(&harnesspb.EntitySpec{
		Key: &harnesspb.KeySpec{
			Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
			Path: []*harnesspb.PathElementSpec{{Kind: "Item", IdType: &harnesspb.PathElementSpec_Name{Name: "e1"}}},
		},
		Properties: map[string]*harnesspb.ValueSpec{
			"str": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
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
