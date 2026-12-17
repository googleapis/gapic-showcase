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

package datastore

import (
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestKeyAssertions(t *testing.T) {
	wire := &pb.Key{
		PartitionId: &pb.PartitionId{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*pb.Key_PathElement{{Kind: "Task", IdType: &pb.Key_PathElement_Name{Name: "t1"}}},
	}
	want := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}},
	}
	if err := AssertWireKeyMatches(wire, want, "p1", "db1"); err != nil {
		t.Fatalf("AssertWireKeyMatches failed: %v", err)
	}
	if err := AssertWireKeyMatches(wire, want, "other", "db1"); err == nil {
		t.Fatal("expected mismatch on project_id")
	}
	if err := AssertWireKeyExactPartition(wire, want.Path, want.PartitionId); err != nil {
		t.Fatalf("AssertWireKeyExactPartition failed: %v", err)
	}
	if err := AssertHarnessKeyEqual(want, want); err != nil {
		t.Fatalf("AssertHarnessKeyEqual failed: %v", err)
	}
	if err := AssertHarnessKeyAbsoluteEqual(want, want); err != nil {
		t.Fatalf("AssertHarnessKeyAbsoluteEqual failed: %v", err)
	}
	rel := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
		PartitionId: want.PartitionId,
		Path:        want.Path,
	}
	if err := AssertHarnessKeyAbsoluteEqual(rel, want); err == nil {
		t.Fatal("expected KEY_KIND_RELATIVE to fail AssertHarnessKeyAbsoluteEqual")
	}
}
