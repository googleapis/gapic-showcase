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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

func recoveryBatches() (*pb.RunQueryResponse, *pb.RunQueryResponse) {
	k := func(name string) *pb.Key { return KeyToPB(absStrKey("p1", "", "", "Task", name)) }
	b1 := &pb.RunQueryResponse{
		Batch: &pb.QueryResultBatch{
			EntityResultType: pb.EntityResult_FULL,
			EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k("r1")}, Cursor: []byte("c1")}},
			EndCursor:        []byte("ec1"),
			MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
		},
	}
	b2 := &pb.RunQueryResponse{
		Batch: &pb.QueryResultBatch{
			EntityResultType: pb.EntityResult_FULL,
			EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k("r2")}, Cursor: []byte("c2")}},
			MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
		},
	}
	return b1, b2
}

func queryRecoveryScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryMultiBatchTransientRecovery",
			Category: "queries",
			SpecRef:  "Spec §2.7, §9.3, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClientWithPolicy(ctx, "p1", "", "", &harnesspb.ClientPolicySpec{
					MaxRpcAttempts: int32Ptr(3),
					InitialBackoff: durationpb.New(time.Millisecond),
				})
				if err != nil {
					return err
				}
				defer cleanup()

				b1, b2 := recoveryBatches()
				env.Server.Expect(
					Expectation{Method: "RunQuery", Resp: b1},
					Expectation{Method: "RunQuery", Err: status.Error(codes.Unavailable, "transient batch 2")},
					Expectation{Method: "RunQuery", Resp: b2},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery(recovery)"); err != nil {
					return err
				}
				if len(qr.Entities) != 2 {
					return fmt.Errorf("expected 2 entities after batch 2 recovery, got %d", len(qr.Entities))
				}
				return nil
			},
		},
		{
			Name:     "QueryTerminalErrorStickyNext",
			Category: "queries",
			SpecRef:  "Spec §2.8, §9.3, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				b1, _ := recoveryBatches()
				env.Server.Expect(
					Expectation{Method: "RunQuery", Resp: b1},
					Expectation{Method: "RunQuery", Err: status.Error(codes.PermissionDenied, "terminal batch 2")},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
					CheckAfterTerminalError: true,
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_PERMISSION_DENIED); err != nil {
					return err
				}
				if qr.AfterTerminalError == nil {
					return fmt.Errorf("expected subsequent Next() after terminal error to still fail, got nil")
				}
				return nil
			},
		},
	}
}
