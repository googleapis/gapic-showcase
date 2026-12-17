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

func headerNamespaceScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "HeaderClientDefaultNamespace",
			Category: "headers",
			SpecRef:  "Spec §3.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "tenant-a")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Item", "x")
				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							lr := req.(*pb.LookupRequest)
							if got := lr.Keys[0].GetPartitionId().GetNamespaceId(); got != "tenant-a" {
								return fmt.Errorf("Lookup namespace=%q, want tenant-a", got)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: KeyToPB(nsStrKey("tenant-a", "Item", "x"))}}}},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							qr := req.(*pb.RunQueryRequest)
							if got := qr.GetPartitionId().GetNamespaceId(); got != "tenant-a" {
								return fmt.Errorf("RunQuery namespace=%q, want tenant-a", got)
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					},
				)
				if gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k}); err != nil {
					return err
				} else if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Item"}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr.Error, "RunQuery")
			},
		},
		{
			Name:     "HeaderPerRequestNamespaceOverrides",
			Category: "headers",
			SpecRef:  "Spec §3.1, §4.1, §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "default-ns")
				if err != nil {
					return err
				}
				defer cleanup()

				relK := strKey("Task", "rel")
				absForeign := absStrKey("p1", "", "foreign-ns", "Task", "abs")
				wireRel := &pb.Key{PartitionId: &pb.PartitionId{ProjectId: "p1", NamespaceId: "override-ns"}, Path: KeyToPB(relK).Path}
				wireAbs := &pb.Key{PartitionId: &pb.PartitionId{ProjectId: "p1", NamespaceId: "foreign-ns"}, Path: KeyToPB(absForeign).Path}

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							lr := req.(*pb.LookupRequest)
							if len(lr.Keys) != 2 || lr.Keys[0].GetPartitionId().GetNamespaceId() != "override-ns" || lr.Keys[1].GetPartitionId().GetNamespaceId() != "foreign-ns" {
								return fmt.Errorf("unexpected Lookup namespaces: %+v", lr.Keys)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: wireRel}}, {Entity: &pb.Entity{Key: wireAbs}}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							k := req.(*pb.CommitRequest).Mutations[0].GetUpsert().GetKey()
							if k.GetPartitionId().GetNamespaceId() != "override-ns" {
								return fmt.Errorf("Commit namespace=%q, want override-ns", k.GetPartitionId().GetNamespaceId())
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireRel}}},
					},
					Expectation{
						Method: "AllocateIds",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							k := req.(*pb.AllocateIdsRequest).Keys[0]
							if k.GetPartitionId().GetNamespaceId() != "override-ns" {
								return fmt.Errorf("AllocateIds namespace=%q, want override-ns", k.GetPartitionId().GetNamespaceId())
							}
							return nil
						},
						Resp: &pb.AllocateIdsResponse{Keys: []*pb.Key{wireRel}},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if ns := req.(*pb.RunQueryRequest).GetPartitionId().GetNamespaceId(); ns != "override-ns" {
								return fmt.Errorf("RunQuery namespace=%q, want override-ns", ns)
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if ns := req.(*pb.RunAggregationQueryRequest).GetPartitionId().GetNamespaceId(); ns != "override-ns" {
								return fmt.Errorf("RunAggregationQuery namespace=%q, want override-ns", ns)
							}
							return nil
						},
						Resp: &pb.RunAggregationQueryResponse{Batch: &pb.AggregationResultBatch{}},
					},
				)

				if mr, err := env.Harness.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{ClientId: cid, NamespaceId: "override-ns", Keys: []*harnesspb.KeySpec{relK, absForeign}}); err != nil {
					return err
				} else if err := CheckNoError(mr.Error, "GetMulti"); err != nil {
					return err
				}
				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, NamespaceId: "override-ns", Entity: &harnesspb.EntitySpec{Key: relK}}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				if ar, err := env.Harness.AllocateIds(ctx, &harnesspb.AllocateIdsHarnessRequest{ClientId: cid, NamespaceId: "override-ns", IncompleteKeys: []*harnesspb.KeySpec{incompleteKey("Task")}}); err != nil {
					return err
				} else if err := CheckNoError(ar.Error, "AllocateIds"); err != nil {
					return err
				}
				if qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{ClientId: cid, NamespaceId: "override-ns", QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}}}); err != nil {
					return err
				} else if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				aqr, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId: cid, NamespaceId: "override-ns",
					BaseQuery:    &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(aqr.Error, "RunAggregationQuery")
			},
		},
	}
}
