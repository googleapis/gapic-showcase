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
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestKeyRoundTripConversions(t *testing.T) {
	t.Run("nil_key", func(t *testing.T) {
		if got := keyToPB(nil); got != nil {
			t.Errorf("keyToPB(nil) = %v, want nil", got)
		}
		if got := keyFromPB(nil); got != nil {
			t.Errorf("keyFromPB(nil) = %v, want nil", got)
		}
	})

	t.Run("empty_partition", func(t *testing.T) {
		if got := partitionToPB(nil); got != nil {
			t.Errorf("partitionToPB(nil) = %v, want nil", got)
		}
		if got := partitionToPB(&harnesspb.PartitionSpec{}); got != nil {
			t.Errorf("partitionToPB(&PartitionSpec{}) = %v, want nil", got)
		}
		if got := partitionFromPB(nil); got != nil {
			t.Errorf("partitionFromPB(nil) = %v, want nil", got)
		}
		if got := partitionFromPB(&pb.PartitionId{}); got != nil {
			t.Errorf("partitionFromPB(&PartitionId{}) = %v, want nil", got)
		}

		wire := keyToPB(&harnesspb.KeySpec{
			Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
			PartitionId: &harnesspb.PartitionSpec{},
			Path: []*harnesspb.PathElementSpec{
				{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}},
			},
		})
		if wire == nil {
			t.Fatal("keyToPB returned nil for key with empty PartitionSpec")
		}
		if wire.PartitionId != nil {
			t.Errorf("keyToPB with empty PartitionSpec produced PartitionId = %v, want nil", wire.PartitionId)
		}
	})

	t.Run("absolute_key", func(t *testing.T) {
		abs := &harnesspb.KeySpec{
			Kind: harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
			PartitionId: &harnesspb.PartitionSpec{
				ProjectId:   "p1",
				DatabaseId:  "db1",
				NamespaceId: "ns1",
			},
			Path: []*harnesspb.PathElementSpec{
				{Kind: "Parent", IdType: &harnesspb.PathElementSpec_Name{Name: "root"}},
				{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 42}},
			},
		}
		back := keyFromPB(keyToPB(abs))
		if diff := cmp.Diff(abs, back, protocmp.Transform()); diff != "" {
			t.Errorf("absolute key round-trip mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("relative_key", func(t *testing.T) {
		rel := &harnesspb.KeySpec{
			Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
			Path: []*harnesspb.PathElementSpec{
				{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}},
			},
		}
		backRel := keyFromPB(keyToPB(rel))
		if backRel == nil {
			t.Fatal("keyFromPB(keyToPB(rel)) returned nil")
		}
		if backRel.Kind != harnesspb.KeyKind_KEY_KIND_RELATIVE {
			t.Errorf("got kind %v, want KEY_KIND_RELATIVE", backRel.Kind)
		}
	})

	t.Run("incomplete_key", func(t *testing.T) {
		inc := &harnesspb.KeySpec{
			Kind:        harnesspb.KeyKind_KEY_KIND_INCOMPLETE,
			PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", NamespaceId: "ns2"},
			Path:        []*harnesspb.PathElementSpec{{Kind: "Task"}},
		}
		backInc := keyFromPB(keyToPB(inc))
		if backInc == nil {
			t.Fatal("keyFromPB(keyToPB(inc)) returned nil")
		}
		if backInc.Kind != harnesspb.KeyKind_KEY_KIND_INCOMPLETE {
			t.Errorf("got kind %v, want KEY_KIND_INCOMPLETE", backInc.Kind)
		}
		if backInc.PartitionId.GetNamespaceId() != "ns2" {
			t.Errorf("got namespace %q, want %q", backInc.PartitionId.GetNamespaceId(), "ns2")
		}
	})
}

func TestRequestOptionsToPB(t *testing.T) {
	t.Run("nil_options", func(t *testing.T) {
		if got := requestOptionsToPB(nil); got != nil {
			t.Errorf("requestOptionsToPB(nil) = %v, want nil", got)
		}
	})

	t.Run("empty_tags", func(t *testing.T) {
		if got := requestOptionsToPB(&harnesspb.RequestOptionsSpec{}); got != nil {
			t.Errorf("requestOptionsToPB(empty) = %v, want nil", got)
		}
	})

	t.Run("populated_tags", func(t *testing.T) {
		in := &harnesspb.RequestOptionsSpec{RequestTags: []string{"tag-a", "tag-b"}}
		got := requestOptionsToPB(in)
		want := &pb.RequestOptions{RequestTags: []string{"tag-a", "tag-b"}}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("requestOptionsToPB mismatch (-want +got):\n%s", diff)
		}
	})
}
