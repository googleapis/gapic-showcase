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

func TestFilterToPB_Empty(t *testing.T) {
	for _, test := range []struct {
		name string
		in   *harnesspb.FilterSpec
	}{
		{name: "nil", in: nil},
		{name: "empty", in: &harnesspb.FilterSpec{}},
		{name: "nil_inner_property_filter", in: &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: nil}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := filterToPB(test.in); got != nil {
				t.Errorf("filterToPB() = %v, want nil", got)
			}
		})
	}
}

func TestFilterToPB_PropertyFilter(t *testing.T) {
	want := &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
		Property: &pb.PropertyReference{Name: "done"},
		Op:       pb.PropertyFilter_EQUAL,
		Value:    &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: false}},
	}}}
	got := filterToPB(&harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
		Property: "done",
		Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL,
		Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: false}},
	}}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterToPB_CompositeFilterAnd(t *testing.T) {
	want := &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
		Op: pb.CompositeFilter_AND,
		Filters: []*pb.Filter{
			{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
				Property: &pb.PropertyReference{Name: "a"},
				Op:       pb.PropertyFilter_GREATER_THAN,
				Value:    &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
			}}},
		},
	}}}
	got := filterToPB(&harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{CompositeFilter: &harnesspb.CompositeFilterSpec{
		Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND,
		Filters: []*harnesspb.FilterSpec{
			{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
				Property: "a",
				Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN,
				Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 1}},
			}}},
		},
	}}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterToPB_CompositeFilterOr(t *testing.T) {
	want := &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
		Op: pb.CompositeFilter_OR,
		Filters: []*pb.Filter{
			{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
				Property: &pb.PropertyReference{Name: "b"},
				Op:       pb.PropertyFilter_IN,
				Value:    &pb.Value{ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "x"}}}}}},
			}}},
		},
	}}}
	got := filterToPB(&harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{CompositeFilter: &harnesspb.CompositeFilterSpec{
		Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_OR,
		Filters: []*harnesspb.FilterSpec{
			{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
				Property: "b",
				Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_IN,
				Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "x"}}}}}},
			}}},
		},
	}}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_Nil(t *testing.T) {
	if got := structuredQueryToPB(nil); got != nil {
		t.Errorf("structuredQueryToPB(nil) = %v, want nil", got)
	}
}

