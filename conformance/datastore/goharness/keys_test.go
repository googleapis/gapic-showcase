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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestHarnessKeyConversions(t *testing.T) {
	entry := &clientEntry{projectID: "p1", databaseID: "db1"}

	t.Run("nil_and_empty", func(t *testing.T) {
		k, err := keyFromSpec(entry, nil, "")
		if err != nil {
			t.Errorf("keyFromSpec(nil) error = %v", err)
		}
		if k != nil {
			t.Errorf("keyFromSpec(nil) = %v, want nil", k)
		}
		if got := keyToSpec(nil); got != nil {
			t.Errorf("keyToSpec(nil) = %v, want nil", got)
		}
		kEmpty, err := keyFromSpec(entry, &harnesspb.KeySpec{}, "")
		if err != nil {
			t.Errorf("keyFromSpec(empty) error = %v", err)
		}
		if kEmpty != nil {
			t.Errorf("keyFromSpec(empty) = %v, want nil", kEmpty)
		}
	})

	t.Run("foreign_partition_error", func(t *testing.T) {
		foreign := &harnesspb.KeySpec{
			Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
			PartitionId: &harnesspb.PartitionSpec{ProjectId: "other-p"},
			Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
		}
		if _, err := keyFromSpec(entry, foreign, ""); !errors.Is(err, errFeatureNotImplemented) {
			t.Errorf("keyFromSpec(foreign) err = %v, want %v", err, errFeatureNotImplemented)
		}
	})

	t.Run("hierarchical_round_trip", func(t *testing.T) {
		rel := &harnesspb.KeySpec{
			Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
			Path: []*harnesspb.PathElementSpec{
				{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "p"}},
				{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 7}},
			},
		}
		dsKey, err := keyFromSpec(entry, rel, "ns1")
		if err != nil {
			t.Fatal(err)
		}
		if dsKey.Namespace != "ns1" || dsKey.Parent.Name != "p" || dsKey.ID != 7 {
			t.Errorf("unexpected ds.Key: %+v", dsKey)
		}
		wantBack := &harnesspb.KeySpec{
			Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
			PartitionId: &harnesspb.PartitionSpec{NamespaceId: "ns1"},
			Path: []*harnesspb.PathElementSpec{
				{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "p"}},
				{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 7}},
			},
		}
		if diff := cmp.Diff(wantBack, keyToSpec(dsKey), protocmp.Transform()); diff != "" {
			t.Errorf("keyToSpec() mismatch (-want +got):\n%s", diff)
		}
	})
}
