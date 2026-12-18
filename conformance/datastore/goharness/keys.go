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
	"fmt"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func keyFromSpec(entry *clientEntry, k *harnesspb.KeySpec, defaultNS string) (*ds.Key, error) {
	if k == nil {
		return nil, nil
	}
	if k.Kind == harnesspb.KeyKind_KEY_KIND_ABSOLUTE && k.PartitionId != nil && entry != nil {
		if (k.PartitionId.ProjectId != "" && k.PartitionId.ProjectId != entry.projectID) ||
			(k.PartitionId.DatabaseId != "" && k.PartitionId.DatabaseId != entry.databaseID) {
			return nil, fmt.Errorf("%w: cloud.google.com/go/datastore keys cannot represent foreign project_id or database_id", errFeatureNotImplemented)
		}
	}
	ns := k.GetPartitionId().GetNamespaceId()
	if ns == "" {
		ns = defaultNS
	}
	var cur *ds.Key
	for _, pe := range k.Path {
		el := &ds.Key{
			Kind:      pe.Kind,
			Namespace: ns,
			Parent:    cur,
		}
		switch id := pe.IdType.(type) {
		case *harnesspb.PathElementSpec_Id:
			el.ID = id.Id
		case *harnesspb.PathElementSpec_Name:
			el.Name = id.Name
		}
		cur = el
	}
	return cur, nil
}

func keyToSpec(k *ds.Key) *harnesspb.KeySpec {
	if k == nil {
		return nil
	}
	var chain []*ds.Key
	for cur := k; cur != nil; cur = cur.Parent {
		chain = append(chain, cur)
	}
	path := make([]*harnesspb.PathElementSpec, 0, len(chain))
	for i := len(chain) - 1; i >= 0; i-- {
		el := chain[i]
		pe := &harnesspb.PathElementSpec{Kind: el.Kind}
		switch {
		case el.ID != 0:
			pe.IdType = &harnesspb.PathElementSpec_Id{Id: el.ID}
		case el.Name != "":
			pe.IdType = &harnesspb.PathElementSpec_Name{Name: el.Name}
		}
		path = append(path, pe)
	}
	out := &harnesspb.KeySpec{
		Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
		Path: path,
	}
	if k.Incomplete() {
		out.Kind = harnesspb.KeyKind_KEY_KIND_INCOMPLETE
	}
	if k.Namespace != "" {
		out.PartitionId = &harnesspb.PartitionSpec{NamespaceId: k.Namespace}
	}
	return out
}
