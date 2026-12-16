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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func queryExplainErrorScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryExplainBeforeDoneClientStateError",
			Category: "queries",
			SpecRef:  "Spec §11.2, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1 := KeyToPB(absStrKey("p1", "", "", "Task", "eb1"))
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_FULL,
							EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k1}}},
							EndCursor:        []byte("ec1"),
							MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
						},
					},
				})
				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
					ExplainOptions:         &harnesspb.ExplainOptionsSpec{Analyze: true},
					CheckExplainBeforeDone: true,
				})
				if err != nil {
					return err
				}
				return AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE)
			},
		},
		{
			Name:     "QueryExplainMetricsPreExhaustion",
			Category: "queries",
			SpecRef:  "Spec §11.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := func(name string) *pb.Key { return KeyToPB(absStrKey("p1", "", "", "Task", name)) }
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_FULL,
							EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k("p1")}}, {Entity: &pb.Entity{Key: k("p2")}}},
							MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
						},
						ExplainMetrics: samplePlanMetrics(true),
					},
				})
				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
					ExplainOptions:         &harnesspb.ExplainOptionsSpec{Analyze: true},
					CheckExplainBeforeDone: true,
				})
				if err != nil {
					return err
				}
				return AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE)
			},
		},
	}
}
