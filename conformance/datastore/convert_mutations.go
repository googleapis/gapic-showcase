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
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ReadSpecToPB converts a harness ReadSpec into wire datastorepb.ReadOptions.
func ReadSpecToPB(r *harnesspb.ReadSpec) *pb.ReadOptions {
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

// PropertyMaskToPB converts a harness PropertyMaskSpec into a wire datastorepb.PropertyMask.
func PropertyMaskToPB(m *harnesspb.PropertyMaskSpec) *pb.PropertyMask {
	if m == nil {
		return nil
	}
	paths := make([]string, len(m.Paths))
	copy(paths, m.Paths)
	return &pb.PropertyMask{Paths: paths}
}

// PropertyTransformToPB converts a harness PropertyTransformSpec into a wire datastorepb.PropertyTransform.
func PropertyTransformToPB(t *harnesspb.PropertyTransformSpec) *pb.PropertyTransform {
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
		out.TransformType = &pb.PropertyTransform_Increment{Increment: ValueToPB(tt.Increment)}
	case *harnesspb.PropertyTransformSpec_Maximum:
		out.TransformType = &pb.PropertyTransform_Maximum{Maximum: ValueToPB(tt.Maximum)}
	case *harnesspb.PropertyTransformSpec_Minimum:
		out.TransformType = &pb.PropertyTransform_Minimum{Minimum: ValueToPB(tt.Minimum)}
	case *harnesspb.PropertyTransformSpec_AppendMissingElements:
		var vals []*pb.Value
		if tt.AppendMissingElements != nil {
			for _, v := range tt.AppendMissingElements.Values {
				vals = append(vals, ValueToPB(v))
			}
		}
		out.TransformType = &pb.PropertyTransform_AppendMissingElements{
			AppendMissingElements: &pb.ArrayValue{Values: vals},
		}
	case *harnesspb.PropertyTransformSpec_RemoveAllFromArray:
		var vals []*pb.Value
		if tt.RemoveAllFromArray != nil {
			for _, v := range tt.RemoveAllFromArray.Values {
				vals = append(vals, ValueToPB(v))
			}
		}
		out.TransformType = &pb.PropertyTransform_RemoveAllFromArray{
			RemoveAllFromArray: &pb.ArrayValue{Values: vals},
		}
	}
	return out
}

// ConflictResolutionStrategyToPB maps a harness conflict strategy to wire datastorepb.Mutation_ConflictResolutionStrategy.
func ConflictResolutionStrategyToPB(s harnesspb.ConflictResolutionStrategySpec) pb.Mutation_ConflictResolutionStrategy {
	switch s {
	case harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE:
		return pb.Mutation_SERVER_VALUE
	case harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL:
		return pb.Mutation_FAIL
	default:
		return pb.Mutation_STRATEGY_UNSPECIFIED
	}
}

// MutationSpecToPB converts a harness MutationSpec into a wire datastorepb.Mutation.
func MutationSpecToPB(m *harnesspb.MutationSpec) *pb.Mutation {
	if m == nil {
		return nil
	}
	out := &pb.Mutation{
		PropertyMask:               PropertyMaskToPB(m.PropertyMask),
		ConflictResolutionStrategy: ConflictResolutionStrategyToPB(m.ConflictResolutionStrategy),
	}
	for _, tr := range m.Transforms {
		out.PropertyTransforms = append(out.PropertyTransforms, PropertyTransformToPB(tr))
	}
	switch m.Op {
	case harnesspb.MutationOp_MUTATION_OP_INSERT:
		out.Operation = &pb.Mutation_Insert{Insert: EntityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_UPSERT:
		out.Operation = &pb.Mutation_Upsert{Upsert: EntityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_UPDATE:
		out.Operation = &pb.Mutation_Update{Update: EntityToPB(m.Entity)}
	case harnesspb.MutationOp_MUTATION_OP_DELETE:
		out.Operation = &pb.Mutation_Delete{Delete: KeyToPB(m.DeleteKey)}
	}
	if m.BaseVersion != nil {
		out.ConflictDetectionStrategy = &pb.Mutation_BaseVersion{BaseVersion: *m.BaseVersion}
	} else if m.UpdateTime != nil {
		out.ConflictDetectionStrategy = &pb.Mutation_UpdateTime{UpdateTime: timestamppb.New(m.UpdateTime.AsTime())}
	}
	return out
}
