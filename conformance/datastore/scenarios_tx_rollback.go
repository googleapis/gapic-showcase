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
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func txRollbackScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxWriteOnlyAndZeroRPCEarlyAbort",
			Category: "transactions",
			SpecRef:  "Spec §8.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				txWO := []byte("tx-wo")
				k := strKey("Task", "wo1")
				env.Server.Expect(
					Expectation{Method: "BeginTransaction", Optional: true, Resp: &pb.BeginTransactionResponse{Transaction: txWO}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							cr := req.(*pb.CommitRequest)
							if cr.GetSingleUseTransaction() == nil && !bytes.Equal(cr.GetTransaction(), txWO) {
								return fmt.Errorf("expected single_use_transaction or tx=%q, got %+v", txWO, cr)
							}
							if len(cr.Mutations) != 1 {
								return fmt.Errorf("expected 1 mutation, got %d", len(cr.Mutations))
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}},
					},
				)

				tr1, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
						Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: k}}},
					}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr1.Error, "RunInTransaction(write-only)"); err != nil {
					return err
				}
				beforeCalls := len(env.Server.Calls())

				tr2, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_FailCallback{FailCallback: &harnesspb.TxFailStep{Message: "abort early"}}}},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(tr2.Error, harnesspb.ErrorKind_ERROR_KIND_CALLBACK); err != nil {
					return err
				}
				if len(env.Server.Calls()) != beforeCalls || tr2.CallbackAttempts != 1 {
					return fmt.Errorf("expected 0 extra RPCs and attempts=1 on early abort, got calls delta=%d attempts=%d",
						len(env.Server.Calls())-beforeCalls, tr2.CallbackAttempts)
				}
				return nil
			},
		},
		{
			Name:     "TxCallbackErrorTriggersRollback",
			Category: "transactions",
			SpecRef:  "Spec §8.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				txID := []byte("tx-rb")
				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Transaction: txID, Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "rb1"))}}}}},
					Expectation{
						Method: "Rollback",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if !bytes.Equal(req.(*pb.RollbackRequest).Transaction, txID) {
								return fmt.Errorf("expected Rollback(%q), got %q", txID, req.(*pb.RollbackRequest).Transaction)
							}
							return nil
						},
						Resp: &pb.RollbackResponse{},
					},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 3,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: strKey("Task", "rb1")}}},
						{Step: &harnesspb.TransactionStep_FailCallback{FailCallback: &harnesspb.TxFailStep{Message: "app failure"}}},
					},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(tr.Error, harnesspb.ErrorKind_ERROR_KIND_CALLBACK); err != nil {
					return err
				}
				if tr.CallbackAttempts != 1 {
					return fmt.Errorf("expected CallbackAttempts == 1 on app error, got %d", tr.CallbackAttempts)
				}
				return nil
			},
		},
		{
			Name:     "TxCallbackRetryableErrorVsAppError",
			Category: "transactions",
			SpecRef:  "Spec §8.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				tx1, tx2 := []byte("tx-ret1"), []byte("tx-ret2")
				miss := &pb.EntityResult{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "cr1"))}}
				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Transaction: tx1, Missing: []*pb.EntityResult{miss}}},
					Expectation{Method: "Rollback", Resp: &pb.RollbackResponse{}},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if prev := req.(*pb.LookupRequest).GetReadOptions().GetNewTransaction().GetReadWrite().GetPreviousTransaction(); !bytes.Equal(prev, tx1) {
								return fmt.Errorf("expected previous_transaction=%q on retry, got %q", tx1, prev)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Transaction: tx2, Missing: []*pb.EntityResult{miss}},
					},
					Expectation{Method: "Rollback", Resp: &pb.RollbackResponse{}},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: strKey("Task", "cr1")}}},
						{Step: &harnesspb.TransactionStep_FailCallback{FailCallback: &harnesspb.TxFailStep{Message: "retryable aborted", RetryableDatastoreError: true}}},
					},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(tr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ABORTED); err != nil {
					return err
				}
				if tr.CallbackAttempts != 2 {
					return fmt.Errorf("expected CallbackAttempts == 2 on retryable error, got %d", tr.CallbackAttempts)
				}
				return nil
			},
		},
	}
}
