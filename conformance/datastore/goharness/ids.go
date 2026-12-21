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

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// AllocateIds allocates numeric IDs for incomplete keys via client.AllocateIDs.
func (s *Server) AllocateIds(ctx context.Context, req *harnesspb.AllocateIdsHarnessRequest) (*harnesspb.AllocateIdsHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if req.NamespaceId != "" {
		return &harnesspb.AllocateIdsHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support request-level namespace overrides on AllocateIDs"),
		}, nil
	}
	if req.RequestOptions != nil {
		return &harnesspb.AllocateIdsHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on AllocateIDs"),
		}, nil
	}
	keys := make([]*ds.Key, len(req.IncompleteKeys))
	for i, k := range req.IncompleteKeys {
		dsKey, kerr := keyFromSpec(entry, k, "")
		if kerr != nil {
			return &harnesspb.AllocateIdsHarnessResponse{Error: toClientError(kerr)}, nil
		}
		keys[i] = dsKey
	}
	allocated, err := entry.client.AllocateIDs(ctx, keys)
	if err != nil {
		return &harnesspb.AllocateIdsHarnessResponse{Error: toClientError(err)}, nil
	}
	out := make([]*harnesspb.KeySpec, len(allocated))
	for i, k := range allocated {
		out[i] = keyToSpec(k)
	}
	return &harnesspb.AllocateIdsHarnessResponse{AllocatedKeys: out}, nil
}

// ReserveIds reserves explicit complete keys via client.ReserveIDs.
func (s *Server) ReserveIds(ctx context.Context, req *harnesspb.ReserveIdsHarnessRequest) (*harnesspb.ReserveIdsHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if req.NamespaceId != "" {
		return &harnesspb.ReserveIdsHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support request-level namespace overrides on ReserveIDs"),
		}, nil
	}
	if req.RequestOptions != nil {
		return &harnesspb.ReserveIdsHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on ReserveIDs"),
		}, nil
	}
	if req.SequentialCount > 0 {
		return &harnesspb.ReserveIdsHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not provide a sequential ID reservation helper"),
		}, nil
	}
	keys := make([]*ds.Key, len(req.Keys))
	for i, k := range req.Keys {
		dsKey, kerr := keyFromSpec(entry, k, "")
		if kerr != nil {
			return &harnesspb.ReserveIdsHarnessResponse{Error: toClientError(kerr)}, nil
		}
		keys[i] = dsKey
	}
	if err := entry.client.ReserveIDs(ctx, keys); err != nil {
		return &harnesspb.ReserveIdsHarnessResponse{Error: toClientError(err)}, nil
	}
	return &harnesspb.ReserveIdsHarnessResponse{}, nil
}
