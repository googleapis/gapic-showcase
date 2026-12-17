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
	"testing"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestMutationAndReadConverters(t *testing.T) {
	if ReadSpecToPB(nil) != nil || PropertyMaskToPB(nil) != nil || PropertyTransformToPB(nil) != nil || MutationSpecToPB(nil) != nil {
		t.Fatal("nil inputs should yield nil")
	}

	ts := timestamppb.New(time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC))
	ro := ReadSpecToPB(&harnesspb.ReadSpec{ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL})
	if ro.GetReadConsistency() != pb.ReadOptions_EVENTUAL {
		t.Fatalf("got %v, want EVENTUAL", ro.GetReadConsistency())
	}
	roTime := ReadSpecToPB(&harnesspb.ReadSpec{ReadTime: ts})
	if !roTime.GetReadTime().AsTime().Equal(ts.AsTime()) {
		t.Fatalf("read_time mismatch: got %v, want %v", roTime.GetReadTime(), ts)
	}

	bv := int64(7)
	mut := MutationSpecToPB(&harnesspb.MutationSpec{
		Op:                         harnesspb.MutationOp_MUTATION_OP_UPDATE,
		Entity:                     &harnesspb.EntitySpec{Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}},
		PropertyMask:               &harnesspb.PropertyMaskSpec{Paths: []string{}},
		BaseVersion:                &bv,
		ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
		Transforms: []*harnesspb.PropertyTransformSpec{
			{Property: "ts", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
			{Property: "n", TransformType: &harnesspb.PropertyTransformSpec_Increment{Increment: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 2}}}},
			{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_AppendMissingElements{AppendMissingElements: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}}}}}},
		},
	})

	want := &pb.Mutation{
		Operation:                  &pb.Mutation_Update{Update: &pb.Entity{Key: &pb.Key{Path: []*pb.Key_PathElement{{Kind: "K", IdType: &pb.Key_PathElement_Id{Id: 1}}}}, Properties: map[string]*pb.Value{}}},
		PropertyMask:               &pb.PropertyMask{Paths: []string{}},
		ConflictDetectionStrategy:  &pb.Mutation_BaseVersion{BaseVersion: 7},
		ConflictResolutionStrategy: pb.Mutation_FAIL,
		PropertyTransforms: []*pb.PropertyTransform{
			{Property: "ts", TransformType: &pb.PropertyTransform_SetToServerValue{SetToServerValue: pb.PropertyTransform_REQUEST_TIME}},
			{Property: "n", TransformType: &pb.PropertyTransform_Increment{Increment: &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 2}}}},
			{Property: "tags", TransformType: &pb.PropertyTransform_AppendMissingElements{AppendMissingElements: &pb.ArrayValue{Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "a"}}}}}},
		},
	}
	if diff := cmp.Diff(want, mut, protocmp.Transform()); diff != "" {
		t.Fatalf("MutationSpecToPB mismatch (-want +got):\n%s", diff)
	}
}
