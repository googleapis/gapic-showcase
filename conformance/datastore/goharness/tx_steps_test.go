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

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestValidateTransactionStepsSupport(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	steps := []*harnesspb.TransactionStep{
		{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{NamespaceId: "ns1"}}},
		{Step: &harnesspb.TransactionStep_GetMulti{GetMulti: &harnesspb.TxGetMultiStep{PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}}}}},
		{Step: &harnesspb.TransactionStep_RunQuery{RunQuery: &harnesspb.TxRunQueryStep{
			QuerySpec: &harnesspb.TxRunQueryStep_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT *"}},
		}}},
		{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
			Mutations: []*harnesspb.MutationSpec{{
				ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
			}},
		}}},
	}
	for i, s := range steps {
		if err := validateTransactionStepsSupport(entry, []*harnesspb.TransactionStep{s}); !errors.Is(err, errFeatureNotImplemented) {
			t.Fatalf("step %d: expected errFeatureNotImplemented, got %v", i, err)
		}
	}
	okStep := &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
		Mutations: []*harnesspb.MutationSpec{{
			Op:     harnesspb.MutationOp_MUTATION_OP_UPSERT,
			Entity: &harnesspb.EntitySpec{Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}},
		}},
	}}}
	if err := validateTransactionStepsSupport(entry, []*harnesspb.TransactionStep{okStep}); err != nil {
		t.Fatalf("expected valid step to pass validation: %v", err)
	}

	bv := int64(1)
	if _, err := applyTxMutations(entry, nil, &harnesspb.TxMutateStep{
		Mutations: []*harnesspb.MutationSpec{{BaseVersion: &bv}},
	}, map[string]*ds.PendingKey{}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented from applyTxMutations, got %v", err)
	}
	if _, err := applyTxMutations(entry, nil, &harnesspb.TxMutateStep{
		UseConvenienceMethods: true,
		Mutations:             []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: &harnesspb.KeySpec{Kind: harnesspb.KeyKind_KEY_KIND_ABSOLUTE, PartitionId: &harnesspb.PartitionSpec{ProjectId: "other"}}}},
	}, map[string]*ds.PendingKey{}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented from convenience delete, got %v", err)
	}
}
