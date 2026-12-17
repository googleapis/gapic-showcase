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
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func queryAggregationScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryAggregationsCountSumAvg",
			Category: "queries",
			SpecRef:  "Spec §10.1, §10.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rt := timestamppb.New(time.Unix(1700002000, 0).UTC())
				env.Server.Expect(
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							r := req.(*pb.RunAggregationQueryRequest)
							aggs := r.GetAggregationQuery().GetAggregations()
							if r.GetReadOptions().GetReadConsistency() != pb.ReadOptions_EVENTUAL || len(aggs) != 3 ||
								aggs[0].GetCount() == nil || aggs[1].GetSum().GetProperty().GetName() != "n" ||
								aggs[2].GetAvg().GetProperty().GetName() != "n" {
								return fmt.Errorf("unexpected aggregation eventual request: %+v", r)
							}
							return nil
						},
						Resp: &pb.RunAggregationQueryResponse{
							Batch: &pb.AggregationResultBatch{
								AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{
									"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 4}},
									"s": {ValueType: &pb.Value_IntegerValue{IntegerValue: 20}},
									"a": {ValueType: &pb.Value_DoubleValue{DoubleValue: 5.0}},
								}}},
							},
						},
					},
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.RunAggregationQueryRequest).GetReadOptions().GetReadTime().AsTime() != rt.AsTime() {
								return fmt.Errorf("expected read_time %v", rt)
							}
							return nil
						},
						Resp: &pb.RunAggregationQueryResponse{
							Batch: &pb.AggregationResultBatch{
								AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{
									"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
								}}},
							},
						},
					},
				)

				aggs := []*harnesspb.AggregationSpec{
					{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"},
					{Op: harnesspb.AggregationOp_AGGREGATION_OP_SUM, Alias: "s", Property: "n"},
					{Op: harnesspb.AggregationOp_AGGREGATION_OP_AVG, Alias: "a", Property: "n"},
				}
				r1, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId: cid, BaseQuery: &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: aggs, ReadSpec: &harnesspb.ReadSpec{ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL},
				})
				if err != nil || CheckNoError(r1.Error, "RunAggregation(eventual)") != nil {
					return fmt.Errorf("eventual agg failed: %v / %v", err, r1.GetError())
				}
				if r1.Results["c"].GetIntegerValue() != 4 || r1.Results["s"].GetIntegerValue() != 20 || r1.Results["a"].GetDoubleValue() != 5.0 {
					return fmt.Errorf("unexpected agg results: %+v", r1.Results)
				}

				r2, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId: cid, BaseQuery: &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: aggs[:1], ReadSpec: &harnesspb.ReadSpec{ReadTime: rt},
				})
				if err != nil {
					return err
				}
				return CheckNoError(r2.Error, "RunAggregation(read_time)")
			},
		},
		{
			Name:     "QueryAggregationCountUpTo",
			Category: "queries",
			SpecRef:  "Spec §10.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "RunAggregationQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						aggs := req.(*pb.RunAggregationQueryRequest).GetAggregationQuery().GetAggregations()
						if len(aggs) != 1 || aggs[0].GetCount().GetUpTo().GetValue() != 500 || aggs[0].Alias != "capped" {
							return fmt.Errorf("expected count(up_to=500), got %+v", aggs)
						}
						return nil
					},
					Resp: &pb.RunAggregationQueryResponse{
						Batch: &pb.AggregationResultBatch{
							AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{
								"capped": {ValueType: &pb.Value_IntegerValue{IntegerValue: 500}},
							}}},
						},
					},
				})

				r, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId:     cid,
					BaseQuery:    &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "capped", UpTo: int64Ptr(500)}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(r.Error, "RunAggregation(up_to)"); err != nil {
					return err
				}
				if r.Results["capped"].GetIntegerValue() != 500 {
					return fmt.Errorf("expected capped=500, got %+v", r.Results)
				}
				return nil
			},
		},
	}
}
