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
	"context"
	"errors"
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestTxReadHelpersForeignKeyRejection(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	foreign := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "other"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
	}
	if _, err := runTxGet(entry, nil, &harnesspb.TxGetStep{Key: foreign}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for runTxGet, got %v", err)
	}
	if _, err := runTxGetMulti(entry, nil, []*harnesspb.KeySpec{foreign}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for runTxGetMulti, got %v", err)
	}
	if _, err := runTxParallelReads(entry, nil, []*harnesspb.KeySpec{foreign}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for runTxParallelReads, got %v", err)
	}
	if _, err := runTxAggregationQuery(context.Background(), entry, nil, &harnesspb.TxRunAggregationQueryStep{
		BaseQuery: &harnesspb.TxRunAggregationQueryStep_StructuredQuery{
			StructuredQuery: &harnesspb.StructuredQuerySpec{Kinds: []string{"A", "B"}},
		},
	}); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for runTxAggregationQuery, got %v", err)
	}
}
