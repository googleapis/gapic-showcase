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
	"math"
	"testing"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestAssertValueSpecEqual(t *testing.T) {
	ts := timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	for _, test := range []struct {
		name string
		got  *harnesspb.ValueSpec
		want *harnesspb.ValueSpec
	}{
		{name: "nil", got: nil, want: nil},
		{name: "empty_non_nil", got: &harnesspb.ValueSpec{}, want: &harnesspb.ValueSpec{}},
		{
			name: "nan_double",
			got:  &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.NaN()}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.NaN()}},
		},
		{
			name: "timestamp",
			got:  &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
		},
		{
			name: "opaque_unknown",
			got:  &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
		},
		{
			name: "vector",
			got:  &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1.5, 2.5}}}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1.5, 2.5}}}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := assertValueSpecEqual(test.got, test.want); err != nil {
				t.Errorf("assertValueSpecEqual() = %v, want nil", err)
			}
		})
	}
}

func TestAssertValueSpecEqual_Error(t *testing.T) {
	negZero := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.Copysign(0, -1)}}
	posZero := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 0}}
	for _, test := range []struct {
		name string
		got  *harnesspb.ValueSpec
		want *harnesspb.ValueSpec
	}{
		{name: "nil_mismatch", got: nil, want: &harnesspb.ValueSpec{}},
		{
			name: "exclude_from_indexes_mismatch",
			got:  &harnesspb.ValueSpec{ExcludeFromIndexes: true, ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}},
		},
		{name: "signed_zero_bits", got: posZero, want: negZero},
		{
			name: "nan_vs_number",
			got:  &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 1}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.NaN()}},
		},
		{
			name: "array_element_mismatch",
			got: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{
				ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 1}}}},
			}},
			want: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{
				ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 2}}}},
			}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := assertValueSpecEqual(test.got, test.want); err == nil {
				t.Errorf("%s: got nil, want error", test.name)
			}
		})
	}
}

func TestAssertEntitySpecEqual(t *testing.T) {
	ent := &harnesspb.EntitySpec{
		Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}}},
		Properties: map[string]*harnesspb.ValueSpec{
			"ok": {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
		},
	}
	t.Run("equal", func(t *testing.T) {
		if err := assertEntitySpecEqual(ent, ent); err != nil {
			t.Errorf("assertEntitySpecEqual() = %v, want nil", err)
		}
		if err := assertEntitySpecEqual(&harnesspb.EntitySpec{}, &harnesspb.EntitySpec{}); err != nil {
			t.Errorf("assertEntitySpecEqual(empty) = %v, want nil", err)
		}
	})
	t.Run("missing_property", func(t *testing.T) {
		other := &harnesspb.EntitySpec{
			Key:        ent.Key,
			Properties: map[string]*harnesspb.ValueSpec{"other": {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}}},
		}
		if err := assertEntitySpecEqual(other, ent); err == nil {
			t.Error("expected missing property error, got nil")
		}
	})
}

func TestAssertNoMeaning18(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		if err := assertNoMeaning18(nil); err != nil {
			t.Errorf("assertNoMeaning18(nil) = %v, want nil", err)
		}
		if err := assertNoMeaning18(&pb.Entity{}); err != nil {
			t.Errorf("assertNoMeaning18(empty) = %v, want nil", err)
		}
	})
	t.Run("nested_meaning_18_error", func(t *testing.T) {
		e := &pb.Entity{
			Properties: map[string]*pb.Value{
				"nested": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
					Properties: map[string]*pb.Value{"bad": {Meaning: 18, ValueType: &pb.Value_StringValue{StringValue: "x"}}},
				}}},
			},
		}
		if err := assertNoMeaning18(e); err == nil {
			t.Error("expected nested meaning=18 to fail assertNoMeaning18")
		}
	})
}
