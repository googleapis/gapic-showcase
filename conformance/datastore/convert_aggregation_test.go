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

func TestAggregationsAndMoreResultsConverters(t *testing.T) {
	upTo := int64(100)
	got := AggregationsToPB([]*harnesspb.AggregationSpec{
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "cnt", UpTo: &upTo},
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_SUM, Alias: "total", Property: "score"},
		{Op: harnesspb.AggregationOp_AGGREGATION_OP_AVG, Alias: "mean", Property: "score"},
	})
	want := []*pb.AggregationQuery_Aggregation{
		{Alias: "cnt", Operator: &pb.AggregationQuery_Aggregation_Count_{Count: &pb.AggregationQuery_Aggregation_Count{UpTo: wrapperspb.Int64(100)}}},
		{Alias: "total", Operator: &pb.AggregationQuery_Aggregation_Sum_{Sum: &pb.AggregationQuery_Aggregation_Sum{Property: &pb.PropertyReference{Name: "score"}}}},
		{Alias: "mean", Operator: &pb.AggregationQuery_Aggregation_Avg_{Avg: &pb.AggregationQuery_Aggregation_Avg{Property: &pb.PropertyReference{Name: "score"}}}},
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Fatalf("AggregationsToPB mismatch (-want +got):\n%s", diff)
	}

	if MoreResultsTypeFromPB(pb.QueryResultBatch_NO_MORE_RESULTS) != harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NO_MORE_RESULTS {
		t.Fatal("NO_MORE_RESULTS mismatch")
	}
	if MoreResultsTypeFromPB(pb.QueryResultBatch_MORE_RESULTS_TYPE_UNSPECIFIED) != harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_UNSPECIFIED {
		t.Fatal("UNSPECIFIED mismatch")
	}
}
