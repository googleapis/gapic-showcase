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
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func txTokenScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxPendingKeyResolution",
			Category: "transactions",
			SpecRef:  "Spec §8.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				alloc := absIntKey("p1", "", "", "Task", 404)
				env.Server.Expect(
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-pk")}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							muts := req.(*pb.CommitRequest).Mutations
							if len(muts) != 1 || muts[0].GetInsert() == nil {
								return fmt.Errorf("expected 1 Insert mutation, got %+v", muts)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(alloc), Version: 1}}},
					},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
						Mutations:       []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_INSERT, Entity: &harnesspb.EntitySpec{Key: incompleteKey("Task")}}},
						PendingTokenIds: []string{"pk1"},
					}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(PendingKey)"); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(tr.ResolvedPendingKeys["pk1"], alloc)
			},
		},
		{
			Name:     "TxPendingMutationTokensForAllWritesAndStaleAttempt",
			Category: "transactions",
			SpecRef:  "Spec §2.8, §8.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				alloc := absIntKey("p1", "", "", "Task", 505)
				muts := []*harnesspb.MutationSpec{
					{Op: harnesspb.MutationOp_MUTATION_OP_INSERT, Entity: &harnesspb.EntitySpec{Key: incompleteKey("Task")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: strKey("Task", "u1")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_UPDATE, Entity: &harnesspb.EntitySpec{Key: strKey("Task", "u2")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: strKey("Task", "d1")},
				}
				tokenIDs := []string{"t-ins", "t-ups", "t-upd", "t-del"}

				env.Server.Expect(
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-a1")}},
					Expectation{Method: "Commit", Err: status.Error(codes.Aborted, "attempt 1 aborted")},
					Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
					Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-a2")}},
					Expectation{
						Method: "Commit",
						Resp: &pb.CommitResponse{
							MutationResults: []*pb.MutationResult{
								{Key: KeyToPB(alloc), Version: 11},
								{Version: 12},
								{Version: 13},
								{Version: 14},
							},
						},
					},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, MaxAttempts: 2,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
						Mutations:                muts,
						PendingTokenIds:          tokenIDs,
						CaptureStaleAttemptToken: true,
					}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(tokens)"); err != nil {
					return err
				}
				for i, id := range tokenIDs {
					mr, ok := tr.ResolvedMutationResults[id]
					if !ok || mr.Version != int64(11+i) {
						return fmt.Errorf("token %s expected version %d, got %+v", id, 11+i, mr)
					}
				}
				return AssertClientError(tr.StaleTokenError, harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE)
			},
		},
	}
}
