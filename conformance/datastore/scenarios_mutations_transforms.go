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

func mutationTransformScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationPartialUpdatePropertyMask",
			Category: "mutations",
			SpecRef:  "Spec §7.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "pm1")
				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						mut := req.(*pb.CommitRequest).Mutations[0]
						if mut.GetUpdate() == nil || mut.PropertyMask == nil ||
							len(mut.PropertyMask.Paths) != 2 ||
							mut.PropertyMask.Paths[0] != "status" || mut.PropertyMask.Paths[1] != "count" {
							return fmt.Errorf("expected Update with PropertyMask [status, count], got %+v", mut)
						}
						return nil
					},
					Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 5}}},
				})

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op: harnesspb.MutationOp_MUTATION_OP_UPDATE,
						Entity: &harnesspb.EntitySpec{
							Key:        k,
							Properties: map[string]*harnesspb.ValueSpec{"status": strVal("done"), "count": intVal(3)},
						},
						PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"status", "count"}},
					}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(mr.Error, "Mutate")
			},
		},
		{
			Name:     "MutationPropertyTransformsAndEmptyMask",
			Category: "mutations",
			SpecRef:  "Spec §7.4, §7.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "tr1")
				trs := []*harnesspb.PropertyTransformSpec{
					{Property: "updated_at", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
					{Property: "views", TransformType: &harnesspb.PropertyTransformSpec_Increment{Increment: intVal(5)}},
					{Property: "high", TransformType: &harnesspb.PropertyTransformSpec_Maximum{Maximum: intVal(100)}},
					{Property: "low", TransformType: &harnesspb.PropertyTransformSpec_Minimum{Minimum: intVal(1)}},
					{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_AppendMissingElements{AppendMissingElements: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{strVal("a")}}}},
					{Property: "old_tags", TransformType: &harnesspb.PropertyTransformSpec_RemoveAllFromArray{RemoveAllFromArray: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{strVal("b")}}}},
				}
				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						mut := req.(*pb.CommitRequest).Mutations[0]
						if mut.PropertyMask == nil || len(mut.PropertyMask.Paths) != 0 {
							return fmt.Errorf("expected empty non-nil PropertyMask, got %v", mut.PropertyMask)
						}
						if len(mut.PropertyTransforms) != 6 {
							return fmt.Errorf("expected 6 PropertyTransforms, got %d", len(mut.PropertyTransforms))
						}
						pt := mut.PropertyTransforms
						if pt[0].GetSetToServerValue() != pb.PropertyTransform_REQUEST_TIME ||
							pt[1].GetIncrement().GetIntegerValue() != 5 ||
							pt[2].GetMaximum().GetIntegerValue() != 100 ||
							pt[3].GetMinimum().GetIntegerValue() != 1 ||
							len(pt[4].GetAppendMissingElements().GetValues()) != 1 ||
							len(pt[5].GetRemoveAllFromArray().GetValues()) != 1 {
							return fmt.Errorf("unexpected PropertyTransforms: %+v", pt)
						}
						return nil
					},
					Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 9}}},
				})

				mr, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op:           harnesspb.MutationOp_MUTATION_OP_UPDATE,
						Entity:       &harnesspb.EntitySpec{Key: k},
						PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{}},
						Transforms:   trs,
					}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(mr.Error, "Mutate")
			},
		},
	}
}
