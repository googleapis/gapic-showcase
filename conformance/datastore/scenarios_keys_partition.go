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
)

func keyDecodedPartitionScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyDecodedOutputsCarryFullPartition",
			Category: "keys",
			SpecRef:  "Spec §4.1, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p-srv", "db-srv", "")
				if err != nil {
					return err
				}
				defer cleanup()

				rel := nsStrKey("ns-srv", "Task", "k1")
				wantAbs := absStrKey("p-srv", "db-srv", "ns-srv", "Task", "k1")
				wantAlloc := absIntKey("p-srv", "db-srv", "ns-srv", "Task", 777)
				wireEnt := &pb.Entity{Key: KeyToPB(wantAbs), Properties: map[string]*pb.Value{"a": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: wireEnt}}}},
					Expectation{Method: "RunQuery", Resp: noMoreResultsResp(wireEnt)},
					Expectation{Method: "Commit", Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: KeyToPB(wantAlloc)}}}},
					Expectation{Method: "AllocateIds", Resp: &pb.AllocateIdsResponse{Keys: []*pb.Key{KeyToPB(wantAlloc)}}},
				)

				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: rel})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				if err := AssertHarnessKeyAbsoluteEqual(gr.Result.GetEntity().GetKey(), wantAbs); err != nil {
					return err
				}

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, NamespaceId: "ns-srv",
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				if len(qr.Entities) != 1 {
					return fmt.Errorf("expected 1 query entity, got %d", len(qr.Entities))
				}
				if err := AssertHarnessKeyAbsoluteEqual(qr.Entities[0].Key, wantAbs); err != nil {
					return err
				}

				inc := &harnesspb.KeySpec{Kind: harnesspb.KeyKind_KEY_KIND_INCOMPLETE, PartitionId: &harnesspb.PartitionSpec{NamespaceId: "ns-srv"}, Path: []*harnesspb.PathElementSpec{{Kind: "Task"}}}
				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: inc}})
				if err != nil {
					return err
				}
				if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				if err := AssertHarnessKeyAbsoluteEqual(pr.Key, wantAlloc); err != nil {
					return err
				}

				ar, err := env.Harness.AllocateIds(ctx, &harnesspb.AllocateIdsHarnessRequest{ClientId: cid, IncompleteKeys: []*harnesspb.KeySpec{inc}})
				if err != nil {
					return err
				}
				if err := CheckNoError(ar.Error, "AllocateIds"); err != nil {
					return err
				}
				return AssertHarnessKeyAbsoluteEqual(ar.AllocatedKeys[0], wantAlloc)
			},
		},
	}
}
