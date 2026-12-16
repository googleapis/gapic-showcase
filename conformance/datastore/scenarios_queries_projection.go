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

func queryProjectionScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryProjectionAndDistinctOn",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if len(q.Projection) != 2 || len(q.DistinctOn) != 2 ||
								q.DistinctOn[0].Name != "a" || q.DistinctOn[1].Name != "b" {
								return fmt.Errorf("expected projection+distinct_on [a,b], got proj=%+v distinct=%+v", q.Projection, q.DistinctOn)
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if len(q.Projection) != 2 || len(q.DistinctOn) != 1 || q.DistinctOn[0].Name != "a" {
								return fmt.Errorf("expected projection [a,b] distinct_on [a], got proj=%+v distinct=%+v", q.Projection, q.DistinctOn)
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					},
				)

				qr1, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Projections: []string{"a", "b"}, Distinct: true},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr1.Error, "RunQuery(Distinct)"); err != nil {
					return err
				}

				qr2, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Projections: []string{"a", "b"}, DistinctOn: []string{"a"}},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr2.Error, "RunQuery(DistinctOn)")
			},
		},
		{
			Name:     "QueryProjectionKeylessEntity",
			Category: "queries",
			SpecRef:  "Spec §5.1, §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_PROJECTION,
							EntityResults: []*pb.EntityResult{{
								Entity: &pb.Entity{
									Properties: map[string]*pb.Value{"title": {ValueType: &pb.Value_StringValue{StringValue: "keyless"}}},
								},
							}},
							MoreResults: pb.QueryResultBatch_NO_MORE_RESULTS,
						},
					},
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Projections: []string{"title"}},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				if len(qr.Entities) != 1 || qr.Entities[0].Key != nil ||
					qr.Entities[0].Properties["title"].GetStringValue() != "keyless" {
					return fmt.Errorf("expected 1 keyless entity with title=keyless, got %+v", qr.Entities)
				}
				return nil
			},
		},
		{
			Name:     "QueryProjectionMeaning18RoundTripStripsMeaning",
			Category: "queries",
			SpecRef:  "Spec §5.3, §9.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := absStrKey("p1", "", "", "Task", "m18")
				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_PROJECTION,
								EntityResults: []*pb.EntityResult{{
									Entity: &pb.Entity{
										Key: KeyToPB(k),
										Properties: map[string]*pb.Value{
											"summary": {Meaning: 18, ValueType: &pb.Value_StringValue{StringValue: "short"}},
										},
									},
								}},
								MoreResults: pb.QueryResultBatch_NO_MORE_RESULTS,
							},
						},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							if up == nil {
								return fmt.Errorf("expected Upsert on round-trip writeback")
							}
							return AssertNoMeaning18(up)
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}},
					},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Projections: []string{"summary"}},
					},
					RoundTripUpsertResults: true,
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr.Error, "RunQuery(RoundTrip)")
			},
		},
	}
}
