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

// AggregationsToPB converts harness AggregationSpecs into wire datastorepb Aggregations.
func AggregationsToPB(aggs []*harnesspb.AggregationSpec) []*pb.AggregationQuery_Aggregation {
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

// MoreResultsTypeFromPB converts a wire QueryResultBatch_MoreResultsType into harnesspb.MoreResultsTypeSpec.
func MoreResultsTypeFromPB(m pb.QueryResultBatch_MoreResultsType) harnesspb.MoreResultsTypeSpec {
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
