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
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// partitionToPB converts a harness PartitionSpec into a wire datastorepb.PartitionId.
func partitionToPB(p *harnesspb.PartitionSpec) *pb.PartitionId {
	if p == nil || (p.ProjectId == "" && p.DatabaseId == "" && p.NamespaceId == "") {
		return nil
	}
	return &pb.PartitionId{
		ProjectId:   p.ProjectId,
		DatabaseId:  p.DatabaseId,
		NamespaceId: p.NamespaceId,
	}
}

// partitionFromPB converts a wire datastorepb.PartitionId into a harness PartitionSpec.
func partitionFromPB(p *pb.PartitionId) *harnesspb.PartitionSpec {
	if p == nil || (p.ProjectId == "" && p.DatabaseId == "" && p.NamespaceId == "") {
		return nil
	}
	return &harnesspb.PartitionSpec{
		ProjectId:   p.ProjectId,
		DatabaseId:  p.DatabaseId,
		NamespaceId: p.NamespaceId,
	}
}

// keyToPB converts a harness KeySpec into a wire datastorepb.Key.
func keyToPB(k *harnesspb.KeySpec) *pb.Key {
	if k == nil {
		return nil
	}
	out := &pb.Key{
		PartitionId: partitionToPB(k.PartitionId),
		Path:        make([]*pb.Key_PathElement, 0, len(k.Path)),
	}
	for _, el := range k.Path {
		pe := &pb.Key_PathElement{Kind: el.Kind}
		switch id := el.IdType.(type) {
		case *harnesspb.PathElementSpec_Id:
			pe.IdType = &pb.Key_PathElement_Id{Id: id.Id}
		case *harnesspb.PathElementSpec_Name:
			pe.IdType = &pb.Key_PathElement_Name{Name: id.Name}
		}
		out.Path = append(out.Path, pe)
	}
	return out
}

// keyFromPB converts a wire datastorepb.Key into a harness KeySpec, preserving partition metadata and KeyKind.
func keyFromPB(k *pb.Key) *harnesspb.KeySpec {
	if k == nil {
		return nil
	}
	out := &harnesspb.KeySpec{
		PartitionId: partitionFromPB(k.PartitionId),
		Path:        make([]*harnesspb.PathElementSpec, 0, len(k.Path)),
	}
	for _, el := range k.Path {
		pe := &harnesspb.PathElementSpec{Kind: el.Kind}
		switch id := el.IdType.(type) {
		case *pb.Key_PathElement_Id:
			pe.IdType = &harnesspb.PathElementSpec_Id{Id: id.Id}
		case *pb.Key_PathElement_Name:
			pe.IdType = &harnesspb.PathElementSpec_Name{Name: id.Name}
		}
		out.Path = append(out.Path, pe)
	}
	switch {
	case isIncompleteWireKey(k):
		out.Kind = harnesspb.KeyKind_KEY_KIND_INCOMPLETE
	case out.PartitionId != nil:
		out.Kind = harnesspb.KeyKind_KEY_KIND_ABSOLUTE
	default:
		out.Kind = harnesspb.KeyKind_KEY_KIND_RELATIVE
	}
	return out
}

func isIncompleteWireKey(k *pb.Key) bool {
	if k == nil || len(k.Path) == 0 {
		return false
	}
	return k.Path[len(k.Path)-1].IdType == nil
}

// requestOptionsToPB converts harness RequestOptionsSpec to wire datastorepb.RequestOptions.
func requestOptionsToPB(opts *harnesspb.RequestOptionsSpec) *pb.RequestOptions {
	if opts == nil || len(opts.RequestTags) == 0 {
		return nil
	}
	tags := make([]string, len(opts.RequestTags))
	copy(tags, opts.RequestTags)
	return &pb.RequestOptions{RequestTags: tags}
}
