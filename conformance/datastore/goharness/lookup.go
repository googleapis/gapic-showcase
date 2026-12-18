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
	"errors"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func checkLookupUnsupported(op string, pm *harnesspb.PropertyMaskSpec, ns string, ro *harnesspb.RequestOptionsSpec) *harnesspb.ClientError {
	if pm != nil {
		return featureNotImplemented("cloud.google.com/go/datastore does not support PropertyMask on " + op)
	}
	if ns != "" {
		return featureNotImplemented("cloud.google.com/go/datastore does not support request-level namespace overrides on " + op)
	}
	if ro != nil {
		return featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on " + op)
	}
	return nil
}

// Get retrieves a single entity by key.
func (s *Server) Get(ctx context.Context, req *harnesspb.GetHarnessRequest) (*harnesspb.GetHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkLookupUnsupported("Get", req.PropertyMask, req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.GetHarnessResponse{Error: ce}, nil
	}
	c, cleanup, err := clientForReadSpec(ctx, entry, req.ReadSpec, true)
	if err != nil {
		return &harnesspb.GetHarnessResponse{Error: toClientError(err)}, nil
	}
	defer cleanup()

	k, err := keyFromSpec(entry, req.Key, "")
	if err != nil {
		return &harnesspb.GetHarnessResponse{Error: toClientError(err)}, nil
	}
	var d dynamicEntity
	err = c.Get(ctx, k, &d)
	if errors.Is(err, ds.ErrNoSuchEntity) {
		return &harnesspb.GetHarnessResponse{Result: &harnesspb.FoundEntity{Found: false}}, nil
	}
	if err != nil {
		return &harnesspb.GetHarnessResponse{Error: toClientError(err)}, nil
	}
	return &harnesspb.GetHarnessResponse{
		Result: &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&d)},
	}, nil
}

// GetMulti retrieves multiple entities by keys.
func (s *Server) GetMulti(ctx context.Context, req *harnesspb.GetMultiHarnessRequest) (*harnesspb.GetMultiHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if ce := checkLookupUnsupported("GetMulti", req.PropertyMask, req.NamespaceId, req.RequestOptions); ce != nil {
		return &harnesspb.GetMultiHarnessResponse{Error: ce}, nil
	}
	c, cleanup, err := clientForReadSpec(ctx, entry, req.ReadSpec, true)
	if err != nil {
		return &harnesspb.GetMultiHarnessResponse{Error: toClientError(err)}, nil
	}
	defer cleanup()

	keys := make([]*ds.Key, len(req.Keys))
	for i, k := range req.Keys {
		dsKey, kerr := keyFromSpec(entry, k, "")
		if kerr != nil {
			return &harnesspb.GetMultiHarnessResponse{Error: toClientError(kerr)}, nil
		}
		keys[i] = dsKey
	}
	dsts := make([]dynamicEntity, len(keys))
	err = c.GetMulti(ctx, keys, dsts)
	if err == nil {
		results := make([]*harnesspb.FoundEntity, len(dsts))
		for i := range dsts {
			results[i] = &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&dsts[i])}
		}
		return &harnesspb.GetMultiHarnessResponse{Results: results}, nil
	}
	if me, ok := errors.AsType[ds.MultiError](err); ok {
		results := make([]*harnesspb.FoundEntity, len(me))
		for i, subErr := range me {
			switch {
			case subErr == nil:
				results[i] = &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&dsts[i])}
			case errors.Is(subErr, ds.ErrNoSuchEntity):
				results[i] = &harnesspb.FoundEntity{Found: false}
			default:
				return &harnesspb.GetMultiHarnessResponse{Error: toClientError(subErr)}, nil
			}
		}
		return &harnesspb.GetMultiHarnessResponse{Results: results}, nil
	}
	return &harnesspb.GetMultiHarnessResponse{Error: toClientError(err)}, nil
}
