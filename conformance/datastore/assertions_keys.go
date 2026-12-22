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
	"fmt"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

var (
	errNilWireKey     = errors.New("got nil wire key")
	errNilWireKeySpec = errors.New("want nil wire key spec")
)

func assertWireKeyMatches(got *pb.Key, want *harnesspb.KeySpec, projectID, databaseID string) error {
	if got == nil {
		return errNilWireKey
	}
	if want == nil {
		return errNilWireKeySpec
	}
	if p := got.GetPartitionId().GetProjectId(); p != "" && p != projectID {
		return fmt.Errorf("wire key partition project_id=%q, want %q or empty", p, projectID)
	}
	if db := got.GetPartitionId().GetDatabaseId(); db != "" && db != databaseID {
		return fmt.Errorf("wire key partition database_id=%q, want %q or empty", db, databaseID)
	}
	wantNS := want.GetPartitionId().GetNamespaceId()
	if gotNS := got.GetPartitionId().GetNamespaceId(); gotNS != wantNS {
		return fmt.Errorf("wire key namespace_id=%q, want %q", gotNS, wantNS)
	}
	return assertWirePathEqual(got.Path, want.Path)
}

func assertWireKeyExactPartition(got *pb.Key, wantPath []*harnesspb.PathElementSpec, wantPart *harnesspb.PartitionSpec) error {
	if got == nil {
		return errNilWireKey
	}
	gp := got.GetPartitionId()
	if gp.GetProjectId() != wantPart.GetProjectId() ||
		gp.GetDatabaseId() != wantPart.GetDatabaseId() ||
		gp.GetNamespaceId() != wantPart.GetNamespaceId() {
		return fmt.Errorf("wire key partition mismatch: got (%q,%q,%q), want (%q,%q,%q)",
			gp.GetProjectId(), gp.GetDatabaseId(), gp.GetNamespaceId(),
			wantPart.GetProjectId(), wantPart.GetDatabaseId(), wantPart.GetNamespaceId())
	}
	return assertWirePathEqual(got.Path, wantPath)
}

func assertWirePathEqual(got []*pb.Key_PathElement, want []*harnesspb.PathElementSpec) error {
	if len(got) != len(want) {
		return fmt.Errorf("wire key path len=%d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Kind != want[i].Kind {
			return fmt.Errorf("wire key path[%d].kind=%q, want %q", i, got[i].Kind, want[i].Kind)
		}
		if !samePathIDType(got[i], want[i]) {
			return fmt.Errorf("wire key path[%d] id mismatch: got %v, want %v", i, got[i], want[i])
		}
	}
	return nil
}

func samePathIDType(g *pb.Key_PathElement, w *harnesspb.PathElementSpec) bool {
	if w.IdType == nil {
		return g.IdType == nil
	}
	return g.GetId() == w.GetId() && g.GetName() == w.GetName() && g.IdType != nil
}

func assertHarnessKeyEqual(got, want *harnesspb.KeySpec) error {
	if got == nil && want == nil {
		return nil
	}
	if got == nil || want == nil {
		return fmt.Errorf("key mismatch: got=%v want=%v", got, want)
	}
	if got.GetPartitionId().GetNamespaceId() != want.GetPartitionId().GetNamespaceId() {
		return fmt.Errorf("key namespace mismatch: got %q, want %q", got.GetPartitionId().GetNamespaceId(), want.GetPartitionId().GetNamespaceId())
	}
	return assertSpecPathEqual(got.Path, want.Path)
}

func assertHarnessKeyAbsoluteEqual(got, want *harnesspb.KeySpec) error {
	if got == nil || want == nil {
		return fmt.Errorf("absolute key mismatch: got=%v want=%v", got, want)
	}
	if got.Kind != harnesspb.KeyKind_KEY_KIND_ABSOLUTE {
		return fmt.Errorf("expected key kind KEY_KIND_ABSOLUTE, got %s", got.Kind)
	}
	gp, wp := got.GetPartitionId(), want.GetPartitionId()
	if gp.GetProjectId() != wp.GetProjectId() ||
		gp.GetDatabaseId() != wp.GetDatabaseId() ||
		gp.GetNamespaceId() != wp.GetNamespaceId() {
		return fmt.Errorf("key partition mismatch: got %v, want %v", gp, wp)
	}
	return assertSpecPathEqual(got.Path, want.Path)
}

func assertSpecPathEqual(got, want []*harnesspb.PathElementSpec) error {
	if len(got) != len(want) {
		return fmt.Errorf("key path length mismatch: got %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		gp, wp := got[i], want[i]
		if gp.Kind != wp.Kind || gp.GetId() != wp.GetId() || gp.GetName() != wp.GetName() || (gp.IdType == nil) != (wp.IdType == nil) {
			return fmt.Errorf("key path[%d] mismatch: got %v, want %v", i, gp, wp)
		}
	}
	return nil
}
