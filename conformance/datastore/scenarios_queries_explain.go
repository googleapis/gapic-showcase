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
	"context"
	"fmt"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func queryExplainScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryExplainPlanOnlyAndAnalyze",
			Category: "queries",
			SpecRef:  "Spec §11.1, §11.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := func(name string) *pb.Key { return KeyToPB(absStrKey("p1", "", "", "Task", name)) }
				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if eo := req.(*pb.RunQueryRequest).GetExplainOptions(); eo == nil || eo.Analyze {
								return fmt.Errorf("expected analyze=false ExplainOptions, got %+v", eo)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{ExplainMetrics: samplePlanMetrics(false)},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if !req.(*pb.RunQueryRequest).GetExplainOptions().GetAnalyze() {
								return fmt.Errorf("expected analyze=true on batch 1")
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k("e1")}}},
								EndCursor:        []byte("c1"),
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k("e2")}}},
								MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
							},
							ExplainMetrics: samplePlanMetrics(true),
						},
					},
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if !req.(*pb.RunAggregationQueryRequest).GetExplainOptions().GetAnalyze() {
								return fmt.Errorf("expected analyze=true on aggregation")
							}
							return nil
						},
						Resp: &pb.RunAggregationQueryResponse{
							Batch:          &pb.AggregationResultBatch{AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 2}}}}}},
							ExplainMetrics: samplePlanMetrics(true),
						},
					},
				)

				r1, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					ExplainOptions: &harnesspb.ExplainOptionsSpec{Analyze: false},
				})
				if err != nil || CheckNoError(r1.Error, "RunQuery(plan)") != nil {
					return fmt.Errorf("plan query failed: %v / %v", err, r1.GetError())
				}
				if r1.ExplainMetrics == nil || r1.ExplainMetrics.PlanSummary == nil || r1.ExplainMetrics.ExecutionStats != nil || len(r1.Entities) != 0 {
					return fmt.Errorf("expected plan-only metrics and 0 entities, got %+v", r1.ExplainMetrics)
				}

				r2, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					ExplainOptions: &harnesspb.ExplainOptionsSpec{Analyze: true},
				})
				if err != nil || CheckNoError(r2.Error, "RunQuery(analyze)") != nil {
					return fmt.Errorf("analyze query failed: %v / %v", err, r2.GetError())
				}
				if len(r2.Entities) != 2 || r2.ExplainMetrics.GetExecutionStats().GetReadOperations() != 4 {
					return fmt.Errorf("expected 2 entities and ReadOperations=4, got %d / %+v", len(r2.Entities), r2.ExplainMetrics)
				}

				r3, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId:       cid,
					BaseQuery:      &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations:   []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
					ExplainOptions: &harnesspb.ExplainOptionsSpec{Analyze: true},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(r3.Error, "RunAggregation(analyze)"); err != nil {
					return err
				}
				if r3.ExplainMetrics.GetExecutionStats().GetResultsReturned() != 2 {
					return fmt.Errorf("expected aggregation ExecutionStats, got %+v", r3.ExplainMetrics)
				}
				return nil
			},
		},
	}
}