func TestStructuredQueryToPB_Empty(t *testing.T) {
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{})
	if diff := cmp.Diff(&pb.Query{}, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_SingleKindKeysOnly(t *testing.T) {
	want := &pb.Query{
		Kind:       []*pb.KindExpression{{Name: "Task"}},
		Projection: []*pb.Projection{{Property: &pb.PropertyReference{Name: "__key__"}}},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind:        "Task",
		KeysOnly:    true,
		Projections: []string{"ignored"},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_DistinctOnAndSingleFilter(t *testing.T) {
	want := &pb.Query{
		Kind:       []*pb.KindExpression{{Name: "Task"}},
		DistinctOn: []*pb.PropertyReference{{Name: "tag"}},
		Order:      []*pb.PropertyOrder{{Property: &pb.PropertyReference{Name: "created"}, Direction: pb.PropertyOrder_ASCENDING}},
		Filter: &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
			Property: &pb.PropertyReference{Name: "done"},
			Op:       pb.PropertyFilter_EQUAL,
			Value:    &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: false}},
		}}},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind:       "Task",
		DistinctOn: []string{"tag"},
		Orders:     []*harnesspb.OrderSpec{{Property: "created", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_ASCENDING}},
		Filter: &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_PropertyFilter{PropertyFilter: &harnesspb.PropertyFilterSpec{
			Property: "done",
			Op:       harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL,
			Value:    &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: false}},
		}}},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_AncestorOnlyAndCursors(t *testing.T) {
	want := &pb.Query{
		Kind:        []*pb.KindExpression{{Name: "Task"}},
		StartCursor: []byte("start"),
		EndCursor:   []byte("end"),
		Filter: &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
			Property: &pb.PropertyReference{Name: "__key__"},
			Op:       pb.PropertyFilter_HAS_ANCESTOR,
			Value:    &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "User", IdType: &pb.Key_PathElement_Name{Name: "u1"}}}}}},
		}}},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind:        "Task",
		AncestorKey: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "User", IdType: &harnesspb.PathElementSpec_Name{Name: "u1"}}}},
		StartCursor: []byte("start"),
		EndCursor:   []byte("end"),
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_FullQueryWithAncestorAndVector(t *testing.T) {
	want := &pb.Query{
		Kind:       []*pb.KindExpression{{Name: "Task"}, {Name: "Note"}},
		Projection: []*pb.Projection{{Property: &pb.PropertyReference{Name: "title"}}},
		DistinctOn: []*pb.PropertyReference{{Name: "title"}},
		Filter: &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
			Op: pb.CompositeFilter_AND,
			Filters: []*pb.Filter{
				{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
					Property: &pb.PropertyReference{Name: "done"},
					Op:       pb.PropertyFilter_EQUAL,
					Value:    &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: false}},
				}}},
				{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
					Property: &pb.PropertyReference{Name: "__key__"},
					Op:       pb.PropertyFilter_HAS_ANCESTOR,
					Value:    &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "User", IdType: &pb.Key_PathElement_Name{Name: "u1"}}}}}},
				}}},
			},
		}}},
		Order:  []*pb.PropertyOrder{{Property: &pb.PropertyReference{Name: "created"}, Direction: pb.PropertyOrder_DESCENDING}},
		Limit:  wrapperspb.Int32(10),
		Offset: -2,
		FindNearest: &pb.FindNearest{
			VectorProperty: &pb.PropertyReference{Name: "emb"},
			QueryVector: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
					"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
						Values: []*pb.Value{
							{ValueType: &pb.Value_DoubleValue{DoubleValue: 1}},
							{ValueType: &pb.Value_DoubleValue{DoubleValue: 0}},
						},
					}}},
				},
			}}},
			DistanceMeasure:        pb.FindNearest_COSINE,
			Limit:                  wrapperspb.Int32(5),
			DistanceThreshold:      wrapperspb.Double(0.75),
			DistanceResultProperty: "dist",
		},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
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
		Limit:       new(int32(10)),
		Offset:      new(int32(-2)),
		FindNearest: &harnesspb.FindNearestSpec{
			VectorProperty:         "emb",
			QueryVector:            &harnesspb.VectorSpec{Elements: []float64{1, 0}},
			DistanceMeasure:        harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_COSINE,
			Limit:                  new(int32(5)),
			DistanceThreshold:      new(0.75),
			DistanceResultProperty: "dist",
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_FindNearestEuclidean(t *testing.T) {
	want := &pb.Query{
		Kind: []*pb.KindExpression{{Name: "Doc"}},
		FindNearest: &pb.FindNearest{
			VectorProperty: &pb.PropertyReference{Name: "emb"},
			QueryVector: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
					"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
						Values: []*pb.Value{{ValueType: &pb.Value_DoubleValue{DoubleValue: 2}}},
					}}},
				},
			}}},
			DistanceMeasure: pb.FindNearest_EUCLIDEAN,
		},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind: "Doc",
		FindNearest: &harnesspb.FindNearestSpec{
			VectorProperty:  "emb",
			QueryVector:     &harnesspb.VectorSpec{Elements: []float64{2}},
			DistanceMeasure: harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_EUCLIDEAN,
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredQueryToPB_FindNearestDotProduct(t *testing.T) {
	want := &pb.Query{
		Kind: []*pb.KindExpression{{Name: "Doc"}},
		FindNearest: &pb.FindNearest{
			VectorProperty: &pb.PropertyReference{Name: "emb"},
			QueryVector: &pb.Value{ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{
				Properties: map[string]*pb.Value{
					"__type__": {ValueType: &pb.Value_StringValue{StringValue: "__vector__"}},
					"value": {ValueType: &pb.Value_ArrayValue{ArrayValue: &pb.ArrayValue{
						Values: []*pb.Value{{ValueType: &pb.Value_DoubleValue{DoubleValue: 3}}},
					}}},
				},
			}}},
			DistanceMeasure: pb.FindNearest_DOT_PRODUCT,
		},
	}
	got := structuredQueryToPB(&harnesspb.StructuredQuerySpec{
		Kind: "Doc",
		FindNearest: &harnesspb.FindNearestSpec{
			VectorProperty:  "emb",
			QueryVector:     &harnesspb.VectorSpec{Elements: []float64{3}},
			DistanceMeasure: harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_DOT_PRODUCT,
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

var propertyFilterOpMap = map[harnesspb.PropertyFilterOp]pb.PropertyFilter_Operator{
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN:             pb.PropertyFilter_LESS_THAN,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN_OR_EQUAL:    pb.PropertyFilter_LESS_THAN_OR_EQUAL,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN:          pb.PropertyFilter_GREATER_THAN,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN_OR_EQUAL: pb.PropertyFilter_GREATER_THAN_OR_EQUAL,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL:                 pb.PropertyFilter_EQUAL,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_IN:                    pb.PropertyFilter_IN,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_EQUAL:             pb.PropertyFilter_NOT_EQUAL,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_HAS_ANCESTOR:          pb.PropertyFilter_HAS_ANCESTOR,
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_IN:                pb.PropertyFilter_NOT_IN,
}

func compositeFilterOpToPB(op harnesspb.CompositeFilterOp) pb.CompositeFilter_Operator {
	switch op {
	case harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND:
		return pb.CompositeFilter_AND
	case harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_OR:
		return pb.CompositeFilter_OR
	default:
		return pb.CompositeFilter_OPERATOR_UNSPECIFIED
	}
}

func orderDirectionToPB(d harnesspb.OrderDirection) pb.PropertyOrder_Direction {
	switch d {
	case harnesspb.OrderDirection_ORDER_DIRECTION_ASCENDING:
		return pb.PropertyOrder_ASCENDING
	case harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING:
		return pb.PropertyOrder_DESCENDING
	default:
		return pb.PropertyOrder_DIRECTION_UNSPECIFIED
	}
}

func distanceMeasureToPB(dm harnesspb.DistanceMeasureSpec) pb.FindNearest_DistanceMeasure {
	switch dm {
	case harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_EUCLIDEAN:
		return pb.FindNearest_EUCLIDEAN
	case harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_COSINE:
		return pb.FindNearest_COSINE
	case harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_DOT_PRODUCT:
		return pb.FindNearest_DOT_PRODUCT
	default:
		return pb.FindNearest_DISTANCE_MEASURE_UNSPECIFIED
	}
}

func filterToPB(f *harnesspb.FilterSpec) *pb.Filter {
	if f == nil {
		return nil
	}
	switch ft := f.FilterType.(type) {
	case *harnesspb.FilterSpec_PropertyFilter:
		if ft.PropertyFilter == nil {
			return nil
		}
		return &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
			Property: &pb.PropertyReference{Name: ft.PropertyFilter.Property},
			Op:       propertyFilterOpMap[ft.PropertyFilter.Op],
			Value:    valueToPB(ft.PropertyFilter.Value),
		}}}
	case *harnesspb.FilterSpec_CompositeFilter:
		if ft.CompositeFilter == nil {
			return nil
		}
		children := make([]*pb.Filter, 0, len(ft.CompositeFilter.Filters))
		for _, c := range ft.CompositeFilter.Filters {
			children = append(children, filterToPB(c))
		}
		return &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
			Op:      compositeFilterOpToPB(ft.CompositeFilter.Op),
			Filters: children,
		}}}
	}
	return nil
}

