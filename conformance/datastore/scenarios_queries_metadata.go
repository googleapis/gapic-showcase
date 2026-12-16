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
	"bytes"
	"context"
	"fmt"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func queryMetadataScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryResultEntityMetadataAndMoreResults",
			Category: "queries",
			SpecRef:  "Spec §9.3, §2.8",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rt := timestamppb.New(time.Unix(1700001000, 0).UTC())
				ct := timestamppb.New(time.Unix(1700000100, 0).UTC())
				ut := timestamppb.New(time.Unix(1700000200, 0).UTC())
				k1 := KeyToPB(absStrKey("p1", "", "", "Task", "qm1"))
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_FULL,
							EntityResults: []*pb.EntityResult{{
								Entity:     &pb.Entity{Key: k1},
								Version:    15,
								CreateTime: ct,
								UpdateTime: ut,
								Cursor:     []byte("ec1"),
							}},
							ReadTime:    rt,
							MoreResults: pb.QueryResultBatch_MORE_RESULTS_AFTER_LIMIT,
						},
					},
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Limit: int32Ptr(1)},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				if len(qr.EntityMetadata) != 1 || qr.ReadTime.AsTime() != rt.AsTime() ||
					qr.MoreResults != harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_LIMIT {
					return fmt.Errorf("unexpected query metadata: len=%d readTime=%v more=%v", len(qr.EntityMetadata), qr.ReadTime, qr.MoreResults)
				}
				em := qr.EntityMetadata[0]
				if em.Version != 15 || em.CreateTime.AsTime() != ct.AsTime() || em.UpdateTime.AsTime() != ut.AsTime() || !bytes.Equal(em.Cursor, []byte("ec1")) {
					return fmt.Errorf("unexpected EntityMetadata[0]: %+v", em)
				}
				return nil
			},
		},
		{
			Name:     "QueryUnknownOrUnspecifiedMoreResultsError",
			Category: "queries",
			SpecRef:  "Spec §2.8, §9.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := KeyToPB(absStrKey("p1", "", "", "Task", "u1"))
				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k}}},
								MoreResults:      pb.QueryResultBatch_MORE_RESULTS_TYPE_UNSPECIFIED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k}}},
								MoreResults:      pb.QueryResultBatch_MoreResultsType(99),
							},
						},
					},
				)

				for i, label := range []string{"UNSPECIFIED", "UNKNOWN(99)"} {
					qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
						ClientId: cid,
						QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
							StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
						},
					})
					if err != nil {
						return fmt.Errorf("part %d (%s): %w", i, label, err)
					}
					if err := AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE); err != nil {
						return fmt.Errorf("part %d (%s): %w", i, label, err)
					}
				}
				return nil
			},
		},
	}
}
