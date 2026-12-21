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

func TestValidateTransactionStepsSupport_UnsupportedSteps(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}

	for _, test := range []struct {
		name string
		step *harnesspb.TransactionStep
	}{
		{
			name: "get_namespace",
			step: &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{NamespaceId: "ns1"}}},
		},
		{
			name: "get_multi_property_mask",
			step: &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_GetMulti{
				GetMulti: &harnesspb.TxGetMultiStep{PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}}},
			}},
		},
		{
			name: "run_query_gql",
			step: &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_RunQuery{RunQuery: &harnesspb.TxRunQueryStep{
				QuerySpec: &harnesspb.TxRunQueryStep_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT *"}},
			}}},
		},
		{
			name: "run_aggregation_count_upto",
			step: &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_RunAggregationQuery{
				RunAggregationQuery: &harnesspb.TxRunAggregationQueryStep{
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, UpTo: new(int64(1))}},
				},
			}},
		},
		{
			name: "mutate_conflict_resolution_strategy",
			step: &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
				Mutations: []*harnesspb.MutationSpec{{
					ConflictResolutionStrategy: harnesspb.ConflictResolutionStrategySpec_CONFLICT_RESOLUTION_STRATEGY_FAIL,
				}},
			}}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if gotErr := validateTransactionStepsSupport(entry, []*harnesspb.TransactionStep{test.step}); !errors.Is(gotErr, errFeatureNotImplemented) {
				t.Errorf("validateTransactionStepsSupport() err = %v, want %v", gotErr, errFeatureNotImplemented)
			}
		})
	}
}

func TestValidateTransactionStepsSupport_ValidStep(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	okStep := &harnesspb.TransactionStep{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
		Mutations: []*harnesspb.MutationSpec{{
			Op:     harnesspb.MutationOp_MUTATION_OP_UPSERT,
			Entity: &harnesspb.EntitySpec{Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}}},
		}},
	}}}
	if err := validateTransactionStepsSupport(entry, []*harnesspb.TransactionStep{okStep}); err != nil {
		t.Errorf("validateTransactionStepsSupport(valid) error = %v", err)
	}
}

func TestApplyTxMutations_UnsupportedBaseVersion(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := applyTxMutations(entry, nil, &harnesspb.TxMutateStep{
		Mutations: []*harnesspb.MutationSpec{{BaseVersion: new(int64(1))}},
	}, map[string]*ds.PendingKey{}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("applyTxMutations(BaseVersion) err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func TestApplyTxMutations_UnsupportedForeignDelete(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := applyTxMutations(entry, nil, &harnesspb.TxMutateStep{
		UseConvenienceMethods: true,
		Mutations:             []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_DELETE, DeleteKey: &harnesspb.KeySpec{Kind: harnesspb.KeyKind_KEY_KIND_ABSOLUTE, PartitionId: &harnesspb.PartitionSpec{ProjectId: "other"}}}},
	}, map[string]*ds.PendingKey{}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("applyTxMutations(convenience foreign delete) err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}
