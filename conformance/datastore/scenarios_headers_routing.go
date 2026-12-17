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

func headerRoutingScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "HeaderDefaultDatabase",
			Category: "headers",
			SpecRef:  "Spec §3.1, §3.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "test-project", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				keySpec := strKey("Task", "missing")
				env.Server.Expect(Expectation{
					Method: "Lookup",
					Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
						lr := req.(*pb.LookupRequest)
						if lr.ProjectId != "test-project" || lr.DatabaseId != "" {
							return fmt.Errorf("got (%q,%q), want (test-project,\"\")", lr.ProjectId, lr.DatabaseId)
						}
						if err := AssertRoutingHeaders(md, "test-project", "", tr); err != nil {
							return err
						}
						return AssertWireKeyMatches(lr.Keys[0], keySpec, "test-project", "")
					},
					Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(keySpec)}}}},
				})

				resp, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: keySpec})
				if err != nil {
					return err
				}
				if err := CheckNoError(resp.Error, "Get"); err != nil {
					return err
				}
				if resp.Result.GetFound() {
					return fmt.Errorf("expected missing entity found=false, got %+v", resp.Result)
				}
				return nil
			},
		},
		{
			Name:     "HeaderNamedDatabaseRoutingAndEscaping",
			Category: "headers",
			SpecRef:  "Spec §3.1, §3.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				const proj, db = "proj-1", "test-db#1"
				cid, cleanup, err := env.NewClient(ctx, proj, db, "")
				if err != nil {
					return err
				}
				defer cleanup()

				checkHdrs := func(p, d string, md metadata.MD, tr harnesspb.Transport) error {
					if p != proj || d != db {
						return fmt.Errorf("got (%q,%q), want (%q,%q)", p, d, proj, db)
					}
					return AssertRoutingHeaders(md, proj, db, tr)
				}
				k := strKey("Task", "t1")
				wireK := &pb.Key{PartitionId: &pb.PartitionId{ProjectId: proj, DatabaseId: db}, Path: KeyToPB(k).Path}
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
							r := req.(*pb.CommitRequest)
							return checkHdrs(r.ProjectId, r.DatabaseId, md, tr)
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
							r := req.(*pb.LookupRequest)
							return checkHdrs(r.ProjectId, r.DatabaseId, md, tr)
						},
						Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: wireK}}}},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
							r := req.(*pb.RunQueryRequest)
							return checkHdrs(r.ProjectId, r.DatabaseId, md, tr)
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "AllocateIds",
						Validate: func(req proto.Message, md metadata.MD, tr harnesspb.Transport) error {
							r := req.(*pb.AllocateIdsRequest)
							return checkHdrs(r.ProjectId, r.DatabaseId, md, tr)
						},
						Resp: &pb.AllocateIdsResponse{Keys: []*pb.Key{wireK}},
					},
				)

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{
					ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k, Properties: map[string]*harnesspb.ValueSpec{"x": intVal(1)}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				ar, err := env.Harness.AllocateIds(ctx, &harnesspb.AllocateIdsHarnessRequest{ClientId: cid, IncompleteKeys: []*harnesspb.KeySpec{incompleteKey("Task")}})
				if err != nil {
					return err
				}
				return CheckNoError(ar.Error, "AllocateIds")
			},
		},
	}
}
