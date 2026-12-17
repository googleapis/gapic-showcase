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
	"google.golang.org/protobuf/types/known/timestamppb"
)

func mutationConflictScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationConflictPreconditions",
			Category: "mutations",
			SpecRef:  "Spec §7.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				baseVer := int64(77)
				ut := timestamppb.New(time.Unix(1700000400, 0).UTC())
				k1, k2 := strKey("Task", "c1"), strKey("Task", "c2")
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							muts := req.(*pb.CommitRequest).Mutations
							if len(muts) != 2 || muts[0].GetBaseVersion() != baseVer || muts[1].GetUpdateTime().AsTime() != ut.AsTime() {
								return fmt.Errorf("expected base_version=%d and update_time=%v, got %+v", baseVer, ut, muts)
							}
							return nil
						},
						Err: status.Error(codes.Aborted, "conflict"),
					},
				)

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{
						{Op: harnesspb.MutationOp_MUTATION_OP_UPDATE, Entity: &harnesspb.EntitySpec{Key: k1}, BaseVersion: &baseVer},
						{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: k2, UpdateTime: ut},
					},
				})
				if err != nil {
					return err
				}
				return AssertClientError(mr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ABORTED)
			},
		},
		{
			Name:     "MutationConflictResolutionServerValueAndFail",
			Category: "mutations",
			SpecRef:  "Spec §2.5, §7.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				baseVer := int64(10)
				k := strKey("Task", "cr1")
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							mut := req.(*pb.CommitRequest).Mutations[0]
							if mut.GetBaseVersion() != baseVer || mut.ConflictResolutionStrategy != pb.Mutation_SERVER_VALUE {
								return fmt.Errorf("expected SERVER_VALUE strategy with base_version, got %+v", mut)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 12, ConflictDetected: true}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							mut := req.(*pb.CommitRequest).Mutations[0]
							if mut.ConflictResolutionStrategy != pb.Mutation_FAIL {
								return fmt.Errorf("expected FAIL strategy, got %+v", mut)
							}
							return nil
						},
						Err: status.Error(codes.Aborted, "fail on conflict"),
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							mut := req.(*pb.CommitRequest).Mutations[0]
							if mut.ConflictDetectionStrategy != nil || mut.ConflictResolutionStrategy != pb.Mutation_SERVER_VALUE {
								return fmt.Errorf("expected pass-through strategy without precondition, got %+v", mut)
							}
							return nil
						},
						Err: status.Error(codes.InvalidArgument, "strategy requires precondition"),
					},
				)

				mr1, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op:                         harnesspb.MutationOp_MUTATION_OP_UPSERT,
						Entity:                     &harnesspb.EntitySpec{Key: k},
						BaseVersion:                &baseVer,
						ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE,
					}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr1.Error, "SERVER_VALUE Mutate"); err != nil {
					return err
				}
				if len(mr1.Results) != 1 || !mr1.Results[0].ConflictDetected {
					return fmt.Errorf("expected conflict_detected=true, got %+v", mr1.Results)
				}

				mr2, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op:                         harnesspb.MutationOp_MUTATION_OP_UPSERT,
						Entity:                     &harnesspb.EntitySpec{Key: k},
						BaseVersion:                &baseVer,
						ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
					}},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(mr2.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ABORTED); err != nil {
					return err
				}

				mr3, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op:                         harnesspb.MutationOp_MUTATION_OP_UPSERT,
						Entity:                     &harnesspb.EntitySpec{Key: k},
						ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE,
					}},
				})
				if err != nil {
					return err
				}
				return AssertClientError(mr3.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT)
			},
		},
	}
}
