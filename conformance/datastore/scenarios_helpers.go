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
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func strKey(kind, name string) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
		Path: []*harnesspb.PathElementSpec{{Kind: kind, IdType: &harnesspb.PathElementSpec_Name{Name: name}}},
	}
}

func intKey(kind string, id int64) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
		Path: []*harnesspb.PathElementSpec{{Kind: kind, IdType: &harnesspb.PathElementSpec_Id{Id: id}}},
	}
}

func incompleteKey(kind string) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_INCOMPLETE,
		Path: []*harnesspb.PathElementSpec{{Kind: kind}},
	}
}

func nsStrKey(ns, kind, name string) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
		PartitionId: &harnesspb.PartitionSpec{NamespaceId: ns},
		Path:        []*harnesspb.PathElementSpec{{Kind: kind, IdType: &harnesspb.PathElementSpec_Name{Name: name}}},
	}
}

func absStrKey(proj, db, ns, kind, name string) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: proj, DatabaseId: db, NamespaceId: ns},
		Path:        []*harnesspb.PathElementSpec{{Kind: kind, IdType: &harnesspb.PathElementSpec_Name{Name: name}}},
	}
}

func absIntKey(proj, db, ns, kind string, id int64) *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: proj, DatabaseId: db, NamespaceId: ns},
		Path:        []*harnesspb.PathElementSpec{{Kind: kind, IdType: &harnesspb.PathElementSpec_Id{Id: id}}},
	}
}

func strVal(s string) *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: s}}
}

func intVal(i int64) *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: i}}
}

func boolVal(b bool) *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: b}}
}

func dblVal(f float64) *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: f}}
}

func nullVal() *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}}
}

func keyVal(k *harnesspb.KeySpec) *harnesspb.ValueSpec {
	return &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_KeyValue{KeyValue: k}}
}

func propFilter(prop string, op harnesspb.PropertyFilterOp, val *harnesspb.ValueSpec) *harnesspb.FilterSpec {
	return &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_PropertyFilter{
		PropertyFilter: &harnesspb.PropertyFilterSpec{Property: prop, Op: op, Value: val},
	}}
}

func andFilter(filters ...*harnesspb.FilterSpec) *harnesspb.FilterSpec {
	return &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{
		CompositeFilter: &harnesspb.CompositeFilterSpec{Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_AND, Filters: filters},
	}}
}

func orFilter(filters ...*harnesspb.FilterSpec) *harnesspb.FilterSpec {
	return &harnesspb.FilterSpec{FilterType: &harnesspb.FilterSpec_CompositeFilter{
		CompositeFilter: &harnesspb.CompositeFilterSpec{Op: harnesspb.CompositeFilterOp_COMPOSITE_FILTER_OP_OR, Filters: filters},
	}}
}

func noMoreResultsResp(entities ...*pb.Entity) *pb.RunQueryResponse {
	res := make([]*pb.EntityResult, len(entities))
	for i, e := range entities {
		res[i] = &pb.EntityResult{Entity: e}
	}
	return &pb.RunQueryResponse{
		Batch: &pb.QueryResultBatch{
			EntityResultType: pb.EntityResult_FULL,
			EntityResults:    res,
			MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
		},
	}
}

func int32Ptr(v int32) *int32 { return &v }

func int64Ptr(v int64) *int64 { return &v }

func samplePlanMetrics(analyze bool) *pb.ExplainMetrics {
	idx, _ := structpb.NewStruct(map[string]any{"kind": "Task"})
	em := &pb.ExplainMetrics{PlanSummary: &pb.PlanSummary{IndexesUsed: []*structpb.Struct{idx}}}
	if analyze {
		em.ExecutionStats = &pb.ExecutionStats{
			ResultsReturned:   2,
			ExecutionDuration: durationpb.New(5 * time.Millisecond),
			ReadOperations:    4,
		}
	}
	return em
}
