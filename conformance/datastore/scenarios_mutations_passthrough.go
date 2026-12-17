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
	"math"
	"strings"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func mutationPassThroughScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "MutationNonFiniteIncrementAndServiceLimitsPassThrough",
			Category: "mutations",
			SpecRef:  "Spec §2.5, §7.4, §7.7",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				bigKind := strings.Repeat("K", 1600)
				bigName := strings.Repeat("n", 1600)
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							pt := req.(*pb.CommitRequest).Mutations[0].PropertyTransforms
							if len(pt) != 1 || pt[0].GetIncrement() == nil {
								return fmt.Errorf("expected 1 Increment transform, got %+v", pt)
							}
							dv, ok := pt[0].GetIncrement().ValueType.(*pb.Value_DoubleValue)
							if !ok || !math.IsNaN(dv.DoubleValue) {
								return fmt.Errorf("expected NaN Increment on wire, got %+v", pt[0].GetIncrement())
							}
							return nil
						},
						Err: status.Error(codes.InvalidArgument, "non-finite increment"),
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							if up == nil || len(up.GetKey().GetPath()) != 1 ||
								up.Key.Path[0].Kind != bigKind || up.Key.Path[0].GetName() != bigName {
								return fmt.Errorf("expected oversized kind/name on wire")
							}
							return nil
						},
						Err: status.Error(codes.InvalidArgument, "key exceeds 1500 bytes"),
					},
				)

				mr1, err := env.Harness.Mutate(ctx, &harnesspb.MutateHarnessRequest{
					ClientId: cid,
					Mutations: []*harnesspb.MutationSpec{{
						Op:         harnesspb.MutationOp_MUTATION_OP_UPDATE,
						Entity:     &harnesspb.EntitySpec{Key: strKey("Task", "inc-nan")},
						Transforms: []*harnesspb.PropertyTransformSpec{{Property: "score", TransformType: &harnesspb.PropertyTransformSpec_Increment{Increment: dblVal(math.NaN())}}},
					}},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(mr1.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT); err != nil {
					return err
				}

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{
					ClientId: cid,
					Entity:   &harnesspb.EntitySpec{Key: strKey(bigKind, bigName)},
				})
				if err != nil {
					return err
				}
				return AssertClientError(pr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT)
			},
		},
	}
}
