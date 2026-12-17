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
	"slices"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func lookupOptionScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupEventualConsistency",
			Category: "lookup",
			SpecRef:  "Spec §6.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Task", "ev")
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						if req.(*pb.LookupRequest).GetReadOptions().GetReadConsistency() != pb.ReadOptions_EVENTUAL {
							return fmt.Errorf("expected ReadConsistency=EVENTUAL, got %+v", req.(*pb.LookupRequest).ReadOptions)
						}
						return nil
					},
					Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "ev"))}}}},
				})

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{
					ClientId: cid, Key: k,
					ReadSpec: &harnesspb.ReadSpec{ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL},
				})
				if err != nil {
					return err
				}
				return CheckNoError(gr.Error, "Get")
			},
		},
		{
			Name:     "LookupReadTime",
			Category: "lookup",
			SpecRef:  "Spec §6.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rt := timestamppb.New(time.Date(2026, 2, 10, 12, 30, 0, 0, time.UTC))
				k := strKey("Task", "snap")
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						gotRT := req.(*pb.LookupRequest).GetReadOptions().GetReadTime()
						if gotRT == nil || !gotRT.AsTime().Equal(rt.AsTime()) {
							return fmt.Errorf("expected read_time=%v, got %v", rt.AsTime(), gotRT)
						}
						return nil
					},
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "snap"))}}}},
				})

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{
					ClientId: cid, Key: k,
					ReadSpec: &harnesspb.ReadSpec{ReadTime: rt},
				})
				if err != nil {
					return err
				}
				return CheckNoError(gr.Error, "Get")
			},
		},
		{
			Name:     "LookupWithPropertyMask",
			Category: "lookup",
			SpecRef:  "Spec §6.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Article", "a1")
				wantPaths := []string{"title", "metadata.author"}
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						gotPaths := req.(*pb.LookupRequest).GetPropertyMask().GetPaths()
						if !slices.Equal(gotPaths, wantPaths) {
							return fmt.Errorf("property_mask paths=%v, want %v", gotPaths, wantPaths)
						}
						return nil
					},
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Article", "a1"))}}}},
				})

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{
					ClientId: cid, Key: k,
					PropertyMask: &harnesspb.PropertyMaskSpec{Paths: wantPaths},
				})
				if err != nil {
					return err
				}
				return CheckNoError(gr.Error, "Get")
			},
		},
	}
}
