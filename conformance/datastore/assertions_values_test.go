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
			if gotErr := assertValueSpecEqual(test.got, test.want); gotErr != nil {
				t.Errorf("assertValueSpecEqual() = %v, want nil", gotErr)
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
	} {
		t.Run(test.name, func(t *testing.T) {
			if gotErr := assertValueSpecEqual(test.got, test.want); gotErr == nil {
				t.Error("assertValueSpecEqual() = nil, want error")
			}
		})
	}
}

func TestAssertValueSpecEqual_ArrayElementMismatch(t *testing.T) {
	got := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{
		ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 1}}}},
	}}
	want := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{
		ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 2}}}},
	}}
	if gotErr := assertValueSpecEqual(got, want); gotErr == nil {
		t.Error("assertValueSpecEqual() = nil, want error")
	}
}

func TestAssertEntitySpecEqual(t *testing.T) {
	ent := sampleEntitySpec()
	if gotErr := assertEntitySpecEqual(ent, ent); gotErr != nil {
		t.Errorf("assertEntitySpecEqual() = %v, want nil", gotErr)
	}
	if gotErr := assertEntitySpecEqual(&harnesspb.EntitySpec{}, &harnesspb.EntitySpec{}); gotErr != nil {
		t.Errorf("assertEntitySpecEqual(empty) = %v, want nil", gotErr)
	}
}

func TestAssertEntitySpecEqual_MissingProperty(t *testing.T) {
	want := sampleEntitySpec()
	got := &harnesspb.EntitySpec{
		Key:        want.Key,
		Properties: map[string]*harnesspb.ValueSpec{"other": {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}}},
	}
	if gotErr := assertEntitySpecEqual(got, want); gotErr == nil {
		t.Error("assertEntitySpecEqual() = nil, want error")
	}
}

func TestAssertNoMeaning18(t *testing.T) {
	if gotErr := assertNoMeaning18(nil); gotErr != nil {
		t.Errorf("assertNoMeaning18(nil) = %v, want nil", gotErr)
	}
	if gotErr := assertNoMeaning18(&pb.Entity{}); gotErr != nil {
		t.Errorf("assertNoMeaning18(empty) = %v, want nil", gotErr)
	}
}

func TestAssertNoMeaning18_NestedError(t *testing.T) {
	e := &pb.Entity{
		Properties: map[string]*pb.Value{
			"nested": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{"bad": {Meaning: 18, ValueType: &pb.Value_StringValue{StringValue: "x"}}},
			}}},
		},
	}
	if gotErr := assertNoMeaning18(e); gotErr == nil {
		t.Error("assertNoMeaning18() = nil, want error")
	}
}

func sampleEntitySpec() *harnesspb.EntitySpec {
	return &harnesspb.EntitySpec{
		Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}}},
		Properties: map[string]*harnesspb.ValueSpec{
			"ok": {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
		},
	}
}