func structuredQueryToPB(q *harnesspb.StructuredQuerySpec) *pb.Query {
	if q == nil {
		return nil
	}
	out := &pb.Query{StartCursor: q.StartCursor, EndCursor: q.EndCursor}
	switch {
	case len(q.Kinds) > 0:
		for _, k := range q.Kinds {
			out.Kind = append(out.Kind, &pb.KindExpression{Name: k})
		}
	case q.Kind != "":
		out.Kind = []*pb.KindExpression{{Name: q.Kind}}
	}
	if q.KeysOnly {
		out.Projection = []*pb.Projection{{Property: &pb.PropertyReference{Name: "__key__"}}}
	} else {
		for _, p := range q.Projections {
			out.Projection = append(out.Projection, &pb.Projection{Property: &pb.PropertyReference{Name: p}})
		}
		distinctList := q.DistinctOn
		if q.Distinct {
			distinctList = q.Projections
		}
		for _, d := range distinctList {
			out.DistinctOn = append(out.DistinctOn, &pb.PropertyReference{Name: d})
		}
	}
	var filters []*pb.Filter
	if q.Filter != nil {
		filters = append(filters, filterToPB(q.Filter))
	}
	if q.AncestorKey != nil {
		filters = append(filters, &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
			Property: &pb.PropertyReference{Name: "__key__"},
			Op:       pb.PropertyFilter_HAS_ANCESTOR,
			Value:    &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: keyToPB(q.AncestorKey)}},
		}}})
	}
	switch {
	case len(filters) == 1:
		out.Filter = filters[0]
	case len(filters) > 1:
		out.Filter = &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
			Op: pb.CompositeFilter_AND, Filters: filters,
		}}}
	}
	for _, o := range q.Orders {
		out.Order = append(out.Order, &pb.PropertyOrder{
			Property:  &pb.PropertyReference{Name: o.Property},
			Direction: orderDirectionToPB(o.Direction),
		})
	}
	if q.Limit != nil {
		out.Limit = wrapperspb.Int32(q.GetLimit())
	}
	if q.Offset != nil {
		out.Offset = q.GetOffset()
	}
	if q.FindNearest != nil {
		fn := &pb.FindNearest{
			VectorProperty: &pb.PropertyReference{Name: q.FindNearest.VectorProperty},
			QueryVector: valueToPB(&harnesspb.ValueSpec{
				ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: q.FindNearest.QueryVector},
			}),
			DistanceMeasure:        distanceMeasureToPB(q.FindNearest.DistanceMeasure),
			DistanceResultProperty: q.FindNearest.DistanceResultProperty,
		}
		if q.FindNearest.Limit != nil {
			fn.Limit = wrapperspb.Int32(q.FindNearest.GetLimit())
		}
		if q.FindNearest.DistanceThreshold != nil {
			fn.DistanceThreshold = wrapperspb.Double(q.FindNearest.GetDistanceThreshold())
		}
		out.FindNearest = fn
	}
	return out
}
