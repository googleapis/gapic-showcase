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
	"bytes"
	"context"
	"fmt"
	"strings"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func valueIndexingScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "ValueExcludeFromIndexesScalarAndLargeUnindexed",
			Category: "values",
			SpecRef:  "Spec §5.2, §5.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "large")
				bigStr := strings.Repeat("x", 2048)
				bigBlob := bytes.Repeat([]byte{0x42}, 2048)
				ent := &harnesspb.EntitySpec{
					Key: k,
					Properties: map[string]*harnesspb.ValueSpec{
						"big_s": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: bigStr}, ExcludeFromIndexes: true},
						"big_b": {ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: bigBlob}, ExcludeFromIndexes: true},
						"idx_s": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "indexed"}, ExcludeFromIndexes: false},
					},
				}

				var stored *pb.Entity
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Handle: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							if !up.Properties["big_s"].ExcludeFromIndexes || !up.Properties["big_b"].ExcludeFromIndexes || up.Properties["idx_s"].ExcludeFromIndexes {
								return nil, fmt.Errorf("unexpected scalar ExcludeFromIndexes flags on wire: %+v", up.Properties)
							}
							stored = proto.Clone(up).(*pb.Entity)
							return &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: stored.Key}}}, nil
						},
					},
					Expectation{
						Method: "Lookup",
						Handle: func(_ proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							return &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}, nil
						},
					},
				)

				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: ent}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				return AssertEntitySpecEqual(gr.Result.GetEntity(), ent)
			},
		},
		{
			Name:     "ValueExcludeFromIndexesArrayPropagation",
			Category: "values",
			SpecRef:  "Spec §5.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "arr-idx")
				ent := &harnesspb.EntitySpec{
					Key: k,
					Properties: map[string]*harnesspb.ValueSpec{
						"tags": {
							ExcludeFromIndexes: true,
							ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
								Values: []*harnesspb.ValueSpec{
									{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}, ExcludeFromIndexes: true},
									{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "b"}, ExcludeFromIndexes: true},
								},
							}},
						},
					},
				}

				var stored *pb.Entity
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Handle: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							arrProp := up.Properties["tags"]
							if arrProp.ExcludeFromIndexes {
								return nil, fmt.Errorf("wire array container MUST have exclude_from_indexes=false, got true")
							}
							elems := arrProp.GetArrayValue().GetValues()
							if len(elems) != 2 || !elems[0].ExcludeFromIndexes || !elems[1].ExcludeFromIndexes {
								return nil, fmt.Errorf("wire array elements MUST have exclude_from_indexes=true, got %+v", elems)
							}
							stored = proto.Clone(up).(*pb.Entity)
							return &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: stored.Key}}}, nil
						},
					},
					Expectation{
						Method: "Lookup",
						Handle: func(_ proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							return &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}, nil
						},
					},
				)

				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: ent}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				gotArr := gr.Result.GetEntity().GetProperties()["tags"]
				if gotArr == nil || !gotArr.ExcludeFromIndexes {
					return fmt.Errorf("expected round-tripped array ExcludeFromIndexes=true, got %+v", gotArr)
				}
				gotElems := gotArr.GetArrayValue().GetValues()
				if len(gotElems) != 2 || gotElems[0].GetStringValue() != "a" || gotElems[1].GetStringValue() != "b" {
					return fmt.Errorf("unexpected round-tripped array elements: %+v", gotElems)
				}
				return nil
			},
		},
	}
}
