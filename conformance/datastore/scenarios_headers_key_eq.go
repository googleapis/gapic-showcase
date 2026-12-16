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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func headerKeyIndependenceScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "HeaderKeyClientIndependenceAndEquality",
			Category: "headers",
			SpecRef:  "Spec §4.1, §4.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "proj-a", "db-a", "")
				if err != nil {
					return err
				}
				defer cleanup()

				relK := nsStrKey("ns1", "Item", "independent")
				wantAbs := absStrKey("proj-a", "db-a", "ns1", "Item", "independent")
				wireEnt := &pb.Entity{
					Key:        KeyToPB(wantAbs),
					Properties: map[string]*pb.Value{"v": {ValueType: &pb.Value_IntegerValue{IntegerValue: 42}}},
				}
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Resp:   &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: wireEnt}}},
				})

				resp, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: relK})
				if err != nil {
					return err
				}
				if err := CheckNoError(resp.Error, "Get"); err != nil {
					return err
				}
				return AssertHarnessKeyAbsoluteEqual(resp.Result.GetEntity().GetKey(), wantAbs)
			},
		},
	}
}
