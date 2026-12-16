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
	"golang.org/x/sync/errgroup"
)

func runTxGet(entry *clientEntry, tx *ds.Transaction, step *harnesspb.TxGetStep) (*harnesspb.FoundEntity, error) {
	k, err := keyFromSpec(entry, step.Key, "")
	if err != nil {
		return nil, err
	}
	var d dynamicEntity
	if err := tx.Get(k, &d); errors.Is(err, ds.ErrNoSuchEntity) {
		return &harnesspb.FoundEntity{Found: false}, nil
	} else if err != nil {
		return nil, err
	}
	return &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&d)}, nil
}

func runTxGetMulti(entry *clientEntry, tx *ds.Transaction, keySpecs []*harnesspb.KeySpec) ([]*harnesspb.FoundEntity, error) {
	keys := make([]*ds.Key, len(keySpecs))
	for i, ks := range keySpecs {
		dsKey, err := keyFromSpec(entry, ks, "")
		if err != nil {
			return nil, err
		}
		keys[i] = dsKey
	}
	dsts := make([]dynamicEntity, len(keys))
	err := tx.GetMulti(keys, dsts)
	if me, ok := err.(ds.MultiError); ok {
		found := make([]*harnesspb.FoundEntity, len(me))
		for i, sub := range me {
			switch {
			case sub == nil:
				found[i] = &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&dsts[i])}
			case errors.Is(sub, ds.ErrNoSuchEntity):
				found[i] = &harnesspb.FoundEntity{Found: false}
			default:
				return nil, sub
			}
		}
		return found, nil
	}
	if err != nil {
		return nil, err
	}
	found := make([]*harnesspb.FoundEntity, len(dsts))
	for i := range dsts {
		found[i] = &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&dsts[i])}
	}
	return found, nil
}

func runTxParallelReads(entry *clientEntry, tx *ds.Transaction, keySpecs []*harnesspb.KeySpec) ([]*harnesspb.FoundEntity, error) {
	results := make([]*harnesspb.FoundEntity, len(keySpecs))
	var g errgroup.Group
	for i, ks := range keySpecs {
		i, ks := i, ks
		g.Go(func() error {
			k, err := keyFromSpec(entry, ks, "")
			if err != nil {
				return err
			}
			var d dynamicEntity
			if err := tx.Get(k, &d); errors.Is(err, ds.ErrNoSuchEntity) {
				results[i] = &harnesspb.FoundEntity{Found: false}
				return nil
			} else if err != nil {
				return err
			}
			results[i] = &harnesspb.FoundEntity{Found: true, Entity: dynamicToEntitySpec(&d)}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func runTxAggregationQuery(ctx context.Context, entry *clientEntry, tx *ds.Transaction, step *harnesspb.TxRunAggregationQueryStep) (*harnesspb.RunAggregationQueryHarnessResponse, error) {
	baseQ, _, err := queryFromSpec(entry, step.GetStructuredQuery(), step.NamespaceId, nil, tx)
	if err != nil {
		return nil, err
	}
	aq, err := aggregationQueryFromSpec(baseQ, step.Aggregations)
	if err != nil {
		return nil, err
	}
	var runOpts []ds.RunOption
	if step.ExplainOptions != nil {
		runOpts = append(runOpts, ds.ExplainOptions{Analyze: step.ExplainOptions.Analyze})
	}
	res, err := entry.client.RunAggregationQueryWithOptions(ctx, aq, runOpts...)
	if err != nil {
		return nil, err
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
