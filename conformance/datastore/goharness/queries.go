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
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/api/iterator"
)

// RunQuery executes a structured query and collects results, cursor, and explain metrics.
func (s *Server) RunQuery(ctx context.Context, req *harnesspb.RunQueryHarnessRequest) (*harnesspb.RunQueryHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if req.PropertyMask != nil {
		return &harnesspb.RunQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support PropertyMask on RunQuery"),
		}, nil
	}
	if req.RequestOptions != nil {
		return &harnesspb.RunQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on RunQuery"),
		}, nil
	}
	if req.CheckExplainBeforeDone {
		return &harnesspb.RunQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore Iterator.ExplainMetrics does not validate pre-exhaustion state"),
		}, nil
	}
	if req.GetGqlQuery() != nil {
		return &harnesspb.RunQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support GQL queries"),
		}, nil
	}
	q, keysOnly, err := queryFromSpec(entry, req.GetStructuredQuery(), req.NamespaceId, req.ReadSpec, nil)
	if err != nil {
		return &harnesspb.RunQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	c, cleanup, err := clientForReadSpec(ctx, entry, req.ReadSpec, false)
	if err != nil {
		return &harnesspb.RunQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	defer cleanup()

	var runOpts []ds.RunOption
	if req.ExplainOptions != nil {
		runOpts = append(runOpts, ds.ExplainOptions{Analyze: req.ExplainOptions.Analyze})
	}
	resp, entities, afterErr, err := executeQuery(ctx, c, q, keysOnly, req.ExplainOptions, req.StopAfterItems, req.CheckAfterTerminalError, runOpts...)
	if err != nil {
		return &harnesspb.RunQueryHarnessResponse{
			Error:              toClientError(err),
			AfterTerminalError: afterErr,
		}, nil
	}
	if req.RoundTripUpsertResults {
		for _, ent := range entities {
			if _, err := c.Put(ctx, ent.Key, ent); err != nil {
				return &harnesspb.RunQueryHarnessResponse{Error: toClientError(err)}, nil
			}
		}
	}
	return resp, nil
}

// RunAggregationQuery executes an aggregation query.
func (s *Server) RunAggregationQuery(ctx context.Context, req *harnesspb.RunAggregationQueryHarnessRequest) (*harnesspb.RunAggregationQueryHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if req.RequestOptions != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support RequestOptions on RunAggregationQuery"),
		}, nil
	}
	if req.GetGqlQuery() != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support GQL aggregation queries"),
		}, nil
	}
	baseQ, _, err := queryFromSpec(entry, req.GetStructuredQuery(), req.NamespaceId, req.ReadSpec, nil)
	if err != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	aq, err := aggregationQueryFromSpec(baseQ, req.Aggregations)
	if err != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	c, cleanup, err := clientForReadSpec(ctx, entry, req.ReadSpec, false)
	if err != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	defer cleanup()

	var runOpts []ds.RunOption
	if req.ExplainOptions != nil {
		runOpts = append(runOpts, ds.ExplainOptions{Analyze: req.ExplainOptions.Analyze})
	}
	res, err := c.RunAggregationQueryWithOptions(ctx, aq, runOpts...)
	if err != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{Error: toClientError(err)}, nil
	}
	out := make(map[string]*harnesspb.ValueSpec, len(res.Result))
	for k, v := range res.Result {
		if pbVal, ok := v.(*pb.Value); ok {
			out[k] = aggPBValueToSpec(pbVal)
		}
	}
	return &harnesspb.RunAggregationQueryHarnessResponse{
		Results:        out,
		Rows:           []*harnesspb.AggregationResultRow{{Properties: out}},
		ExplainMetrics: explainMetricsToView(res.ExplainMetrics),
	}, nil
}

func executeQuery(ctx context.Context, c *ds.Client, q *ds.Query, keysOnly bool, explain *harnesspb.ExplainOptionsSpec, stopAfter int32, checkAfterTerminalErr bool, opts ...ds.RunOption) (*harnesspb.RunQueryHarnessResponse, []*dynamicEntity, *harnesspb.ClientError, error) {
	it := c.RunWithOptions(ctx, q, opts...)
	var (
		keys     []*harnesspb.KeySpec
		entities []*harnesspb.EntitySpec
		dynEnts  []*dynamicEntity
	)
	planOnly := explain != nil && !explain.Analyze
	for {
		if stopAfter > 0 && int32(len(keys)+len(entities)) >= stopAfter {
			break
		}
		d := &dynamicEntity{}
		var dst any
		if !keysOnly {
			dst = d
		}
		k, err := it.Next(dst)
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			var afterErr *harnesspb.ClientError
			if checkAfterTerminalErr {
				if _, extraErr := it.Next(nil); extraErr != nil {
					afterErr = toClientError(extraErr)
				}
			}
			return nil, nil, afterErr, err
		}
		switch {
		case keysOnly:
			keys = append(keys, keyToSpec(k))
		default:
			if d.Key == nil {
				d.Key = k
			}
			entities = append(entities, dynamicToEntitySpec(d))
			dynEnts = append(dynEnts, d)
		}
		if planOnly {
			break
		}
	}
	var curBytes []byte
	if stopAfter > 0 {
		cur, err := it.Cursor()
		if err != nil {
			return nil, nil, nil, err
		}
		if curBytes, err = cursorToBytes(cur); err != nil {
			return nil, nil, nil, err
		}
	}
	return &harnesspb.RunQueryHarnessResponse{
		Keys:           keys,
		Entities:       entities,
		Cursor:         curBytes,
		ExplainMetrics: explainMetricsToView(it.ExplainMetrics),
	}, dynEnts, nil, nil
}
