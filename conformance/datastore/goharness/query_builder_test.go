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
	"errors"
	"testing"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestQueryFromSpec_UnsupportedQueries(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}

	for _, test := range []struct {
		name string
		spec *harnesspb.StructuredQuerySpec
	}{
		{name: "find_nearest", spec: &harnesspb.StructuredQuerySpec{FindNearest: &harnesspb.FindNearestSpec{VectorProperty: "v"}}},
		{name: "multi_kind", spec: &harnesspb.StructuredQuerySpec{Kinds: []string{"A", "B"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, _, gotErr := queryFromSpec(entry, test.spec, "", nil, nil); !errors.Is(gotErr, errFeatureNotImplemented) {
				t.Errorf("queryFromSpec() err = %v, want %v", gotErr, errFeatureNotImplemented)
			}
		})
	}
}

func TestQueryFromSpec_StructuredQuery(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}

	got, keysOnly, err := queryFromSpec(entry, &harnesspb.StructuredQuerySpec{
		Kinds:  []string{"Task"},
		Limit:  new(int32(5)),
		Orders: []*harnesspb.OrderSpec{{Property: "created", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING}},
		Filter: &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{CompositeFilter: &harnesspb.CompositeFilterSpec{
			Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND,
			Filters: []*harnesspb.FilterSpec{{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
				Property: "done",
				Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL,
				Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: false}},
			}}}},
		}}},
	}, "ns1", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if keysOnly {
		t.Error("keysOnly = true, want false")
	}
	if got == nil {
		t.Error("queryFromSpec() returned nil query")
	}
}

func TestAggregationQueryFromSpec_UnsupportedUpTo(t *testing.T) {
	q := ds.NewQuery("Task")
	if _, gotErr := aggregationQueryFromSpec(q, []*harnesspb.AggregationSpec{{
		Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, UpTo: new(int64(10)),
	}}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("aggregationQueryFromSpec(UpTo) err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func TestAggregationQueryFromSpec_Count(t *testing.T) {
	q := ds.NewQuery("Task")
	got, err := aggregationQueryFromSpec(q, []*harnesspb.AggregationSpec{{
		Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c",
	}})
	if err != nil {
		t.Errorf("aggregationQueryFromSpec() error = %v", err)
	}
	if got == nil {
		t.Error("aggregationQueryFromSpec() returned nil")
	}
}

func TestCursor_Empty(t *testing.T) {
	if _, err := cursorFromBytes(nil); err != nil {
		t.Errorf("cursorFromBytes(nil) error = %v", err)
	}
	got, err := cursorToBytes(ds.Cursor{})
	if err != nil {
		t.Errorf("cursorToBytes(empty) error = %v", err)
	}
	if got != nil {
		t.Errorf("cursorToBytes(empty) = %v, want nil", got)
	}
}
