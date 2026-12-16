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

func TestHarnessKeyConversions(t *testing.T) {
	entry := &clientEntry{projectID: "p1", databaseID: "db1"}

	if k, err := keyFromSpec(entry, nil, ""); err != nil || k != nil {
		t.Fatalf("nil key conversion failed: k=%v err=%v", k, err)
	}
	if keyToSpec(nil) != nil {
		t.Fatal("keyToSpec(nil) should return nil")
	}

	foreign := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "other-p"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
	}
	if _, err := keyFromSpec(entry, foreign, ""); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for foreign project, got %v", err)
	}

	rel := &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
		Path: []*harnesspb.PathElementSpec{
			{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "p"}},
			{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 7}},
		},
	}
	dsKey, err := keyFromSpec(entry, rel, "ns1")
	if err != nil {
		t.Fatalf("keyFromSpec failed: %v", err)
	}
	if dsKey.Namespace != "ns1" || dsKey.Parent.Name != "p" || dsKey.ID != 7 {
		t.Fatalf("unexpected ds.Key: %+v", dsKey)
	}

	back := keyToSpec(dsKey)
	if back.GetPartitionId().GetNamespaceId() != "ns1" || len(back.Path) != 2 || back.Path[1].GetId() != 7 {
		t.Fatalf("unexpected keyToSpec output: %+v", back)
	}
}
