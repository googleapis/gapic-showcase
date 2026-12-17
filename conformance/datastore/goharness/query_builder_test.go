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

func TestQueryAndAggregationBuilders(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, _, err := queryFromSpec(entry, &harnesspb.StructuredQuerySpec{
		FindNearest: &harnesspb.FindNearestSpec{VectorProperty: "v"},
	}, "", nil, nil); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for FindNearest, got %v", err)
	}
	if _, _, err := queryFromSpec(entry, &harnesspb.StructuredQuerySpec{
		Kinds: []string{"A", "B"},
	}, "", nil, nil); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for multi-kind, got %v", err)
	}

	limit := int32(5)
	q, keysOnly, err := queryFromSpec(entry, &harnesspb.StructuredQuerySpec{
		Kinds:  []string{"Task"},
		Limit:  &limit,
		Orders: []*harnesspb.OrderSpec{{Property: "created", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING}},
		Filter: &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{CompositeFilter: &harnesspb.CompositeFilterSpec{
			Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND,
			Filters: []*harnesspb.FilterSpec{{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
				Property: "done", Op: harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL,
				Value: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: false}},
			}}}},
		}}},
	}, "ns1", nil, nil)
	if err != nil || keysOnly || q == nil {
		t.Fatalf("queryFromSpec failed: keysOnly=%v err=%v", keysOnly, err)
	}

	upTo := int64(10)
	if _, err := aggregationQueryFromSpec(q, []*harnesspb.AggregationSpec{{
		Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, UpTo: &upTo,
	}}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for Count UpTo, got %v", err)
	}
	if aq, err := aggregationQueryFromSpec(q, []*harnesspb.AggregationSpec{{
		Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c",
	}}); err != nil || aq == nil {
		t.Fatalf("aggregationQueryFromSpec failed: %v", err)
	}
	if b, err := cursorToBytes(ds.Cursor{}); err != nil || b != nil {
		t.Fatalf("empty cursor conversion failed: %v %v", b, err)
	}
}
