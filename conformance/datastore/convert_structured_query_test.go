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
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestStructuredQueryToPB(t *testing.T) {
	if FilterToPB(nil) != nil || StructuredQueryToPB(nil) != nil {
		t.Fatal("nil inputs should yield nil")
	}

	limit := int32(10)
	offset := int32(-2)
	fnLimit := int32(5)
	thresh := 0.75
	q := StructuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind:        "Ignored",
		Kinds:       []string{"Task", "Note"},
		AncestorKey: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "User", IdType: &harnesspb.PathElementSpec_Name{Name: "u1"}}}},
		Filter: &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
			Property: "done",
			Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL,
			Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: false}},
		}}},
		Projections: []string{"title"},
		Distinct:    true,
		Orders:      []*harnesspb.OrderSpec{{Property: "created", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING}},
		Limit:       &limit,
		Offset:      &offset,
		FindNearest: &harnesspb.FindNearestSpec{
			VectorProperty:         "emb",
			QueryVector:            &harnesspb.VectorSpec{Elements: []float64{1, 0}},
			DistanceMeasure:        harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_COSINE,
			Limit:                  &fnLimit,
			DistanceThreshold:      &thresh,
			DistanceResultProperty: "dist",
		},
	})

	if len(q.Kind) != 2 || q.Kind[0].Name != "Task" || q.Kind[1].Name != "Note" {
		t.Fatalf("expected Kinds list to override Kind, got %+v", q.Kind)
	}
	if len(q.DistinctOn) != 1 || q.DistinctOn[0].Name != "title" {
		t.Fatalf("unexpected distinct_on: %+v", q.DistinctOn)
	}
	if q.Filter.GetCompositeFilter().Op != pb.CompositeFilter_AND || len(q.Filter.GetCompositeFilter().Filters) != 2 {
		t.Fatalf("expected combined filter + ancestor, got %+v", q.Filter)
	}
	if diff := cmp.Diff(wrapperspb.Int32(10), q.Limit, protocmp.Transform()); diff != "" {
		t.Fatalf("limit mismatch: %s", diff)
	}
	if q.Offset != -2 {
		t.Fatalf("got offset %d, want -2", q.Offset)
	}
	if q.FindNearest.GetDistanceMeasure() != pb.FindNearest_COSINE || q.FindNearest.GetDistanceThreshold().GetValue() != 0.75 {
		t.Fatalf("unexpected FindNearest: %+v", q.FindNearest)
	}
}
