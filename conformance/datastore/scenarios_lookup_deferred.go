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

func lookupDeferredScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupBatchDeferredMultiRoundLoop",
			Category: "lookup",
			SpecRef:  "Spec §6.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2, k3 := strKey("Item", "k1"), strKey("Item", "k2"), strKey("Item", "k3")
				w1 := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "k1")), Properties: map[string]*pb.Value{"v": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}
				w2 := KeyToPB(absStrKey("p1", "", "", "Item", "k2"))
				w3 := KeyToPB(absStrKey("p1", "", "", "Item", "k3"))
				e3 := &pb.Entity{Key: w3, Properties: map[string]*pb.Value{"v": {ValueType: &pb.Value_IntegerValue{IntegerValue: 3}}}}

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Resp: &pb.LookupResponse{
							Found:    []*pb.EntityResult{{Entity: w1}},
							Deferred: []*pb.Key{w2, w3},
						},
					},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							lr := req.(*pb.LookupRequest)
							if len(lr.Keys) != 2 {
								return fmt.Errorf("expected 2 deferred keys in round 2, got %d", len(lr.Keys))
							}
							if err := AssertWireKeyMatches(lr.Keys[0], k2, "p1", ""); err != nil {
								return err
							}
							return AssertWireKeyMatches(lr.Keys[1], k3, "p1", "")
						},
						Resp: &pb.LookupResponse{
							Found:   []*pb.EntityResult{{Entity: e3}},
							Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: w2}}},
						},
					},
				)

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2, k3}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if len(mr.Results) != 3 || !mr.Results[0].Found || mr.Results[1].Found || !mr.Results[2].Found {
					return fmt.Errorf("unexpected deferred lookup alignment: %+v", mr.Results)
				}
				return nil
			},
		},
		{
			Name:     "LookupEmptyPartitionIdCanonicalization",
			Category: "lookup",
			SpecRef:  "Spec §6.1, §4.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p-can", "db-can", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2, k3 := strKey("Item", "f"), strKey("Item", "m"), strKey("Item", "d")
				bare1 := &pb.Key{Path: KeyToPB(k1).Path}
				bare2 := &pb.Key{PartitionId: &pb.PartitionId{}, Path: KeyToPB(k2).Path}
				bare3 := &pb.Key{PartitionId: &pb.PartitionId{}, Path: KeyToPB(k3).Path}
				full3 := KeyToPB(absStrKey("p-can", "db-can", "", "Item", "d"))

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Resp: &pb.LookupResponse{
							Found:    []*pb.EntityResult{{Entity: &pb.Entity{Key: bare1, Properties: map[string]*pb.Value{"ok": {ValueType: &pb.Value_BooleanValue{BooleanValue: true}}}}}},
							Missing:  []*pb.EntityResult{{Entity: &pb.Entity{Key: bare2}}},
							Deferred: []*pb.Key{bare3},
						},
					},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							lr := req.(*pb.LookupRequest)
							if len(lr.Keys) != 1 {
								return fmt.Errorf("expected 1 key in round 2, got %d", len(lr.Keys))
							}
							return AssertWireKeyExactPartition(lr.Keys[0], k3.Path, &harnesspb.PartitionSpec{ProjectId: "p-can", DatabaseId: "db-can"})
						},
						Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: full3}}}},
					},
				)

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2, k3}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if len(mr.Results) != 3 || !mr.Results[0].Found || mr.Results[1].Found || !mr.Results[2].Found {
					return fmt.Errorf("unexpected canonicalized lookup results: %+v", mr.Results)
				}
				return nil
			},
		},
	}
}
