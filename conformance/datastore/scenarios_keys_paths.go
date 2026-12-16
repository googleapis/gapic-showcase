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

func keyPathScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyCompleteIDAndNameRoundTrip",
			Category: "keys",
			SpecRef:  "Spec §4.1, §4.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				kID, kName := intKey("Task", 101), strKey("Task", "alpha")
				wID := KeyToPB(absIntKey("p1", "", "", "Task", 101))
				wName := KeyToPB(absStrKey("p1", "", "", "Task", "alpha"))

				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						lr := req.(*pb.LookupRequest)
						if len(lr.Keys) != 2 {
							return fmt.Errorf("got %d keys, want 2", len(lr.Keys))
						}
						if err := AssertWireKeyMatches(lr.Keys[0], kID, "p1", ""); err != nil {
							return err
						}
						return AssertWireKeyMatches(lr.Keys[1], kName, "p1", "")
					},
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{
						{Entity: &pb.Entity{Key: wID, Properties: map[string]*pb.Value{"n": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}},
						{Entity: &pb.Entity{Key: wName, Properties: map[string]*pb.Value{"n": {ValueType: &pb.Value_IntegerValue{IntegerValue: 2}}}}},
					}},
				})

				resp, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{kID, kName}})
				if err != nil {
					return err
				}
				if err := CheckNoError(resp.Error, "GetMulti"); err != nil {
					return err
				}
				if len(resp.Results) != 2 || !resp.Results[0].Found || !resp.Results[1].Found {
					return fmt.Errorf("expected 2 found entities, got %+v", resp.Results)
				}
				if err := AssertHarnessKeyEqual(resp.Results[0].Entity.Key, kID); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(resp.Results[1].Entity.Key, kName)
			},
		},
		{
			Name:     "KeyMultiLevelAncestorPath",
			Category: "keys",
			SpecRef:  "Spec §4.1, §4.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "db1", "")
				if err != nil {
					return err
				}
				defer cleanup()

				deepKey := &harnesspb.KeySpec{
					Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
					Path: []*harnesspb.PathElementSpec{
						{Kind: "Org", IdType: &harnesspb.PathElementSpec_Name{Name: "acme"}},
						{Kind: "Project", IdType: &harnesspb.PathElementSpec_Id{Id: 100}},
						{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "build"}},
					},
				}
				wireKey := &pb.Key{PartitionId: &pb.PartitionId{ProjectId: "p1", DatabaseId: "db1"}, Path: KeyToPB(deepKey).Path}
				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						ent := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
						return AssertWireKeyMatches(ent.GetKey(), deepKey, "p1", "db1")
					},
					Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireKey}}},
				})

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: deepKey}})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				return AssertHarnessKeyEqual(pr.Key, deepKey)
			},
		},
	}
}
