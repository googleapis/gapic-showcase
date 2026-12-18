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

func TestAssertKeyHelpers(t *testing.T) {
	wire := &pb.Key{
		PartitionId: &pb.PartitionId{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*pb.Key_PathElement{{Kind: "Task", IdType: &pb.Key_PathElement_Name{Name: "t1"}}},
	}
	want := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}},
	}

	t.Run("wire_key_matches", func(t *testing.T) {
		if err := assertWireKeyMatches(wire, want, "p1", "db1"); err != nil {
			t.Errorf("assertWireKeyMatches() = %v, want nil", err)
		}
	})

	t.Run("wire_key_exact_partition", func(t *testing.T) {
		if err := assertWireKeyExactPartition(wire, want.Path, want.PartitionId); err != nil {
			t.Errorf("assertWireKeyExactPartition() = %v, want nil", err)
		}
	})

	t.Run("harness_key_equal_nil_and_empty", func(t *testing.T) {
		if err := assertHarnessKeyEqual(nil, nil); err != nil {
			t.Errorf("assertHarnessKeyEqual(nil, nil) = %v, want nil", err)
		}
		if err := assertHarnessKeyEqual(&harnesspb.KeySpec{}, &harnesspb.KeySpec{}); err != nil {
			t.Errorf("assertHarnessKeyEqual(empty, empty) = %v, want nil", err)
		}
		if err := assertHarnessKeyEqual(want, want); err != nil {
			t.Errorf("assertHarnessKeyEqual(want, want) = %v, want nil", err)
		}
	})

	t.Run("harness_key_absolute_equal", func(t *testing.T) {
		if err := assertHarnessKeyAbsoluteEqual(want, want); err != nil {
			t.Errorf("assertHarnessKeyAbsoluteEqual() = %v, want nil", err)
		}
	})
}

func TestAssertKeyHelpers_Error(t *testing.T) {
	wire := &pb.Key{
		PartitionId: &pb.PartitionId{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*pb.Key_PathElement{{Kind: "Task", IdType: &pb.Key_PathElement_Name{Name: "t1"}}},
	}
	want := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}},
	}

	for _, test := range []struct {
		name string
		fn   func() error
	}{
		{
			name: "wire_key_nil_got",
			fn:   func() error { return assertWireKeyMatches(nil, want, "p1", "db1") },
		},
		{
			name: "wire_key_project_mismatch",
			fn:   func() error { return assertWireKeyMatches(wire, want, "other", "db1") },
		},
		{
			name: "wire_key_exact_partition_mismatch",
			fn: func() error {
				return assertWireKeyExactPartition(wire, want.Path, &harnesspb.PartitionSpec{ProjectId: "other", DatabaseId: "db1", NamespaceId: "ns1"})
			},
		},
		{
			name: "wire_key_incomplete_id_mismatch",
			fn: func() error {
				return assertWireKeyMatches(wire, &harnesspb.KeySpec{
					PartitionId: want.PartitionId,
					Path:        []*harnesspb.PathElementSpec{{Kind: "Task"}},
				}, "p1", "db1")
			},
		},
		{
			name: "harness_key_equal_nil_mismatch",
			fn:   func() error { return assertHarnessKeyEqual(nil, want) },
		},
		{
			name: "harness_key_equal_path_mismatch",
			fn: func() error {
				return assertHarnessKeyEqual(want, &harnesspb.KeySpec{
					PartitionId: want.PartitionId,
					Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Id{Id: 42}}},
				})
			},
		},
		{
			name: "harness_key_absolute_rejects_relative",
			fn: func() error {
				return assertHarnessKeyAbsoluteEqual(&harnesspb.KeySpec{
					Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
					PartitionId: want.PartitionId,
					Path:        want.Path,
				}, want)
			},
		},
		{
			name: "harness_key_absolute_rejects_nil",
			fn:   func() error { return assertHarnessKeyAbsoluteEqual(nil, want) },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.fn(); err == nil {
				t.Errorf("%s: got nil, want error", test.name)
			}
		})
	}
}
