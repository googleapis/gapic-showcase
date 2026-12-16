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

func mutationBatchScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationDeletePreservesBatch",
			Category: "mutations",
			SpecRef:  "Spec §7.1, §7.6",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2 := strKey("Task", "d1"), strKey("Task", "d2")
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							cr := req.(*pb.CommitRequest)
							if len(cr.Mutations) != 1 || cr.Mutations[0].GetDelete() == nil {
								return fmt.Errorf("expected 1 Delete mutation, got %+v", cr.Mutations)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							cr := req.(*pb.CommitRequest)
							if len(cr.Mutations) != 3 {
								return fmt.Errorf("expected all 3 Delete mutations preserved without dedup, got %d", len(cr.Mutations))
							}
							for i, want := range []*harnesspb.KeySpec{k1, k2, k1} {
								if err := AssertWireKeyMatches(cr.Mutations[i].GetDelete(), want, "p1", ""); err != nil {
									return err
								}
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{}, {}, {}}},
					},
				)

				if dr, err := env.Harness.Delete(ctx, &harnesspb.DeleteHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1}}); err != nil {
					return err
				} else if err := CheckNoError(dr.Error, "Delete"); err != nil {
					return err
				}
				dr2, err := env.Harness.Delete(ctx, &harnesspb.DeleteHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2, k1}, Batch: true})
				if err != nil {
					return err
				}
				return CheckNoError(dr2.Error, "DeleteBatch")
			},
		},
		{
			Name:     "MutationAtomicBatchMutate",
			Category: "mutations",
			SpecRef:  "Spec §7.1, §7.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				alloc := absIntKey("p1", "", "", "Task", 901)
				muts := []*harnesspb.MutationSpec{
					{Op: harnesspb.MutationOp_MUTATION_OP_INSERT, Entity: &harnesspb.EntitySpec{Key: incompleteKey("Task")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: strKey("Task", "u1")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_UPDATE, Entity: &harnesspb.EntitySpec{Key: strKey("Task", "u2")}},
					{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: strKey("Task", "del")},
				}
				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						cr := req.(*pb.CommitRequest)
						if cr.Mode != pb.CommitRequest_NON_TRANSACTIONAL || len(cr.Mutations) != 4 ||
							cr.Mutations[0].GetInsert() == nil || cr.Mutations[1].GetUpsert() == nil ||
							cr.Mutations[2].GetUpdate() == nil || cr.Mutations[3].GetDelete() == nil {
							return fmt.Errorf("unexpected atomic batch Commit: %+v", cr)
						}
						return nil
					},
					Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(alloc), Version: 1}, {Version: 2}, {Version: 3}, {Version: 4}}},
				})

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{ClientId: cid, Mutations: muts})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "Mutate"); err != nil {
					return err
				}
				if len(mr.Results) != 4 {
					return fmt.Errorf("expected 4 results, got %d", len(mr.Results))
				}
				return AssertHarnessKeyEqual(mr.Results[0].Key, alloc)
			},
		},
		{
			Name:     "MutationUpsertIncompleteKeyEmitsInsert",
			Category: "mutations",
			SpecRef:  "Spec §7.1, §7.2, §8.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				alloc1 := absIntKey("p1", "", "", "Task", 11)
				alloc2 := absIntKey("p1", "", "", "Task", 22)
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.CommitRequest).Mutations[0].GetInsert() == nil {
								return fmt.Errorf("expected Put(incomplete) to emit Insert")
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(alloc1)}}},
					},
					Expectation{Method: "BeginTransaction", Optional: true, Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-inc")}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.CommitRequest).Mutations[0].GetInsert() == nil {
								return fmt.Errorf("expected tx Upsert(incomplete) to emit Insert")
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(alloc2)}}},
					},
				)

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: incompleteKey("Task")}})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
						Mutations:       []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: incompleteKey("Task")}}},
						PendingTokenIds: []string{"tok"},
					}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction"); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(tr.ResolvedPendingKeys["tok"], alloc2)
			},
		},
	}
}
