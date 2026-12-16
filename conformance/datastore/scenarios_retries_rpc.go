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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func retryRpcScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "RetryIdempotentUnavailableLookupQueryAggregationReserveIds",
			Category: "retries",
			SpecRef:  "Spec §3.4",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "rt1")
				pbK := KeyToPB(absStrKey("p1", "", "", "Task", "rt1"))
				unavail := status.Error(codes.Unavailable, "transient unavailable")

				env.Server.Expect(
					Expectation{Method: "Lookup", Err: unavail},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}}},
					Expectation{Method: "RunQuery", Err: unavail},
					Expectation{Method: "RunQuery", Resp: noMoreResultsResp()},
					Expectation{Method: "RunAggregationQuery", Err: unavail},
					Expectation{Method: "RunAggregationQuery", Resp: &pb.RunAggregationQueryResponse{
						Batch: &pb.AggregationResultBatch{AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}}},
					}},
					Expectation{Method: "ReserveIds", Err: unavail},
					Expectation{Method: "ReserveIds", Resp: &pb.ReserveIdsResponse{}},
				)

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil || CheckNoError(gr.Error, "Get") != nil {
					return fmt.Errorf("lookup retry failed: %v / %v", err, gr.GetError())
				}
				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId:  cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
				})
				if err != nil || CheckNoError(qr.Error, "RunQuery") != nil {
					return fmt.Errorf("runQuery retry failed: %v / %v", err, qr.GetError())
				}
				ar, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId:     cid,
					BaseQuery:    &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
				})
				if err != nil || CheckNoError(ar.Error, "RunAggregationQuery") != nil {
					return fmt.Errorf("runAggregationQuery retry failed: %v / %v", err, ar.GetError())
				}
				rr, err := env.Harness.ReserveIds(ctx, &harnesspb.ReserveIdsHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k}})
				if err != nil {
					return err
				}
				return CheckNoError(rr.Error, "ReserveIds")
			},
		},
		{
			Name:     "RetryNoRetryCommitAndAllocateIdsDeadlineExceeded",
			Category: "retries",
			SpecRef:  "Spec §3.4",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				dl := status.Error(codes.DeadlineExceeded, "deadline")
				env.Server.Expect(
					Expectation{Method: "Commit", Err: dl},
					Expectation{Method: "AllocateIds", Err: dl},
				)

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{
					ClientId: cid,
					Entity:   &harnesspb.EntitySpec{Key: strKey("Task", "nr1")},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(pr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_DEADLINE_EXCEEDED); err != nil {
					return err
				}

				ar, err := env.Harness.AllocateIds(ctx, &harnesspb.AllocateIdsHarnessRequest{
					ClientId:       cid,
					IncompleteKeys: []*harnesspb.KeySpec{incompleteKey("Task")},
				})
				if err != nil {
					return err
				}
				return AssertClientError(ar.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_DEADLINE_EXCEEDED)
			},
		},
		{
			Name:     "RetryNoRetryBeginTransactionDeadlineExceeded",
			Category: "retries",
			SpecRef:  "Spec §3.4",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "BeginTransaction",
					Err:    status.Error(codes.DeadlineExceeded, "begin tx deadline"),
				})

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId:    cid,
					BeginLater:  false,
					MaxAttempts: 1,
					Steps:       []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: strKey("Task", "bt1")}}}},
				})
				if err != nil {
					return err
				}
				return AssertClientError(tr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_DEADLINE_EXCEEDED)
			},
		},
	}
}
