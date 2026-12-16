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
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func mutationBasicScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationPutUpsertAndIncompleteInsert",
			Category: "mutations",
			SpecRef:  "Spec §7.1, §7.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				kComp := strKey("Task", "c1")
				kInc := incompleteKey("Task")
				kAlloc := absIntKey("p1", "", "", "Task", 808)

				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.CommitRequest).Mutations[0].GetUpsert() == nil {
								return fmt.Errorf("expected Mutation.Upsert for complete key")
							}
							return nil
						},
						// Server intentionally leaves MutationResult.key nil for complete upserts.
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.CommitRequest).Mutations[0].GetInsert() == nil {
								return fmt.Errorf("expected Mutation.Insert for incomplete key")
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(kAlloc), Version: 1}}},
					},
				)

				pr1, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: kComp}})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr1.Error, "Put complete"); err != nil {
					return err
				}
				if err := AssertHarnessKeyEqual(pr1.Key, kComp); err != nil {
					return err
				}

				pr2, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: kInc}})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr2.Error, "Put incomplete"); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(pr2.Key, kAlloc)
			},
		},
		{
			Name:     "MutationInsertAlreadyExistsWithErrorInfo",
			Category: "mutations",
			SpecRef:  "Spec §3.5, §7.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "uniq")
				st, err := status.New(codes.AlreadyExists, "entity already exists").WithDetails(&errdetails.ErrorInfo{
					Reason: "ENTITY_ALREADY_EXISTS", Domain: "datastore.googleapis.com", Metadata: map[string]string{"kind": "Task"},
				})
				if err != nil {
					return err
				}

				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.CommitRequest).Mutations[0].GetInsert() == nil {
								return fmt.Errorf("expected Mutation.Insert")
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(absStrKey("p1", "", "", "Task", "uniq"))}}},
					},
					Expectation{Method: "Commit", Err: st.Err()},
				)

				ir1, err := env.Harness.Insert(ctx, &harnesspb.InsertHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}})
				if err != nil {
					return err
				}
				if err := CheckNoError(ir1.Error, "Insert"); err != nil {
					return err
				}
				ir2, err := env.Harness.Insert(ctx, &harnesspb.InsertHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}})
				if err != nil {
					return err
				}
				if err := AssertClientError(ir2.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ALREADY_EXISTS); err != nil {
					return err
				}
				if ei := ir2.Error.GetErrorInfo(); ei == nil || ei.Reason != "ENTITY_ALREADY_EXISTS" || ei.Domain != "datastore.googleapis.com" || ei.Metadata["kind"] != "Task" {
					return fmt.Errorf("expected ErrorInfo details preserved, got %+v", ir2.Error.GetErrorInfo())
				}
				return nil
			},
		},
		{
			Name:     "MutationUpdateNotFound",
			Category: "mutations",
			SpecRef:  "Spec §7.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						if req.(*pb.CommitRequest).Mutations[0].GetUpdate() == nil {
							return fmt.Errorf("expected Mutation.Update")
						}
						return nil
					},
					Err: status.Error(codes.NotFound, "no entity to update"),
				})

				ur, err := env.Harness.Update(ctx, &harnesspb.UpdateHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: strKey("Task", "missing")}})
				if err != nil {
					return err
				}
				return AssertClientError(ur.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_NOT_FOUND)
			},
		},
	}
}
