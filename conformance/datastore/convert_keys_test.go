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
	if keyToPB(nil) != nil || keyFromPB(nil) != nil {
		t.Fatal("nil key should convert to nil")
	}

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
	wire := keyToPB(abs)
	back := keyFromPB(wire)
	if diff := cmp.Diff(abs, back, protocmp_CompareOpt()); diff != "" {
		t.Fatalf("absolute key round-trip mismatch (-want +got):\n%s", diff)
	}

	rel := &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
		Path: []*harnesspb.PathElementSpec{
			{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}},
		},
	}
	if backRel := keyFromPB(keyToPB(rel)); backRel.Kind != harnesspb.KeyKind_KEY_KIND_RELATIVE {
		t.Fatalf("got kind %v, want KEY_KIND_RELATIVE", backRel.Kind)
	}

	inc := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_INCOMPLETE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", NamespaceId: "ns2"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task"}},
	}
	backInc := keyFromPB(keyToPB(inc))
	if backInc.Kind != harnesspb.KeyKind_KEY_KIND_INCOMPLETE || backInc.PartitionId.GetNamespaceId() != "ns2" {
		t.Fatalf("incomplete key round-trip lost kind or partition: %+v", backInc)
	}
}

func TestRequestOptionsToPB(t *testing.T) {
	if requestOptionsToPB(nil) != nil {
		t.Fatal("nil options should return nil")
	}
	in := &harnesspb.RequestOptionsSpec{RequestTags: []string{"tag-a", "tag-b"}}
	got := requestOptionsToPB(in)
	want := &pb.RequestOptions{RequestTags: []string{"tag-a", "tag-b"}}
	if diff := cmp.Diff(want, got, protocmp_CompareOpt()); diff != "" {
		t.Fatalf("requestOptionsToPB mismatch (-want +got):\n%s", diff)
	}
}

func protocmp_CompareOpt() cmp.Option {
	return protocmp.Transform()
}
