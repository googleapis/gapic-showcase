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

func keyForeignScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyForeignNamespaceValueRoundTripAndLookup",
			Category: "keys",
			SpecRef:  "Spec §4.1, §5.2, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Holder", "h1")
				wireK := KeyToPB(absStrKey("p1", "", "", "Holder", "h1"))
				foreignRef := &pb.Key{PartitionId: &pb.PartitionId{ProjectId: "p1", NamespaceId: "other-ns"}, Path: []*pb.Key_PathElement{{Kind: "Target", IdType: &pb.Key_PathElement_Name{Name: "t1"}}}}
				stored := &pb.Entity{Key: wireK, Properties: map[string]*pb.Value{
					"ref": {ValueType: &pb.Value_KeyValue{KeyValue: foreignRef}},
					"x":   {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
				}}

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							gotRef := up.Properties["ref"].GetKeyValue()
							if gotRef.GetPartitionId().GetNamespaceId() != "other-ns" {
								return fmt.Errorf("foreign key_value namespace lost: %+v", gotRef)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							lk := req.(*pb.LookupRequest).Keys[0]
							if lk.GetPartitionId().GetNamespaceId() != "other-ns" {
								return fmt.Errorf("subsequent Get lost foreign namespace: %+v", lk)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: foreignRef}}}},
					},
				)

				rm, err := env.Harness.RoundTripModify(ctx, &harnesspb.RoundTripModifyHarnessRequest{
					ClientId: cid, Key: k, ReplaceProperties: map[string]*harnesspb.ValueSpec{"x": intVal(2)},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(rm.Error, "RoundTripModify"); err != nil {
					return err
				}
				decodedRef := rm.ReadEntity.GetProperties()["ref"].GetKeyValue()
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: decodedRef})
				if err != nil {
					return err
				}
				return CheckNoError(gr.Error, "Get decoded ref")
			},
		},
		{
			Name:     "KeyEmbeddedIncompleteKeyPreservesPartition",
			Category: "keys",
			SpecRef:  "Spec §4.1, §5.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "d1")
				wireK := KeyToPB(absStrKey("p1", "", "", "Doc", "d1"))
				embKey := &pb.Key{PartitionId: &pb.PartitionId{NamespaceId: "foreign-ns"}, Path: []*pb.Key_PathElement{{Kind: "Draft"}}}
				stored := &pb.Entity{Key: wireK, Properties: map[string]*pb.Value{
					"nested": {ValueType: &pb.Value_EntityValue{EntityValue: &pb.Entity{Key: embKey, Properties: map[string]*pb.Value{"k": {ValueType: &pb.Value_StringValue{StringValue: "v"}}}}}},
					"x":      {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}},
				}}

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							gotEmb := up.Properties["nested"].GetEntityValue().GetKey()
							if !isIncompleteWireKey(gotEmb) || gotEmb.GetPartitionId().GetNamespaceId() != "foreign-ns" {
								return fmt.Errorf("embedded incomplete key/partition altered: %+v", gotEmb)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
				)

				rm, err := env.Harness.RoundTripModify(ctx, &harnesspb.RoundTripModifyHarnessRequest{
					ClientId: cid, Key: k, ReplaceProperties: map[string]*harnesspb.ValueSpec{"x": intVal(99)},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(rm.Error, "RoundTripModify"); err != nil {
					return err
				}
				embSpec := rm.ReadEntity.GetProperties()["nested"].GetEntityValue().GetKey()
				if embSpec.GetKind() != harnesspb.KeyKind_KEY_KIND_INCOMPLETE || embSpec.GetPartitionId().GetNamespaceId() != "foreign-ns" {
					return fmt.Errorf("read embedded key mismatch: %+v", embSpec)
				}
				return nil
			},
		},
	}
}
