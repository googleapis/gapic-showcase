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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestValueAndMeaningAssertions(t *testing.T) {
	nanVal := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.NaN()}}
	if err := AssertValueSpecEqual(nanVal, nanVal); err != nil {
		t.Fatalf("NaN values should match: %v", err)
	}
	negZero := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: math.Copysign(0, -1)}}
	posZero := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 0}}
	if err := AssertValueSpecEqual(posZero, negZero); err == nil {
		t.Fatal("expected -0.0 and +0.0 bit comparison to differ")
	}

	opVal := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}}
	if err := AssertValueSpecEqual(opVal, opVal); err != nil {
		t.Fatalf("OpaqueUnknown should match itself: %v", err)
	}

	e := &pb.Entity{
		Properties: map[string]*pb.Value{
			"nested": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{"bad": {Meaning: 18, ValueType: &pb.Value_StringValue{StringValue: "x"}}},
			}}},
		},
	}
	if err := AssertNoMeaning18(e); err == nil {
		t.Fatal("expected nested meaning=18 to fail AssertNoMeaning18")
	}
}
