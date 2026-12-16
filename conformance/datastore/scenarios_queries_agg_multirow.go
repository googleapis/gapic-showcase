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
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func queryAggregationMultiRowScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryAggregationMultiRowAndReadTime",
			Category: "queries",
			SpecRef:  "Spec §10.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rt := timestamppb.New(time.Unix(1700003000, 0).UTC())
				env.Server.Expect(Expectation{
					Method: "RunAggregationQuery",
					Resp: &pb.RunAggregationQueryResponse{
						Batch: &pb.AggregationResultBatch{
							ReadTime: rt,
							AggregationResults: []*pb.AggregationResult{
								{AggregateProperties: map[string]*pb.Value{"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 10}}}},
								{AggregateProperties: map[string]*pb.Value{"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 20}}}},
							},
						},
					},
				})

				r, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId:     cid,
					BaseQuery:    &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(r.Error, "RunAggregation(multi-row)"); err != nil {
					return err
				}
				if len(r.Rows) != 2 || r.Rows[0].Properties["c"].GetIntegerValue() != 10 ||
					r.Rows[1].Properties["c"].GetIntegerValue() != 20 || r.ReadTime.AsTime() != rt.AsTime() {
					return fmt.Errorf("expected 2 rows and read_time %v, got rows=%+v rt=%v", rt, r.Rows, r.ReadTime)
				}
				return nil
			},
		},
	}
}
