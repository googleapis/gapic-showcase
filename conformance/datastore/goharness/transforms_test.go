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

package goharness

import (
	"errors"
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestMutationsAndTransformsFromSpec(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	bv := int64(5)
	if _, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{{BaseVersion: &bv}}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for BaseVersion, got %v", err)
	}
	if _, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{{
		ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
	}}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for ConflictResolutionStrategy, got %v", err)
	}

	muts, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{{
		Op:           harnesspb.MutationOp_MUTATION_OP_UPDATE,
		Entity:       &harnesspb.EntitySpec{Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}},
		PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}},
		Transforms: []*harnesspb.PropertyTransformSpec{
			{Property: "ts", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
			{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_AppendMissingElements{AppendMissingElements: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "x"}}}}}},
		},
	}})
	if err != nil || len(muts) != 1 {
		t.Fatalf("mutationsFromSpec failed: muts=%v err=%v", muts, err)
	}
}
