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

func txRetryScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxAbortedCommitRetriesWithPreviousTransaction",
			Category: "transactions",
			SpecRef:  "Spec §8.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "ab1")
				pbK := KeyToPB(absStrKey("p1", "", "", "Task", "ab1"))
				tx1, tx2, tx3, tx4 := []byte("tx1"), []byte("tx2"), []byte("tx3"), []byte("tx4")
				abort := status.Error(codes.Aborted, "contention")

				env.Server.Expect(
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: tx1}},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}}},
					Expectation{Method: "Commit", Err: abort},
					Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
					Expectation{
						Method: "BeginTransaction",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							prev := req.(*pb.BeginTransactionRequest).GetTransactionOptions().GetReadWrite().GetPreviousTransaction()
							if !bytes.Equal(prev, tx1) {
								return fmt.Errorf("expected previous_transaction=%q, got %q", tx1, prev)
							}
							return nil
						},
						Resp: &pb.BeginTransactionResponse{Transaction: tx2},
					},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}}},
					Expectation{Method: "Commit", Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}}},

					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: tx3}},
					Expectation{Method: "Commit", Err: abort},
					Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: tx4}},
					Expectation{Method: "Commit", Err: abort},
					Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
				)

				tr1, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: k}}},
						{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
							Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: k}}},
						}}},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr1.Error, "RunInTransaction(retry success)"); err != nil {
					return err
				}
				if tr1.CallbackAttempts != 2 {
					return fmt.Errorf("expected CallbackAttempts == 2, got %d", tr1.CallbackAttempts)
				}

				tr2, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
						Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: k}}},
					}}}},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(tr2.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ABORTED); err != nil {
					return err
				}
				if tr2.CallbackAttempts != 2 {
					return fmt.Errorf("expected exhausted CallbackAttempts == 2, got %d", tr2.CallbackAttempts)
				}
				return nil
			},
		},
		{
			Name:     "TxAbortedOnSecondQueryBatchResetsAndRetries",
			Category: "transactions",
			SpecRef:  "Spec §8.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1 := strKey("Task", "1")
				pbK1, pbK2 := KeyToPB(absStrKey("p1", "", "", "Task", "1")), KeyToPB(absStrKey("p1", "", "", "Task", "2"))
				tx1, tx2 := []byte("tx-q1"), []byte("tx-q2")

				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Resp: &pb.RunQueryResponse{
							Transaction: tx1,
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK1}}},
								EndCursor:        []byte("ec1"),
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{Method: "RunQuery", Err: status.Error(codes.Aborted, "mid-query contention")},
					Expectation{Method: "Rollback", Resp: &pb.RollbackResponse{}},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if prev := req.(*pb.RunQueryRequest).GetReadOptions().GetNewTransaction().GetReadWrite().GetPreviousTransaction(); !bytes.Equal(prev, tx1) {
								return fmt.Errorf("expected previous_transaction=%q on retry, got %q", tx1, prev)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Transaction: tx2,
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults: []*pb.EntityResult{
									{Entity: &pb.Entity{Key: pbK1}},
									{Entity: &pb.Entity{Key: pbK2}},
								},
								MoreResults: pb.QueryResultBatch_NO_MORE_RESULTS,
							},
						},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if n := len(req.(*pb.CommitRequest).Mutations); n != 1 {
								return fmt.Errorf("expected 1 mutation after reset+retry, got %d", n)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}},
					},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_RunQuery{RunQuery: &harnesspb.TxRunQueryStep{
							QuerySpec: &harnesspb.TxRunQueryStep_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
						}}},
						{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
							Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: k1}}},
						}}},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(mid-query abort)"); err != nil {
					return err
				}
				if tr.CallbackAttempts != 2 || len(tr.StepResults) != 1 || len(tr.StepResults[0].GetRunQueryResult().GetEntities()) != 2 {
					return fmt.Errorf("expected 2 clean entities on attempt 2, got attempts=%d results=%+v", tr.CallbackAttempts, tr.StepResults)
				}
				return nil
			},
		},
	}
}
