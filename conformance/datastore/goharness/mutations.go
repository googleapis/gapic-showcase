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
	"context"
	"maps"
	"slices"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func checkMutateUnsupported(op, ns string, ro *harnesspb.RequestOptionsSpec) *harnesspb.ClientError {
	if ns != "" {
		return featureNotImplemented("cloud.google.com/go/datastore does not support request-level namespace overrides on " + op)
	}
	if ro != nil {
		return featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on " + op)
	}
	return nil
}

// Put upserts a complete entity or inserts an incomplete entity.
func (s *Server) Put(ctx context.Context, req *harnesspb.PutHarnessRequest) (*harnesspb.PutHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkMutateUnsupported("Put", req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.PutHarnessResponse{Error: ce}, nil
	}
	k, d, err := entityToDynamic(entry, req.Entity, "")
	if err != nil {
		return &harnesspb.PutHarnessResponse{Error: toClientError(err)}, nil
	}
	var retKey *ds.Key
	if len(req.Transforms) > 0 {
		trs, terr := transformsFromSpec(entry, req.Transforms)
		if terr != nil {
			return &harnesspb.PutHarnessResponse{Error: toClientError(terr)}, nil
		}
		retKey, err = entry.client.PutWithOptions(ctx, &ds.PutRequest{Key: k, Entity: d, Transforms: trs})
	}
	if len(req.Transforms) == 0 {
		retKey, err = entry.client.Put(ctx, k, d)
	}
	if err != nil {
		return &harnesspb.PutHarnessResponse{Error: toClientError(err)}, nil
	}
	return &harnesspb.PutHarnessResponse{Key: keyToSpec(retKey)}, nil
}

// Insert inserts a new entity using NewInsert + Mutate.
func (s *Server) Insert(ctx context.Context, req *harnesspb.InsertHarnessRequest) (*harnesspb.InsertHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkMutateUnsupported("Insert", req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.InsertHarnessResponse{Error: ce}, nil
	}
	k, d, err := entityToDynamic(entry, req.Entity, "")
	if err != nil {
		return &harnesspb.InsertHarnessResponse{Error: toClientError(err)}, nil
	}
	keys, err := entry.client.Mutate(ctx, ds.NewInsert(k, d))
	if err != nil {
		return &harnesspb.InsertHarnessResponse{Error: toClientError(err)}, nil
	}
	var outKey *harnesspb.KeySpec
	if len(keys) > 0 {
		outKey = keyToSpec(keys[0])
	}
	return &harnesspb.InsertHarnessResponse{Key: outKey}, nil
}

// Update updates an existing entity using NewUpdate + Mutate.
func (s *Server) Update(ctx context.Context, req *harnesspb.UpdateHarnessRequest) (*harnesspb.UpdateHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkMutateUnsupported("Update", req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.UpdateHarnessResponse{Error: ce}, nil
	}
	k, d, err := entityToDynamic(entry, req.Entity, "")
	if err != nil {
		return &harnesspb.UpdateHarnessResponse{Error: toClientError(err)}, nil
	}
	if _, err := entry.client.Mutate(ctx, ds.NewUpdate(k, d)); err != nil {
		return &harnesspb.UpdateHarnessResponse{Error: toClientError(err)}, nil
	}
	return &harnesspb.UpdateHarnessResponse{}, nil
}

// Delete deletes one or more keys via Delete or DeleteMulti.
func (s *Server) Delete(ctx context.Context, req *harnesspb.DeleteHarnessRequest) (*harnesspb.DeleteHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkMutateUnsupported("Delete", req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.DeleteHarnessResponse{Error: ce}, nil
	}
	keys := make([]*ds.Key, len(req.Keys))
	for i, k := range req.Keys {
		dsKey, kerr := keyFromSpec(entry, k, "")
		if kerr != nil {
			return &harnesspb.DeleteHarnessResponse{Error: toClientError(kerr)}, nil
		}
		keys[i] = dsKey
	}
	switch {
	case req.Batch || len(keys) > 1:
		err = entry.client.DeleteMulti(ctx, keys)
	case len(keys) == 1:
		err = entry.client.Delete(ctx, keys[0])
	default:
		err = entry.client.DeleteMulti(ctx, nil)
	}
	if err != nil {
		return &harnesspb.DeleteHarnessResponse{Error: toClientError(err)}, nil
	}
	return &harnesspb.DeleteHarnessResponse{}, nil
}

// Mutate applies a batch of heterogeneous mutations non-transactionally.
func (s *Server) Mutate(ctx context.Context, req *harnesspb.MutateHarnessRequest) (*harnesspb.MutateHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkMutateUnsupported("Mutate", req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.MutateHarnessResponse{Error: ce}, nil
	}
	muts, err := mutationsFromSpec(entry, req.Mutations)
	if err != nil {
		return &harnesspb.MutateHarnessResponse{Error: toClientError(err)}, nil
	}
	keys, err := entry.client.Mutate(ctx, muts...)
	if err != nil {
		return &harnesspb.MutateHarnessResponse{Error: toClientError(err)}, nil
	}
	results := make([]*harnesspb.MutationResultSpec, len(keys))
	for i, k := range keys {
		results[i] = &harnesspb.MutationResultSpec{Key: keyToSpec(k)}
	}
	return &harnesspb.MutateHarnessResponse{Results: results}, nil
}

// RoundTripModify reads an entity, replaces selected properties, and writes it back via Put.
func (s *Server) RoundTripModify(ctx context.Context, req *harnesspb.RoundTripModifyHarnessRequest) (*harnesspb.RoundTripModifyHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	k, err := keyFromSpec(entry, req.Key, "")
	if err != nil {
		return &harnesspb.RoundTripModifyHarnessResponse{Error: toClientError(err)}, nil
	}
	var d dynamicEntity
	if err := entry.client.Get(ctx, k, &d); err != nil {
		return &harnesspb.RoundTripModifyHarnessResponse{Error: toClientError(err)}, nil
	}
	readSpec := dynamicToEntitySpec(&d)
	for _, name := range slices.Sorted(maps.Keys(req.ReplaceProperties)) {
		vs := req.ReplaceProperties[name]
		val, err := valueFromSpec(entry, vs, "")
		if err != nil {
			return &harnesspb.RoundTripModifyHarnessResponse{Error: toClientError(err)}, nil
		}
		prop := ds.Property{Name: name, Value: val, NoIndex: vs.GetExcludeFromIndexes()}
		if idx := slices.IndexFunc(d.Props, func(p ds.Property) bool { return p.Name == name }); idx >= 0 {
			d.Props[idx] = prop
			continue
		}
		d.Props = append(d.Props, prop)
	}
	if _, err := entry.client.Put(ctx, k, &d); err != nil {
		return &harnesspb.RoundTripModifyHarnessResponse{ReadEntity: readSpec, Error: toClientError(err)}, nil
	}
	return &harnesspb.RoundTripModifyHarnessResponse{ReadEntity: readSpec}, nil
}
