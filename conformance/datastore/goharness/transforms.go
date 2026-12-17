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
	"fmt"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func transformsFromSpec(entry *clientEntry, specs []*harnesspb.PropertyTransformSpec) ([]ds.PropertyTransform, error) {
	out := make([]ds.PropertyTransform, 0, len(specs))
	for _, ts := range specs {
		switch tt := ts.TransformType.(type) {
		case *harnesspb.PropertyTransformSpec_SetToServerValue:
			out = append(out, ds.SetToServerTime(ts.Property))
		case *harnesspb.PropertyTransformSpec_Increment:
			v, err := valueFromSpec(entry, tt.Increment, "")
			if err != nil {
				return nil, err
			}
			out = append(out, ds.Increment(ts.Property, v))
		case *harnesspb.PropertyTransformSpec_Maximum:
			v, err := valueFromSpec(entry, tt.Maximum, "")
			if err != nil {
				return nil, err
			}
			out = append(out, ds.Maximum(ts.Property, v))
		case *harnesspb.PropertyTransformSpec_Minimum:
			v, err := valueFromSpec(entry, tt.Minimum, "")
			if err != nil {
				return nil, err
			}
			out = append(out, ds.Minimum(ts.Property, v))
		case *harnesspb.PropertyTransformSpec_AppendMissingElements:
			elems, err := arraySpecValues(entry, tt.AppendMissingElements)
			if err != nil {
				return nil, err
			}
			out = append(out, ds.AppendMissingElements(ts.Property, elems...))
		case *harnesspb.PropertyTransformSpec_RemoveAllFromArray:
			elems, err := arraySpecValues(entry, tt.RemoveAllFromArray)
			if err != nil {
				return nil, err
			}
			out = append(out, ds.RemoveAllFromArray(ts.Property, elems...))
		}
	}
	return out, nil
}

func arraySpecValues(entry *clientEntry, arr *harnesspb.ArraySpec) ([]any, error) {
	if arr == nil {
		return nil, nil
	}
	elems := make([]any, 0, len(arr.Values))
	for _, ev := range arr.Values {
		gv, err := valueFromSpec(entry, ev, "")
		if err != nil {
			return nil, err
		}
		elems = append(elems, gv)
	}
	return elems, nil
}

func mutationsFromSpec(entry *clientEntry, specs []*harnesspb.MutationSpec) ([]*ds.Mutation, error) {
	muts := make([]*ds.Mutation, 0, len(specs))
	for _, m := range specs {
		if m.BaseVersion != nil || m.UpdateTime != nil {
			return nil, fmt.Errorf("%w: cloud.google.com/go/datastore does not support mutation conflict preconditions", errFeatureNotImplemented)
		}
		if m.ConflictResolutionStrategy != harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_UNSPECIFIED {
			return nil, fmt.Errorf("%w: cloud.google.com/go/datastore does not support ConflictResolutionStrategy", errFeatureNotImplemented)
		}
		var mut *ds.Mutation
		switch m.Op {
		case harnesspb.MutationOp_MUTATION_OP_INSERT:
			if m.PropertyMask != nil {
				return nil, fmt.Errorf("%w: PropertyMask cannot be applied to Insert", errFeatureNotImplemented)
			}
			k, d, err := entityToDynamic(entry, m.Entity, "")
			if err != nil {
				return nil, err
			}
			mut = ds.NewInsert(k, d)
		case harnesspb.MutationOp_MUTATION_OP_UPSERT:
			k, d, err := entityToDynamic(entry, m.Entity, "")
			if err != nil {
				return nil, err
			}
			mut = ds.NewUpsert(k, d)
		case harnesspb.MutationOp_MUTATION_OP_UPDATE:
			k, d, err := entityToDynamic(entry, m.Entity, "")
			if err != nil {
				return nil, err
			}
			mut = ds.NewUpdate(k, d)
		case harnesspb.MutationOp_MUTATION_OP_DELETE:
			dk := m.DeleteKey
			if dk == nil && m.Entity != nil {
				dk = m.Entity.Key
			}
			dsKey, err := keyFromSpec(entry, dk, "")
			if err != nil {
				return nil, err
			}
			mut = ds.NewDelete(dsKey)
		}
		if m.PropertyMask != nil {
			mut = mut.WithPropertyMask(m.PropertyMask.Paths...)
		}
		if len(m.Transforms) > 0 {
			trs, err := transformsFromSpec(entry, m.Transforms)
			if err != nil {
				return nil, err
			}
			mut = mut.WithTransforms(trs...)
		}
		muts = append(muts, mut)
	}
	return muts, nil
}
