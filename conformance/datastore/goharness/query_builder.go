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
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

var filterOpMap = map[harnesspb.PropertyFilterOp]string{
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN:             "<",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN_OR_EQUAL:    "<=",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN:          ">",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN_OR_EQUAL: ">=",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL:                 "=",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_EQUAL:             "!=",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_IN:                    "in",
	harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_IN:                "not-in",
}

func queryFromSpec(entry *clientEntry, sq *harnesspb.StructuredQuerySpec, namespace string, rs *harnesspb.ReadSpec, tx *ds.Transaction) (*ds.Query, bool, error) {
	if sq == nil {
		return nil, false, errors.New("missing structured_query")
	}
	if sq.FindNearest != nil {
		return nil, false, fmt.Errorf("%w: cloud.google.com/go/datastore does not support FindNearest vector search", errFeatureNotImplemented)
	}
	if len(sq.Kinds) > 1 {
		return nil, false, fmt.Errorf("%w: cloud.google.com/go/datastore does not support multi-kind queries", errFeatureNotImplemented)
	}
	kind := sq.Kind
	if len(sq.Kinds) == 1 {
		kind = sq.Kinds[0]
	}

	q := ds.NewQuery(kind)
	if namespace != "" {
		q = q.Namespace(namespace)
	}
	if sq.AncestorKey != nil {
		ak, err := keyFromSpec(entry, sq.AncestorKey, "")
		if err != nil {
			return nil, false, err
		}
		q = q.Ancestor(ak)
	}
	if rs != nil && rs.ReadConsistency == harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL {
		q = q.EventualConsistency()
	}
	if tx != nil {
		q = q.Transaction(tx)
	}
	if sq.Filter != nil {
		ef, err := filterFromSpec(entry, sq.Filter)
		if err != nil {
			return nil, false, err
		}
		q = q.FilterEntity(ef)
	}
	switch {
	case sq.KeysOnly:
		q = q.KeysOnly()
	default:
		if len(sq.Projections) > 0 {
			q = q.Project(sq.Projections...)
		}
		if sq.Distinct {
			q = q.Distinct()
		}
		if len(sq.DistinctOn) > 0 {
			q = q.DistinctOn(sq.DistinctOn...)
		}
	}
	for _, o := range sq.Orders {
		prop := o.Property
		if o.Direction == harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING {
			prop = "-" + o.Property
		}
		q = q.Order(prop)
	}
	if sq.Limit != nil {
		q = q.Limit(int(sq.GetLimit()))
	}
	if sq.Offset != nil {
		q = q.Offset(int(sq.GetOffset()))
	}
	if len(sq.StartCursor) > 0 {
		c, err := cursorFromBytes(sq.StartCursor)
		if err != nil {
			return nil, false, err
		}
		q = q.Start(c)
	}
	if len(sq.EndCursor) > 0 {
		c, err := cursorFromBytes(sq.EndCursor)
		if err != nil {
			return nil, false, err
		}
		q = q.End(c)
	}
	return q, sq.KeysOnly, nil
}

func filterFromSpec(entry *clientEntry, f *harnesspb.FilterSpec) (ds.EntityFilter, error) {
	switch ft := f.FilterType.(type) {
	case *harnesspb.FilterSpec_PropertyFilter:
		pf := ft.PropertyFilter
		val, err := valueFromSpec(entry, pf.Value, "")
		if err != nil {
			return nil, err
		}
		opStr, ok := filterOpMap[pf.Op]
		if !ok {
			return nil, fmt.Errorf("unsupported filter op %v", pf.Op)
		}
		return ds.PropertyFilter{FieldName: pf.Property, Operator: opStr, Value: val}, nil
	case *harnesspb.FilterSpec_CompositeFilter:
		cf := ft.CompositeFilter
		children := make([]ds.EntityFilter, 0, len(cf.Filters))
		for _, c := range cf.Filters {
			child, err := filterFromSpec(entry, c)
			if err != nil {
				return nil, err
			}
			children = append(children, child)
		}
		switch cf.Op {
		case harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND:
			return ds.AndFilter{Filters: children}, nil
		case harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_OR:
			return ds.OrFilter{Filters: children}, nil
		default:
			return nil, fmt.Errorf("unsupported composite filter op %v", cf.Op)
		}
	default:
		return nil, errors.New("empty FilterSpec")
	}
}

func aggregationQueryFromSpec(base *ds.Query, aggs []*harnesspb.AggregationSpec) (*ds.AggregationQuery, error) {
	aq := base.NewAggregationQuery()
	for _, a := range aggs {
		if a.UpTo != nil {
			return nil, fmt.Errorf("%w: cloud.google.com/go/datastore does not support Count UpTo", errFeatureNotImplemented)
		}
		switch a.Op {
		case harnesspb.AggregationOp_AGGREGATION_OP_COUNT:
			aq = aq.WithCount(a.Alias)
		case harnesspb.AggregationOp_AGGREGATION_OP_SUM:
			aq = aq.WithSum(a.Property, a.Alias)
		case harnesspb.AggregationOp_AGGREGATION_OP_AVG:
			aq = aq.WithAvg(a.Property, a.Alias)
		}
	}
	return aq, nil
}

func cursorFromBytes(b []byte) (ds.Cursor, error) {
	if len(b) == 0 {
		return ds.Cursor{}, nil
	}
	enc := strings.TrimRight(base64.URLEncoding.EncodeToString(b), "=")
	return ds.DecodeCursor(enc)
}

func cursorToBytes(c ds.Cursor) ([]byte, error) {
	s := c.String()
	if s == "" {
		return nil, nil
	}
	if m := len(s) % 4; m != 0 {
		s += strings.Repeat("=", 4-m)
	}
	return base64.URLEncoding.DecodeString(s)
}
