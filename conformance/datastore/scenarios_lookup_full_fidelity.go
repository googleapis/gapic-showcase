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

func lookupFullFidelityScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupFullFidelityReadTimeAndMissingVersion",
			Category: "lookup",
			SpecRef:  "Spec §6.1, §2.8",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rt := timestamppb.New(time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC))
				kMiss := strKey("Task", "gone")
				kHit := strKey("Task", "here")
				wireMiss := KeyToPB(absStrKey("p1", "", "", "Task", "gone"))
				wireHit := KeyToPB(absStrKey("p1", "", "", "Task", "here"))

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Resp: &pb.LookupResponse{
							ReadTime: rt,
							Missing:  []*pb.EntityResult{{Entity: &pb.Entity{Key: wireMiss}, Version: 99}},
						},
					},
					Expectation{
						Method: "Lookup",
						Resp: &pb.LookupResponse{
							ReadTime: rt,
							Found:    []*pb.EntityResult{{Entity: &pb.Entity{Key: wireHit}, Version: 50}},
							Missing:  []*pb.EntityResult{{Entity: &pb.Entity{Key: wireMiss}, Version: 77}},
						},
					},
				)

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: kMiss, FullFidelity: true})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				if gr.ReadTime == nil || !gr.ReadTime.AsTime().Equal(rt.AsTime()) || gr.Result.GetMissingVersion() != 99 {
					return fmt.Errorf("expected read_time=%v missing_version=99, got read_time=%v missing_version=%d", rt.AsTime(), gr.ReadTime, gr.Result.GetMissingVersion())
				}

				mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{kHit, kMiss}})
				if err != nil {
					return err
				}
				if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if mr.ReadTime == nil || !mr.ReadTime.AsTime().Equal(rt.AsTime()) || len(mr.Results) != 2 || mr.Results[1].MissingVersion != 77 {
					return fmt.Errorf("expected GetMulti read_time=%v missing_version=77, got %+v", rt.AsTime(), mr)
				}
				return nil
			},
		},
	}
}
