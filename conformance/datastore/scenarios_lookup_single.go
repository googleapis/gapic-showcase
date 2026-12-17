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

func lookupSingleScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "LookupSingleFoundAndMissing",
			Category: "lookup",
			SpecRef:  "Spec §6.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				kFound, kMiss := strKey("Task", "found"), strKey("Task", "miss")
				ent := &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "found")), Properties: map[string]*pb.Value{"title": {ValueType: &pb.Value_StringValue{StringValue: "ok"}}}}
				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: ent}}}},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Task", "miss"))}}}}},
				)

				r1, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: kFound})
				if err != nil {
					return err
				}
				if err := CheckNoError(r1.Error, "Get found"); err != nil {
					return err
				}
				if !r1.Result.GetFound() || r1.Result.GetEntity().GetProperties()["title"].GetStringValue() != "ok" {
					return fmt.Errorf("expected found entity, got %+v", r1.Result)
				}

				r2, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: kMiss})
				if err != nil {
					return err
				}
				if err := CheckNoError(r2.Error, "Get missing"); err != nil {
					return err
				}
				if r2.Result.GetFound() {
					return fmt.Errorf("expected missing found=false, got %+v", r2.Result)
				}
				return nil
			},
		},
		{
			Name:     "LookupExposesEntityMetadata",
			Category: "lookup",
			SpecRef:  "Spec §6.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Item", "meta")
				ct := timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
				ut := timestamppb.New(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC))
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{
						Entity:     &pb.Entity{Key: KeyToPB(absStrKey("p1", "", "", "Item", "meta"))},
						Version:    42,
						CreateTime: ct,
						UpdateTime: ut,
					}}},
				})

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k, FullFidelity: true})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				m := gr.Result.GetMetadata()
				if m == nil || m.Version != 42 || !m.CreateTime.AsTime().Equal(ct.AsTime()) || !m.UpdateTime.AsTime().Equal(ut.AsTime()) {
					return fmt.Errorf("expected metadata version=42 create=%v update=%v, got %+v", ct.AsTime(), ut.AsTime(), m)
				}
				return nil
			},
		},
	}
}
