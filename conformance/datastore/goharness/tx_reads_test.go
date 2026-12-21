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

func TestRunTxGet_ForeignKeyError(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := runTxGet(entry, nil, &harnesspb.TxGetStep{Key: foreignKeySpec()}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("runTxGet() err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func TestRunTxGetMulti_ForeignKeyError(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := runTxGetMulti(entry, nil, []*harnesspb.KeySpec{foreignKeySpec()}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("runTxGetMulti() err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func TestRunTxParallelReads_ForeignKeyError(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := runTxParallelReads(entry, nil, []*harnesspb.KeySpec{foreignKeySpec()}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("runTxParallelReads() err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func TestRunTxAggregationQuery_MultiKindError(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	if _, gotErr := runTxAggregationQuery(t.Context(), entry, nil, &harnesspb.TxRunAggregationQueryStep{
		BaseQuery: &harnesspb.TxRunAggregationQueryStep_StructuredQuery{
			StructuredQuery: &harnesspb.StructuredQuerySpec{Kinds: []string{"A", "B"}},
		},
	}); !errors.Is(gotErr, errFeatureNotImplemented) {
		t.Errorf("runTxAggregationQuery() err = %v, want %v", gotErr, errFeatureNotImplemented)
	}
}

func foreignKeySpec() *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "other"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
	}
}
