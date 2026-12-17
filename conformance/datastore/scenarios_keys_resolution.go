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

func keyResolutionScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyRelativeVsAbsoluteResolution",
			Category: "keys",
			SpecRef:  "Spec §4.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "db1", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rel := strKey("Task", "rel")
				abs := absStrKey("p-other", "db-other", "ns-other", "Task", "abs")
				wantRelPart := &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1"}
				wireRel := KeyToPB(absStrKey("p1", "db1", "", "Task", "rel"))
				wireAbs := KeyToPB(abs)

				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						lr := req.(*pb.LookupRequest)
						if len(lr.Keys) != 2 {
							return fmt.Errorf("got %d keys, want 2", len(lr.Keys))
						}
						if err := AssertWireKeyExactPartition(lr.Keys[0], rel.Path, wantRelPart); err != nil {
							return err
						}
						return AssertWireKeyExactPartition(lr.Keys[1], abs.Path, abs.PartitionId)
					},
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{
						{Entity: &pb.Entity{Key: wireRel}},
						{Entity: &pb.Entity{Key: wireAbs}},
					}},
				})

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{rel, abs}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if len(mr.Results) != 2 || !mr.Results[0].Found || !mr.Results[1].Found {
					return fmt.Errorf("expected 2 found results, got %+v", mr.Results)
				}
				if err := AssertHarnessKeyAbsoluteEqual(mr.Results[0].Entity.Key, absStrKey("p1", "db1", "", "Task", "rel")); err != nil {
					return err
				}
				return AssertHarnessKeyAbsoluteEqual(mr.Results[1].Entity.Key, abs)
			},
		},
		{
			Name:     "KeyLookupMixedNamespacesNoPathDedup",
			Category: "keys",
			SpecRef:  "Spec §4.1, §6.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				kA, kB := nsStrKey("ns-a", "Task", "k1"), nsStrKey("ns-b", "Task", "k1")
				eA := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "ns-a", "Task", "k1")), Properties: map[string]*pb.Value{"ns": {ValueType: &pb.Value_StringValue{StringValue: "a"}}}}
				eB := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "ns-b", "Task", "k1")), Properties: map[string]*pb.Value{"ns": {ValueType: &pb.Value_StringValue{StringValue: "b"}}}}

				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						lr := req.(*pb.LookupRequest)
						if len(lr.Keys) != 2 {
							return fmt.Errorf("expected 2 distinct keys on wire, got %d", len(lr.Keys))
						}
						if lr.Keys[0].GetPartitionId().GetNamespaceId() != "ns-a" || lr.Keys[1].GetPartitionId().GetNamespaceId() != "ns-b" {
							return fmt.Errorf("unexpected namespaces: %+v", lr.Keys)
						}
						return nil
					},
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: eB}, {Entity: eA}}},
				})

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{kA, kB}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if len(mr.Results) != 2 || mr.Results[0].GetEntity().GetProperties()["ns"].GetStringValue() != "a" ||
					mr.Results[1].GetEntity().GetProperties()["ns"].GetStringValue() != "b" {
					return fmt.Errorf("mixed-namespace lookup order/alignment mismatch: %+v", mr.Results)
				}
				return nil
			},
		},
	}
}
