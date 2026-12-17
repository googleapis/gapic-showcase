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
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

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

// FilterToPB converts a harness FilterSpec into a wire datastorepb.Filter.
func FilterToPB(f *harnesspb.FilterSpec) *pb.Filter {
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
			Value:    ValueToPB(ft.PropertyFilter.Value),
		}}}
	case *harnesspb.FilterSpec_CompositeFilter:
		if ft.CompositeFilter == nil {
			return nil
		}
		children := make([]*pb.Filter, 0, len(ft.CompositeFilter.Filters))
		for _, c := range ft.CompositeFilter.Filters {
			children = append(children, FilterToPB(c))
		}
		return &pb.Filter{FilterType: &pb.Filter_CompositeFilter{CompositeFilter: &pb.CompositeFilter{
			Op:      compositeFilterOpToPB(ft.CompositeFilter.Op),
			Filters: children,
		}}}
	}
	return nil
}

// StructuredQueryToPB converts a harness StructuredQuerySpec into a wire datastorepb.Query.
func StructuredQueryToPB(q *harnesspb.StructuredQuerySpec) *pb.Query {
	if q == nil {
		return nil
	}
	out := &pb.Query{StartCursor: q.StartCursor, EndCursor: q.EndCursor}
	if len(q.Kinds) > 0 {
		for _, k := range q.Kinds {
			out.Kind = append(out.Kind, &pb.KindExpression{Name: k})
		}
	} else if q.Kind != "" {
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
		filters = append(filters, FilterToPB(q.Filter))
	}
	if q.AncestorKey != nil {
		filters = append(filters, &pb.Filter{FilterType: &pb.Filter_PropertyFilter{PropertyFilter: &pb.PropertyFilter{
			Property: &pb.PropertyReference{Name: "__key__"},
			Op:       pb.PropertyFilter_HAS_ANCESTOR,
			Value:    &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: KeyToPB(q.AncestorKey)}},
		}}})
	}
	if len(filters) == 1 {
		out.Filter = filters[0]
	} else if len(filters) > 1 {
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
			QueryVector: ValueToPB(&harnesspb.ValueSpec{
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
