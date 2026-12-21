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

func TestAggregationsToPB_Nil(t *testing.T) {
	got := aggregationsToPB(nil)
	if diff := cmp.Diff([]*pb.AggregationQuery_Aggregation{}, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestAggregationsToPB_Empty(t *testing.T) {
	got := aggregationsToPB([]*harnesspb.AggregationSpec{})
	if diff := cmp.Diff([]*pb.AggregationQuery_Aggregation{}, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestAggregationsToPB_CountWithoutUpTo(t *testing.T) {
	want := []*pb.AggregationQuery_Aggregation{{
		Operator: &pb.AggregationQuery_Aggregation_Count_{Count: &pb.AggregationQuery_Aggregation_Count{}},
	}}
	got := aggregationsToPB([]*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT}})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestAggregationsToPB_CountSumAvg(t *testing.T) {
	want := []*pb.AggregationQuery_Aggregation{
		{Alias: "cnt", Operator: &pb.AggregationQuery_Aggregation_Count_{Count: &pb.AggregationQuery_Aggregation_Count{UpTo: wrapperspb.Int64(100)}}},
		{Alias: "total", Operator: &pb.AggregationQuery_Aggregation_Sum_{Sum: &pb.AggregationQuery_Aggregation_Sum{Property: &pb.PropertyReference{Name: "score"}}}},
		{Alias: "mean", Operator: &pb.AggregationQuery_Aggregation_Avg_{Avg: &pb.AggregationQuery_Aggregation_Avg{Property: &pb.PropertyReference{Name: "score"}}}},
	}
	got := aggregationsToPB([]*harnesspb.AggregationSpec{
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "cnt", UpTo: new(int64(100))},
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_SUM, Alias: "total", Property: "score"},
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_AVG, Alias: "mean", Property: "score"},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestMoreResultsTypeFromPB(t *testing.T) {
	for _, test := range []struct {
		name string
		in   pb.QueryResultBatch_MoreResultsType
		want harnesspb.MoreResultsTypeSpec
	}{
		{name: "not_finished", in: pb.QueryResultBatch_NOT_FINISHED, want: harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NOT_FINISHED},
		{name: "after_limit", in: pb.QueryResultBatch_MORE_RESULTS_AFTER_LIMIT, want: harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_LIMIT},
		{name: "after_cursor", in: pb.QueryResultBatch_MORE_RESULTS_AFTER_CURSOR, want: harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_CURSOR},
		{name: "no_more_results", in: pb.QueryResultBatch_NO_MORE_RESULTS, want: harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NO_MORE_RESULTS},
		{name: "unspecified", in: pb.QueryResultBatch_MORE_RESULTS_TYPE_UNSPECIFIED, want: harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_UNSPECIFIED},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := moreResultsTypeFromPB(test.in); got != test.want {
				t.Errorf("moreResultsTypeFromPB(%v) = %v, want %v", test.in, got, test.want)
			}
		})
	}
}

func aggregationsToPB(aggs []*harnesspb.AggregationSpec) []*pb.AggregationQuery_Aggregation {
	out := make([]*pb.AggregationQuery_Aggregation, 0, len(aggs))
	for _, a := range aggs {
		pba := &pb.AggregationQuery_Aggregation{Alias: a.Alias}
		switch a.Op {
		case harnesspb.AggregationOp_AGGREGATION_OP_COUNT:
			cnt := &pb.AggregationQuery_Aggregation_Count{}
			if a.UpTo != nil {
				cnt.UpTo = wrapperspb.Int64(a.GetUpTo())
			}
			pba.Operator = &pb.AggregationQuery_Aggregation_Count_{Count: cnt}
		case harnesspb.AggregationOp_AGGREGATION_OP_SUM:
			pba.Operator = &pb.AggregationQuery_Aggregation_Sum_{
				Sum: &pb.AggregationQuery_Aggregation_Sum{
					Property: &pb.PropertyReference{Name: a.Property},
				},
			}
		case harnesspb.AggregationOp_AGGREGATION_OP_AVG:
			pba.Operator = &pb.AggregationQuery_Aggregation_Avg_{
				Avg: &pb.AggregationQuery_Aggregation_Avg{
					Property: &pb.PropertyReference{Name: a.Property},
				},
			}
		}
		out = append(out, pba)
	}
	return out
}

func moreResultsTypeFromPB(m pb.QueryResultBatch_MoreResultsType) harnesspb.MoreResultsTypeSpec {
	switch m {
	case pb.QueryResultBatch_NOT_FINISHED:
		return harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NOT_FINISHED
	case pb.QueryResultBatch_MORE_RESULTS_AFTER_LIMIT:
		return harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_LIMIT
	case pb.QueryResultBatch_MORE_RESULTS_AFTER_CURSOR:
		return harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_CURSOR
	case pb.QueryResultBatch_NO_MORE_RESULTS:
		return harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NO_MORE_RESULTS
	default:
		return harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_UNSPECIFIED
	}
}
