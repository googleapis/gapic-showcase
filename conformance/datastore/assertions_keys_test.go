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
	"errors"
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestAssertWireKeyMatches(t *testing.T) {
	if gotErr := assertWireKeyMatches(sampleWireKey(), sampleKeySpec(), "p1", "db1"); gotErr != nil {
		t.Errorf("assertWireKeyMatches() = %v, want nil", gotErr)
	}
}

func TestAssertWireKeyMatches_NilGot(t *testing.T) {
	if gotErr := assertWireKeyMatches(nil, sampleKeySpec(), "p1", "db1"); !errors.Is(gotErr, errNilWireKey) {
		t.Errorf("assertWireKeyMatches(nil) = %v, want %v", gotErr, errNilWireKey)
	}
}

func TestAssertWireKeyMatches_NilWant(t *testing.T) {
	if gotErr := assertWireKeyMatches(sampleWireKey(), nil, "p1", "db1"); !errors.Is(gotErr, errNilWireKeySpec) {
		t.Errorf("assertWireKeyMatches(want=nil) = %v, want %v", gotErr, errNilWireKeySpec)
	}
}

func TestAssertWireKeyMatches_ProjectMismatch(t *testing.T) {
	if gotErr := assertWireKeyMatches(sampleWireKey(), sampleKeySpec(), "other", "db1"); gotErr == nil {
		t.Error("assertWireKeyMatches() = nil, want error")
	}
}

func TestAssertWireKeyMatches_IncompleteIDMismatch(t *testing.T) {
	want := &harnesspb.KeySpec{
		PartitionId: sampleKeySpec().PartitionId,
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task"}},
	}
	if gotErr := assertWireKeyMatches(sampleWireKey(), want, "p1", "db1"); gotErr == nil {
		t.Error("assertWireKeyMatches() = nil, want error")
	}
}

func TestAssertWireKeyExactPartition(t *testing.T) {
	want := sampleKeySpec()
	if gotErr := assertWireKeyExactPartition(sampleWireKey(), want.Path, want.PartitionId); gotErr != nil {
		t.Errorf("assertWireKeyExactPartition() = %v, want nil", gotErr)
	}
}

func TestAssertWireKeyExactPartition_NilGot(t *testing.T) {
	want := sampleKeySpec()
	if gotErr := assertWireKeyExactPartition(nil, want.Path, want.PartitionId); !errors.Is(gotErr, errNilWireKey) {
		t.Errorf("assertWireKeyExactPartition(nil) = %v, want %v", gotErr, errNilWireKey)
	}
}

func TestAssertWireKeyExactPartition_Mismatch(t *testing.T) {
	wantPart := &harnesspb.PartitionSpec{ProjectId: "other", DatabaseId: "db1", NamespaceId: "ns1"}
	if gotErr := assertWireKeyExactPartition(sampleWireKey(), sampleKeySpec().Path, wantPart); gotErr == nil {
		t.Error("assertWireKeyExactPartition() = nil, want error")
	}
}

func TestAssertHarnessKeyEqual(t *testing.T) {
	want := sampleKeySpec()
	if gotErr := assertHarnessKeyEqual(nil, nil); gotErr != nil {
		t.Errorf("assertHarnessKeyEqual(nil, nil) = %v, want nil", gotErr)
	}
	if gotErr := assertHarnessKeyEqual(&harnesspb.KeySpec{}, &harnesspb.KeySpec{}); gotErr != nil {
		t.Errorf("assertHarnessKeyEqual(empty, empty) = %v, want nil", gotErr)
	}
	if gotErr := assertHarnessKeyEqual(want, want); gotErr != nil {
		t.Errorf("assertHarnessKeyEqual(want, want) = %v, want nil", gotErr)
	}
}

func TestAssertHarnessKeyEqual_NilMismatch(t *testing.T) {
	if gotErr := assertHarnessKeyEqual(nil, sampleKeySpec()); gotErr == nil {
		t.Error("assertHarnessKeyEqual(nil, want) = nil, want error")
	}
}

func TestAssertHarnessKeyEqual_PathMismatch(t *testing.T) {
	got := sampleKeySpec()
	want := &harnesspb.KeySpec{
		PartitionId: got.PartitionId,
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Id{Id: 42}}},
	}
	if gotErr := assertHarnessKeyEqual(got, want); gotErr == nil {
		t.Error("assertHarnessKeyEqual() = nil, want error")
	}
}

func TestAssertHarnessKeyAbsoluteEqual(t *testing.T) {
	want := sampleKeySpec()
	if gotErr := assertHarnessKeyAbsoluteEqual(want, want); gotErr != nil {
		t.Errorf("assertHarnessKeyAbsoluteEqual() = %v, want nil", gotErr)
	}
}

func TestAssertHarnessKeyAbsoluteEqual_RejectsRelative(t *testing.T) {
	want := sampleKeySpec()
	got := &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_RELATIVE,
		PartitionId: want.PartitionId,
		Path:        want.Path,
	}
	if gotErr := assertHarnessKeyAbsoluteEqual(got, want); gotErr == nil {
		t.Error("assertHarnessKeyAbsoluteEqual() = nil, want error")
	}
}

func TestAssertHarnessKeyAbsoluteEqual_RejectsNil(t *testing.T) {
	if gotErr := assertHarnessKeyAbsoluteEqual(nil, sampleKeySpec()); gotErr == nil {
		t.Error("assertHarnessKeyAbsoluteEqual(nil, want) = nil, want error")
	}
}

func sampleWireKey() *pb.Key {
	return &pb.Key{
		PartitionId: &pb.PartitionId{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*pb.Key_PathElement{{Kind: "Task", IdType: &pb.Key_PathElement_Name{Name: "t1"}}},
	}
}

func sampleKeySpec() *harnesspb.KeySpec {
	return &harnesspb.KeySpec{
		Kind:        harnesspb.KeyKind_KEY_KIND_ABSOLUTE,
		PartitionId: &harnesspb.PartitionSpec{ProjectId: "p1", DatabaseId: "db1", NamespaceId: "ns1"},
		Path:        []*harnesspb.PathElementSpec{{Kind: "Task", IdType: &harnesspb.PathElementSpec_Name{Name: "t1"}}},
	}
}
