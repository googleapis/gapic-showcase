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

func keyAllocScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyAllocateIds",
			Category: "keys",
			SpecRef:  "Spec §4.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "db1", "")
				if err != nil {
					return err
				}
				defer cleanup()

				kRoot := incompleteKey("Item")
				kChild := &harnesspb.KeySpec{
					Kind: harnesspb.KeyKind_KEY_KIND_INCOMPLETE,
					Path: []*harnesspb.PathElementSpec{
						{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "p"}},
						{Kind: "Child"},
					},
				}
				alloc1 := absIntKey("p1", "db1", "", "Item", 5001)
				alloc2 := &harnesspb.KeySpec{
					Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
					PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1"},
					Path: []*harnesspb.PathElementSpec{
						{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "p"}},
						{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 5002}},
					},
				}
				env.Server.Expect(Expectation{
					Method: "AllocateIds",
					Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
						ar := req.(*pb.AllocateIdsRequest)
						if ar.ProjectId != "p1" || ar.DatabaseId != "db1" || len(ar.Keys) != 2 {
							return fmt.Errorf("unexpected AllocateIds request: %+v", ar)
						}
						return AssertRoutingHeaders(md, "p1", "db1", tr)
					},
					Resp: &pb.AllocateIdsResponse{Keys: []*pb.Key{KeyToPB(alloc1), KeyToPB(alloc2)}},
				})

				ar, err := env.Harness.AllocateIds(ctx, &harnesspb.AllocateIdsHarnessRequest{
					ClientId: cid, IncompleteKeys: []*harnesspb.KeySpec{kRoot, kChild},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(ar.Error, "AllocateIds"); err != nil {
					return err
				}
				if len(ar.AllocatedKeys) != 2 {
					return fmt.Errorf("got %d allocated keys, want 2", len(ar.AllocatedKeys))
				}
				if err := AssertHarnessKeyEqual(ar.AllocatedKeys[0], alloc1); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(ar.AllocatedKeys[1], alloc2)
			},
		},
		{
			Name:     "KeyReserveIds",
			Category: "keys",
			SpecRef:  "Spec §4.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2 := intKey("Task", 11), intKey("Task", 12)
				env.Server.Expect(Expectation{
					Method: "ReserveIds",
					Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
						rr := req.(*pb.ReserveIdsRequest)
						if rr.ProjectId != "p1" || len(rr.Keys) != 2 {
							return fmt.Errorf("unexpected ReserveIds request: %+v", rr)
						}
						return AssertRoutingHeaders(md, "p1", "", tr)
					},
					Resp: &pb.ReserveIdsResponse{},
				})

				rr, err := env.Harness.ReserveIds(ctx, &harnesspb.ReserveIdsHarnessRequest{
					ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2},
				})
				if err != nil {
					return err
				}
				return CheckNoError(rr.Error, "ReserveIds")
			},
		},
		{
			Name:     "KeyReserveIdsSequential",
			Category: "keys",
			SpecRef:  "Spec §4.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				start := intKey("Seq", 100)
				env.Server.Expect(Expectation{
					Method: "ReserveIds",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						rr := req.(*pb.ReserveIdsRequest)
						if len(rr.Keys) != 3 {
							return fmt.Errorf("got %d reserved keys, want 3", len(rr.Keys))
						}
						for i, wantID := range []int64{100, 101, 102} {
							if err := AssertWireKeyMatches(rr.Keys[i], intKey("Seq", wantID), "p1", ""); err != nil {
								return err
							}
						}
						return nil
					},
					Resp: &pb.ReserveIdsResponse{},
				})

				rr, err := env.Harness.ReserveIds(ctx, &harnesspb.ReserveIdsHarnessRequest{
					ClientId: cid, SequentialStartKey: start, SequentialCount: 3,
				})
				if err != nil {
					return err
				}
				return CheckNoError(rr.Error, "ReserveIdsSequential")
			},
		},
	}
}
