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

	t.Run("unsupported_options", func(t *testing.T) {
		for _, test := range []struct {
			name string
			spec *harnesspb.MutationSpec
		}{
			{
				name: "base_version",
				spec: &harnesspb.MutationSpec{BaseVersion: new(int64(5))},
			},
			{
				name: "conflict_resolution_strategy",
				spec: &harnesspb.MutationSpec{
					ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
				},
			},
			{
				name: "insert_with_property_mask",
				spec: &harnesspb.MutationSpec{
					Op:           harnesspb.MutationOp_MUTATION_OP_INSERT,
					PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}},
				},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				if _, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{test.spec}); !errors.Is(err, errFeatureNotImplemented) {
					t.Errorf("mutationsFromSpec() err = %v, want %v", err, errFeatureNotImplemented)
				}
			})
		}
	})

	t.Run("valid_update_with_transforms", func(t *testing.T) {
		muts, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{{
			Op:           harnesspb.MutationOp_MUTATION_OP_UPDATE,
			Entity:       &harnesspb.EntitySpec{Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}},
			PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}},
			Transforms: []*harnesspb.PropertyTransformSpec{
				{Property: "ts", TransformType: &harnesspb.PropertyTransformSpec_SetToServerValue{SetToServerValue: harnesspb.ServerValueSpec_SERVER_VALUE_REQUEST_TIME}},
				{Property: "tags", TransformType: &harnesspb.PropertyTransformSpec_AppendMissingElements{AppendMissingElements: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "x"}}}}}},
			},
		}})
		if err != nil {
			t.Fatal(err)
		}
		if len(muts) != 1 {
			t.Errorf("len(muts) = %d, want 1", len(muts))
		}
	})
}
