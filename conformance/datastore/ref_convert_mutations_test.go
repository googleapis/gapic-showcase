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
	"slices"
	"testing"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestReadSpecToPB(t *testing.T) {
	ts := timestamppb.New(time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC))
	for _, test := range []struct {
		name string
		in   *harnesspb.ReadSpec
		want *pb.ReadOptions
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: &harnesspb.ReadSpec{}, want: &pb.ReadOptions{}},
		{
			name: "strong",
			in:   &harnesspb.ReadSpec{ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_STRONG},
			want: &pb.ReadOptions{ConsistencyType: &pb.ReadOptions_ReadConsistency_{ReadConsistency: pb.ReadOptions_STRONG}},
		},
		{
			name: "eventual",
			in:   &harnesspb.ReadSpec{ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL},
			want: &pb.ReadOptions{ConsistencyType: &pb.ReadOptions_ReadConsistency_{ReadConsistency: pb.ReadOptions_EVENTUAL}},
		},
		{
			name: "read_time",
			in:   &harnesspb.ReadSpec{ReadTime: ts},
			want: &pb.ReadOptions{ConsistencyType: &pb.ReadOptions_ReadTime{ReadTime: ts}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := readSpecToPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPropertyMaskToPB(t *testing.T) {
	for _, test := range []struct {
		name string
		in   *harnesspb.PropertyMaskSpec
		want *pb.PropertyMask
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: &harnesspb.PropertyMaskSpec{}, want: &pb.PropertyMask{}},
		{
			name: "paths",
			in:   &harnesspb.PropertyMaskSpec{Paths: []string{"title", "done"}},
			want: &pb.PropertyMask{Paths: []string{"title", "done"}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := propertyMaskToPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPropertyTransformToPB(t *testing.T) {
	for _, test := range []struct {
		name string
		in   *harnesspb.PropertyTransformSpec
		want *pb.PropertyTransform
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: &harnesspb.PropertyTransformSpec{}, want: &pb.PropertyTransform{}},
		{
			name: "set_to_server_value",
			in:   &harnesspb.PropertyTransformSpec{Property: "ts", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
			want: &pb.PropertyTransform{Property: "ts", TransformType: &pb.PropertyTransform_SetToServerValue{SetToServerValue: pb.PropertyTransform_REQUEST_TIME}},
		},
		{
			name: "increment",
			in:   &harnesspb.PropertyTransformSpec{Property: "n", TransformType: &harnesspb.PropertyTransformSpec_Increment{Increment: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 2}}}},
			want: &pb.PropertyTransform{Property: "n", TransformType: &pb.PropertyTransform_Increment{Increment: &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 2}}}},
		},
		{
			name: "maximum",
			in:   &harnesspb.PropertyTransformSpec{Property: "hi", TransformType: &harnesspb.PropertyTransformSpec_Maximum{Maximum: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 10}}}},
			want: &pb.PropertyTransform{Property: "hi", TransformType: &pb.PropertyTransform_Maximum{Maximum: &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 10}}}},
		},
		{
			name: "minimum",
			in:   &harnesspb.PropertyTransformSpec{Property: "lo", TransformType: &harnesspb.PropertyTransformSpec_Minimum{Minimum: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 1}}}},
			want: &pb.PropertyTransform{Property: "lo", TransformType: &pb.PropertyTransform_Minimum{Minimum: &pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}},
		},
		{
			name: "append_missing_elements",
			in:   &harnesspb.PropertyTransformSpec{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_AppendMissingElements{AppendMissingElements: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}}}}}},
			want: &pb.PropertyTransform{Property: "tags", TransformType: &pb.PropertyTransform_AppendMissingElements{AppendMissingElements: &pb.ArrayValue{Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "a"}}}}}},
		},
		{
			name: "remove_all_from_array",
			in:   &harnesspb.PropertyTransformSpec{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_RemoveAllFromArray{RemoveAllFromArray: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "b"}}}}}},
			want: &pb.PropertyTransform{Property: "tags", TransformType: &pb.PropertyTransform_RemoveAllFromArray{RemoveAllFromArray: &pb.ArrayValue{Values: []*pb.Value{{ValueType: &pb.Value_StringValue{StringValue: "b"}}}}}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := propertyTransformToPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMutationSpecToPB_Nil(t *testing.T) {
	if got := mutationSpecToPB(nil); got != nil {
		t.Errorf("mutationSpecToPB(nil) = %v, want nil", got)
	}
}

func TestMutationSpecToPB_Empty(t *testing.T) {
	got := mutationSpecToPB(&harnesspb.MutationSpec{})
	if diff := cmp.Diff(&pb.Mutation{}, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestMutationSpecToPB_Insert(t *testing.T) {
	keySpec := &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}
	keyPB := &pb.Key{Path: []*pb.Key_PathElement{{Kind: "K", IdType: &pb.Key_PathElement_Id{Id: 1}}}}
	want := &pb.Mutation{
		Operation: &pb.Mutation_Insert{Insert: &pb.Entity{Key: keyPB, Properties: map[string]*pb.Value{}}},
	}
	got := mutationSpecToPB(&harnesspb.MutationSpec{
		Op:     harnesspb.MutationOp_MUTATION_OP_INSERT,
		Entity: &harnesspb.EntitySpec{Key: keySpec},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestMutationSpecToPB_Upsert(t *testing.T) {
	keySpec := &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}
	keyPB := &pb.Key{Path: []*pb.Key_PathElement{{Kind: "K", IdType: &pb.Key_PathElement_Id{Id: 1}}}}
	want := &pb.Mutation{
		Operation: &pb.Mutation_Upsert{Upsert: &pb.Entity{Key: keyPB, Properties: map[string]*pb.Value{}}},
	}
	got := mutationSpecToPB(&harnesspb.MutationSpec{
		Op:     harnesspb.MutationOp_MUTATION_OP_UPSERT,
		Entity: &harnesspb.EntitySpec{Key: keySpec},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestMutationSpecToPB_UpdateWithBaseVersionAndTransforms(t *testing.T) {
	keySpec := &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}
	keyPB := &pb.Key{Path: []*pb.Key_PathElement{{Kind: "K", IdType: &pb.Key_PathElement_Id{Id: 1}}}}
	want := &pb.Mutation{
		Operation:                  &pb.Mutation_Update{Update: &pb.Entity{Key: keyPB, Properties: map[string]*pb.Value{}}},
		PropertyMask:               &pb.PropertyMask{Paths: []string{}},
		ConflictDetectionStrategy:  &pb.Mutation_BaseVersion{BaseVersion: 7},
		ConflictResolutionStrategy: pb.Mutation_FAIL,
		PropertyTransforms: []*pb.PropertyTransform{
			{Property: "ts", TransformType: &pb.PropertyTransform_SetToServerValue{SetToServerValue: pb.PropertyTransform_REQUEST_TIME}},
		},
	}
	got := mutationSpecToPB(&harnesspb.MutationSpec{
		Op:                         harnesspb.MutationOp_MUTATION_OP_UPDATE,
		Entity:                     &harnesspb.EntitySpec{Key: keySpec},
		PropertyMask:               &harnesspb.PropertyMaskSpec{Paths: []string{}},
		BaseVersion:                new(int64(7)),
		ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
		Transforms: []*harnesspb.PropertyTransformSpec{
			{Property: "ts", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestMutationSpecToPB_DeleteWithUpdateTimeAndServerValue(t *testing.T) {
	ts := timestamppb.New(time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC))
	keySpec := &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}
	keyPB := &pb.Key{Path: []*pb.Key_PathElement{{Kind: "K", IdType: &pb.Key_PathElement_Id{Id: 1}}}}
	want := &pb.Mutation{
		Operation:                  &pb.Mutation_Delete{Delete: keyPB},
		ConflictDetectionStrategy:  &pb.Mutation_UpdateTime{UpdateTime: ts},
		ConflictResolutionStrategy: pb.Mutation_SERVER_VALUE,
	}
	got := mutationSpecToPB(&harnesspb.MutationSpec{
		Op:                         harnesspb.MutationOp_MUTATION_OP_DELETE,
		DeleteKey:                  keySpec,
		UpdateTime:                 ts,
		ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE,
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func readSpecToPB(r *harnesspb.ReadSpec) *pb.ReadOptions {
	if r == nil {
		return nil
	}
	out := &pb.ReadOptions{}
	switch r.ReadConsistency {
	case harnesspb.ReadConsistencySpec_READ_CONSISTENCY_STRONG:
		out.ConsistencyType = &pb.ReadOptions_ReadConsistency_{ReadConsistency: pb.ReadOptions_STRONG}
	case harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL:
		out.ConsistencyType = &pb.ReadOptions_ReadConsistency_{ReadConsistency: pb.ReadOptions_EVENTUAL}
	}
	if r.ReadTime != nil {
		out.ConsistencyType = &pb.ReadOptions_ReadTime{ReadTime: timestamppb.New(r.ReadTime.AsTime())}
	}
	return out
}

func propertyMaskToPB(m *harnesspb.PropertyMaskSpec) *pb.PropertyMask {
	if m == nil {
		return nil
	}
	return &pb.PropertyMask{Paths: slices.Clone(m.Paths)}
}

func propertyTransformToPB(t *harnesspb.PropertyTransformSpec) *pb.PropertyTransform {
	if t == nil {
		return nil
	}
	out := &pb.PropertyTransform{Property: t.Property}
	switch tt := t.TransformType.(type) {
	case *harnesspb.PropertyTransformSpec_SetToServerValue:
		sv := pb.PropertyTransform_SERVER_VALUE_UNSPECIFIED
		if tt.SetToServerValue == harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME {
			sv = pb.PropertyTransform_REQUEST_TIME
		}
		out.TransformType = &pb.PropertyTransform_SetToServerValue{SetToServerValue: sv}
	case *harnesspb.PropertyTransformSpec_Increment:
		out.TransformType = &pb.PropertyTransform_Increment{Increment: valueToPB(tt.Increment)}
	case *harnesspb.PropertyTransformSpec_Maximum:
		out.TransformType = &pb.PropertyTransform_Maximum{Maximum: valueToPB(tt.Maximum)}
	case *harnesspb.PropertyTransformSpec_Minimum:
		out.TransformType = &pb.PropertyTransform_Minimum{Minimum: valueToPB(tt.Minimum)}
	case *harnesspb.PropertyTransformSpec_AppendMissingElements:
		var vals []*pb.Value
		if tt.AppendMissingElements != nil {
			for _, v := range tt.AppendMissingElements.Values {
				vals = append(vals, valueToPB(v))
			}
		}
		out.TransformType = &pb.PropertyTransform_AppendMissingElements{
			AppendMissingElements: &pb.ArrayValue{Values: vals},
		}
	case *harnesspb.PropertyTransformSpec_RemoveAllFromArray:
		var vals []*pb.Value
		if tt.RemoveAllFromArray != nil {
			for _, v := range tt.RemoveAllFromArray.Values {
				vals = append(vals, valueToPB(v))
			}
		}
		out.TransformType = &pb.PropertyTransform_RemoveAllFromArray{
			RemoveAllFromArray: &pb.ArrayValue{Values: vals},
		}
	}
	return out
}

func conflictResolutionStrategyToPB(s harnesspb.ConflictResolutionStrategySpec) pb.Mutation_ConflictResolutionStrategy {
	switch s {
	case harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE:
		return pb.Mutation_SERVER_VALUE
	case harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL:
		return pb.Mutation_FAIL
	default:
		return pb.Mutation_STRATEGY_UNSPECIFIED
	}
}

func mutationSpecToPB(m *harnesspb.MutationSpec) *pb.Mutation {
	if m == nil {
		return nil
	}
	out := &pb.Mutation{
		PropertyMask:               propertyMaskToPB(m.PropertyMask),
		ConflictResolutionStrategy: conflictResolutionStrategyToPB(m.ConflictResolutionStrategy),
	}
	for _, tr := range m.Transforms {
		out.PropertyTransforms = append(out.PropertyTransforms, propertyTransformToPB(tr))
	}
	switch m.Op {
	case harnesspb.MutationOp_MUTATION_OP_INSERT:
		out.Operation = &pb.Mutation_Insert{Insert: entityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_UPSERT:
		out.Operation = &pb.Mutation_Upsert{Upsert: entityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_UPDATE:
		out.Operation = &pb.Mutation_Update{Update: entityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_DELETE:
		out.Operation = &pb.Mutation_Delete{Delete: keyToPB(m.DeleteKey)}
	}
	switch {
	case m.BaseVersion != nil:
		out.ConflictDetectionStrategy = &pb.Mutation_BaseVersion{BaseVersion: *m.BaseVersion}
	case m.UpdateTime != nil:
		out.ConflictDetectionStrategy = &pb.Mutation_UpdateTime{UpdateTime: timestamppb.New(m.UpdateTime.AsTime())}
	}
	return out
}
