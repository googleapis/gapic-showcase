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

func TestTxReadHelpersForeignKeyRejection(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	foreign := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "other"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
	}

	for _, test := range []struct {
		name string
		call func() error
	}{
		{
			name: "tx_get",
			call: func() error {
				_, err := runTxGet(entry, nil, &harnesspb.TxGetStep{Key: foreign})
				return err
			},
		},
		{
			name: "tx_get_multi",
			call: func() error {
				_, err := runTxGetMulti(entry, nil, []*harnesspb.KeySpec{foreign})
				return err
			},
		},
		{
			name: "tx_parallel_reads",
			call: func() error {
				_, err := runTxParallelReads(entry, nil, []*harnesspb.KeySpec{foreign})
				return err
			},
		},
		{
			name: "tx_aggregation_query",
			call: func() error {
				_, err := runTxAggregationQuery(t.Context(), entry, nil, &harnesspb.TxRunAggregationQueryStep{
					BaseQuery: &harnesspb.TxRunAggregationQueryStep_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kinds: []string{"A", "B"}},
					},
				})
				return err
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, errFeatureNotImplemented) {
				t.Errorf("%s err = %v, want %v", test.name, err, errFeatureNotImplemented)
			}
		})
	}
}
