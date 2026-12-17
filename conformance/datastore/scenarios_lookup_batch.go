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

func lookupBatchScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupBatchDedupOrderAndMissing",
			Category: "lookup",
			SpecRef:  "Spec §6.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2, k3 := strKey("Item", "k1"), strKey("Item", "k2"), strKey("Item", "k3")
				w1 := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "k1")), Properties: map[string]*pb.Value{"v": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}
				w2 := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "k2"))}
				w3 := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "k3")), Properties: map[string]*pb.Value{"v": {ValueType: &pb.Value_IntegerValue{IntegerValue: 3}}}}

				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						lr := req.(*pb.LookupRequest)
						if len(lr.Keys) != 3 {
							return fmt.Errorf("expected 3 deduplicated keys on wire, got %d", len(lr.Keys))
						}
						return nil
					},
					Resp: &pb.LookupResponse{
						Found:   []*pb.EntityResult{{Entity: w3}, {Entity: w1}},
						Missing: []*pb.EntityResult{{Entity: w2}},
					},
				})

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2, k1, k3}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if len(mr.Results) != 4 ||
					!mr.Results[0].Found || mr.Results[0].Entity.Properties["v"].GetIntegerValue() != 1 ||
					mr.Results[1].Found ||
					!mr.Results[2].Found || mr.Results[2].Entity.Properties["v"].GetIntegerValue() != 1 ||
					!mr.Results[3].Found || mr.Results[3].Entity.Properties["v"].GetIntegerValue() != 3 {
					return fmt.Errorf("unexpected aligned batch lookup results: %+v", mr.Results)
				}
				return nil
			},
		},
		{
			Name:     "LookupUnmentionedKeyError",
			Category: "lookup",
			SpecRef:  "Spec §6.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1, k2 := strKey("Item", "present"), strKey("Item", "unmentioned")
				w1 := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "present"))}
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Resp:   &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: w1}}},
				})

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{k1, k2}})
				if err != nil {
					return err
				}
				return AssertClientError(mr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE)
			},
		},
	}
}
