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
	"google.golang.org/protobuf/types/known/timestamppb"
)

func mutationResultScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationExposesMutationResultMetadata",
			Category: "mutations",
			SpecRef:  "Spec §7.2, §7.4",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				ct := timestamppb.New(time.Unix(1700000100, 0).UTC())
				ut := timestamppb.New(time.Unix(1700000200, 0).UTC())
				env.Server.Expect(Expectation{
					Method: "Commit",
					Resp: &pb.CommitResponse{
						MutationResults: []*pb.MutationResult{
							{
								Version:          42,
								CreateTime:       ct,
								UpdateTime:       ut,
								TransformResults: []*pb.Value{{ValueType: &pb.Value_IntegerValue{IntegerValue: 15}}},
							},
							{
								Version:    43,
								UpdateTime: ut,
							},
						},
					},
				})

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{
						{
							Op:         harnesspb.MutationOp_MUTATION_OP_UPDATE,
							Entity:     &harnesspb.EntitySpec{Key: strKey("Task", "r1")},
							Transforms: []*harnesspb.PropertyTransformSpec{{Property: "n", TransformType: &harnesspb.PropertyTransformSpec_Increment{Increment: intVal(5)}}},
						},
						{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: strKey("Task", "r2")},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "Mutate"); err != nil {
					return err
				}
				if len(mr.Results) != 2 {
					return fmt.Errorf("expected 2 results, got %d", len(mr.Results))
				}
				r0, r1 := mr.Results[0], mr.Results[1]
				if r0.Version != 42 || r0.CreateTime.AsTime() != ct.AsTime() || r0.UpdateTime.AsTime() != ut.AsTime() ||
					len(r0.TransformResults) != 1 || r0.TransformResults[0].GetIntegerValue() != 15 {
					return fmt.Errorf("unexpected result 0 metadata: %+v", r0)
				}
				if r1.Version != 43 || r1.UpdateTime.AsTime() != ut.AsTime() {
					return fmt.Errorf("unexpected result 1 metadata: %+v", r1)
				}
				return nil
			},
		},
		{
			Name:     "MutationWriteResultAndCommitMetadata",
			Category: "mutations",
			SpecRef:  "Spec §2.8, §7.1, §7.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				commitTs := timestamppb.New(time.Unix(1700000300, 0).UTC())
				for i := int32(1); i <= 5; i++ {
					env.Server.Expect(Expectation{
						Method: "Commit",
						Resp: &pb.CommitResponse{
							CommitTime:      commitTs,
							IndexUpdates:    i * 2,
							MutationResults: []*pb.MutationResult{{Version: int64(100 + i)}},
						},
					})
				}

				k := strKey("Task", "wr1")
				checkWR := func(op string, wr *harnesspb.WriteResultSpec, wantVer int64, wantIdx int32) error {
					if wr == nil || wr.MutationResult == nil {
						return fmt.Errorf("%s: missing WriteResult or MutationResult", op)
					}
					if wr.CommitTime.AsTime() != commitTs.AsTime() || wr.IndexUpdates != wantIdx || wr.MutationResult.Version != wantVer {
						return fmt.Errorf("%s: unexpected WriteResult %+v", op, wr)
					}
					return nil
				}

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}})
				if err != nil || CheckNoError(pr.Error, "Put") != nil {
					return fmt.Errorf("rpc Put failed: %v / %v", err, pr.GetError())
				}
				if err := checkWR("Put", pr.WriteResult, 101, 2); err != nil {
					return err
				}

				ir, err := env.Harness.Insert(ctx, &harnesspb.InsertHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}})
				if err != nil || CheckNoError(ir.Error, "Insert") != nil {
					return fmt.Errorf("rpc Insert failed: %v / %v", err, ir.GetError())
				}
				if err := checkWR("Insert", ir.WriteResult, 102, 4); err != nil {
					return err
				}

				ur, err := env.Harness.Update(ctx, &harnesspb.UpdateHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}})
				if err != nil || CheckNoError(ur.Error, "Update") != nil {
					return fmt.Errorf("rpc Update failed: %v / %v", err, ur.GetError())
				}
				if err := checkWR("Update", ur.WriteResult, 103, 6); err != nil {
					return err
				}

				dr, err := env.Harness.Delete(ctx, &harnesspb.DeleteHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k}})
				if err != nil || CheckNoError(dr.Error, "Delete") != nil {
					return fmt.Errorf("rpc Delete failed: %v / %v", err, dr.GetError())
				}
				if len(dr.WriteResults) != 1 || checkWR("Delete", dr.WriteResults[0], 104, 8) != nil {
					return fmt.Errorf("expected Delete WriteResults match, got %+v", dr.WriteResults)
				}

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId:  cid,
					Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: k}},
				})
				if err != nil || CheckNoError(mr.Error, "Mutate") != nil {
					return fmt.Errorf("rpc Mutate failed: %v / %v", err, mr.GetError())
				}
				if mr.CommitTime.AsTime() != commitTs.AsTime() || mr.IndexUpdates != 10 {
					return fmt.Errorf("unexpected Mutate commit metadata: time=%v idx=%d", mr.CommitTime, mr.IndexUpdates)
				}
				return nil
			},
		},
	}
}
