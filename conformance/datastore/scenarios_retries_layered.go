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
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

func retryLayeredScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupDeferredTransientRecoveryAndExhaustion",
			Category: "retries",
			SpecRef:  "Spec §2.7, §6.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				pol := &harnesspb.ClientPolicySpec{MaxRpcAttempts: int32Ptr(3), MaxDeferredRounds: int32Ptr(2), InitialBackoff: durationpb.New(time.Millisecond)}
				cid, cleanup, err := env.NewClientWithPolicy(ctx, "p1", "", "", pol)
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2 := strKey("Task", "d1"), strKey("Task", "d2")
				pbK1, pbK2 := KeyToPB(absStrKey("p1", "", "", "Task", "d1")), KeyToPB(absStrKey("p1", "", "", "Task", "d2"))

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK1}}}, Deferred: []*pb.Key{pbK2}}},
					Expectation{Method: "Lookup", Err: status.Error(codes.Unavailable, "round 2 transient")},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK2}}}}},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Deferred: []*pb.Key{pbK2}}},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Deferred: []*pb.Key{pbK2}}},
				)

				g1, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2}})
				if err != nil {
					return err
				}
				if err := CheckNoError(g1.Error, "GetMulti(deferred+retry)"); err != nil {
					return err
				}
				if len(g1.Results) != 2 || !g1.Results[0].Found || !g1.Results[1].Found {
					return fmt.Errorf("expected both keys found after round 2 recovery, got %+v", g1.Results)
				}

				g2, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k2}})
				if err != nil {
					return err
				}
				return AssertClientError(g2.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_EXHAUSTED)
			},
		},
		{
			Name:     "RetryNewTransactionTransientRetriedByTxRunnerOnly",
			Category: "retries",
			SpecRef:  "Spec §2.7, §3.4, §8.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				pol := &harnesspb.ClientPolicySpec{MaxRpcAttempts: int32Ptr(3), InitialBackoff: durationpb.New(time.Millisecond)}
				cid, cleanup, err := env.NewClientWithPolicy(ctx, "p1", "", "", pol)
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "nt1")
				pbK := KeyToPB(absStrKey("p1", "", "", "Task", "nt1"))
				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.LookupRequest).GetReadOptions().GetNewTransaction() == nil {
								return fmt.Errorf("expected Lookup with new_transaction on attempt 1")
							}
							return nil
						},
						Err: status.Error(codes.Unavailable, "new_tx transient"),
					},
					Expectation{
						Method: "Lookup",
						Resp:   &pb.LookupResponse{Transaction: []byte("tx-rec"), Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}},
					},
					Expectation{Method: "Commit", Resp: &pb.CommitResponse{}},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: k}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(new_tx recovery)"); err != nil {
					return err
				}
				if tr.CallbackAttempts != 2 {
					return fmt.Errorf("expected CallbackAttempts == 2 (tx runner retried, not transport), got %d", tr.CallbackAttempts)
				}
				return nil
			},
		},
		{
			Name:     "RetryNoBudgetMultiplicationOnPostBeginTxRead",
			Category: "retries",
			SpecRef:  "Spec §2.7, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				pol := &harnesspb.ClientPolicySpec{MaxRpcAttempts: int32Ptr(2), InitialBackoff: durationpb.New(time.Millisecond)}
				cid, cleanup, err := env.NewClientWithPolicy(ctx, "p1", "", "", pol)
				if err != nil {
					return err
				}
				defer cleanup()

				unavail := status.Error(codes.Unavailable, "lookup exhausted")
				env.Server.Expect(
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx1")}},
					Expectation{Method: "Lookup", Err: unavail},
					Expectation{Method: "Lookup", Err: unavail},
					Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, MaxAttempts: 3,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: strKey("Task", "bm1")}}}},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(tr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_UNAVAILABLE); err != nil {
					return err
				}
				if tr.CallbackAttempts != 1 {
					return fmt.Errorf("expected CallbackAttempts == 1 (no budget multiplication), got %d", tr.CallbackAttempts)
				}
				return nil
			},
		},
	}
}
