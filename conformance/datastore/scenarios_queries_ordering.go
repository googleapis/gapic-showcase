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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func queryOrderingScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryKeysOnlyOrderLimitOffset",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := absStrKey("p1", "", "", "Task", "k1")
				sc, ec := []byte("start-c"), []byte("end-c")
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						q := req.(*pb.RunQueryRequest).GetQuery()
						if len(q.Projection) != 1 || q.Projection[0].Property.GetName() != "__key__" ||
							len(q.Order) != 2 || q.Order[0].Property.GetName() != "priority" || q.Order[0].Direction != pb.PropertyOrder_DESCENDING ||
							q.Order[1].Property.GetName() != "created" || q.Order[1].Direction != pb.PropertyOrder_ASCENDING ||
							q.GetLimit().GetValue() != 5 || q.Offset != 2 ||
							!bytes.Equal(q.StartCursor, sc) || !bytes.Equal(q.EndCursor, ec) {
							return fmt.Errorf("unexpected ordered keys-only query: %+v", q)
						}
						return nil
					},
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_KEY_ONLY,
							SkippedResults:   2,
							EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(k)}}},
							MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
						},
					},
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{
							Kind:        "Task",
							KeysOnly:    true,
							Orders:      []*harnesspb.OrderSpec{{Property: "priority", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_DESCENDING}, {Property: "created", Direction: harnesspb.OrderDirection_ORDER_DIRECTION_ASCENDING}},
							Limit:       int32Ptr(5),
							Offset:      int32Ptr(2),
							StartCursor: sc,
							EndCursor:   ec,
						},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				if len(qr.Keys) != 1 || len(qr.Entities) != 0 {
					return fmt.Errorf("expected 1 key and 0 entities, got keys=%d entities=%d", len(qr.Keys), len(qr.Entities))
				}
				return AssertHarnessKeyEqual(qr.Keys[0], k)
			},
		},
		{
			Name:     "QueryNegativeOffsetPassThrough",
			Category: "queries",
			SpecRef:  "Spec §2.5, §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						if req.(*pb.RunQueryRequest).GetQuery().GetOffset() != -3 {
							return fmt.Errorf("expected negative offset -3 on wire, got %d", req.(*pb.RunQueryRequest).GetQuery().GetOffset())
						}
						return nil
					},
					Err: status.Error(codes.InvalidArgument, "negative offset"),
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Offset: int32Ptr(-3)},
					},
				})
				if err != nil {
					return err
				}
				return AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT)
			},
		},
		{
			Name:     "QueryReadPropertyMask",
			Category: "queries",
			SpecRef:  "Spec §6.3, §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						pm := req.(*pb.RunQueryRequest).GetPropertyMask()
						if pm == nil || len(pm.Paths) != 2 || pm.Paths[0] != "title" || pm.Paths[1] != "meta.author" {
							return fmt.Errorf("expected PropertyMask [title, meta.author], got %+v", pm)
						}
						return nil
					},
					Resp: noMoreResultsResp(),
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
					PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"title", "meta.author"}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr.Error, "RunQuery(PropertyMask)")
			},
		},
	}
}
