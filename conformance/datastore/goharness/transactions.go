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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RunInTransaction executes declarative transaction steps inside Client.RunInTransaction.
func (s *Server) RunInTransaction(ctx context.Context, req *harnesspb.RunInTransactionHarnessRequest) (*harnesspb.RunInTransactionHarnessResponse, error) {
	entry, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	if req.Policy != nil {
		return &harnesspb.RunInTransactionHarnessResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore RunInTransaction does not configure custom ClientPolicySpec"),
		}, nil
	}
	if err := validateTransactionStepsSupport(entry, req.Steps); err != nil {
		return &harnesspb.RunInTransactionHarnessResponse{Error: toClientError(err)}, nil
	}

	var txOpts []ds.TransactionOption
	if req.ReadOnly {
		txOpts = append(txOpts, ds.ReadOnly)
	}
	if req.ReadTime != nil {
		txOpts = append(txOpts, ds.WithReadTime(req.ReadTime.AsTime()))
	}
	if req.MaxAttempts > 0 {
		txOpts = append(txOpts, ds.MaxAttempts(int(req.MaxAttempts)))
	}
	if req.BeginLater {
		txOpts = append(txOpts, ds.BeginLater)
	}

	var (
		attempts    int32
		stepResults []*harnesspb.TransactionStepResult
		pendingKeys map[string]*ds.PendingKey
		stalePK     *ds.PendingKey
	)
	cmt, err := entry.client.RunInTransaction(ctx, func(tx *ds.Transaction) error {
		attempts++
		stepResults = make([]*harnesspb.TransactionStepResult, 0, len(req.Steps))
		pendingKeys = make(map[string]*ds.PendingKey)
		for _, step := range req.Steps {
			res, captured, err := runTxStep(ctx, entry, tx, step, pendingKeys)
			if attempts == 1 && stalePK == nil && captured != nil {
				stalePK = captured
			}
			if err != nil {
				return err
			}
			if res != nil {
				stepResults = append(stepResults, res)
			}
		}
		return nil
	}, txOpts...)
	if err != nil {
		return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempts, Error: toClientError(err)}, nil
	}

	resolved := make(map[string]*harnesspb.KeySpec, len(pendingKeys))
	for id, pk := range pendingKeys {
		resolved[id] = keyToSpec(cmt.Key(pk))
	}
	if stalePK != nil {
		_ = cmt.Key(stalePK)
	}
	return &harnesspb.RunInTransactionHarnessResponse{
		CallbackAttempts:    attempts,
		StepResults:         stepResults,
		ResolvedPendingKeys: resolved,
	}, nil
}

func runTxStep(ctx context.Context, entry *clientEntry, tx *ds.Transaction, step *harnesspb.TransactionStep, pendingKeys map[string]*ds.PendingKey) (*harnesspb.TransactionStepResult, *ds.PendingKey, error) {
	switch st := step.Step.(type) {
	case *harnesspb.TransactionStep_Get:
		res, err := runTxGet(entry, tx, st.Get)
		if err != nil {
			return nil, nil, err
		}
		return &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_GetResult{GetResult: res}}, nil, nil

	case *harnesspb.TransactionStep_GetMulti:
		found, err := runTxGetMulti(entry, tx, st.GetMulti.Keys)
		if err != nil {
			return nil, nil, err
		}
		return &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_GetMultiResult{
			GetMultiResult: &harnesspb.GetMultiHarnessResponse{Results: found},
		}}, nil, nil

	case *harnesspb.TransactionStep_RunQuery:
		q, keysOnly, err := queryFromSpec(entry, st.RunQuery.GetStructuredQuery(), st.RunQuery.NamespaceId, nil, tx)
		if err != nil {
			return nil, nil, err
		}
		var runOpts []ds.RunOption
		if st.RunQuery.ExplainOptions != nil {
			runOpts = append(runOpts, ds.ExplainOptions{Analyze: st.RunQuery.ExplainOptions.Analyze})
		}
		qResp, _, _, err := executeQuery(ctx, entry.client, q, keysOnly, st.RunQuery.ExplainOptions, st.RunQuery.StopAfterItems, false, runOpts...)
		if err != nil {
			return nil, nil, err
		}
		return &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_RunQueryResult{RunQueryResult: qResp}}, nil, nil

	case *harnesspb.TransactionStep_RunAggregationQuery:
		res, err := runTxAggregationQuery(ctx, entry, tx, st.RunAggregationQuery)
		if err != nil {
			return nil, nil, err
		}
		return &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_RunAggregationQueryResult{
			RunAggregationQueryResult: res,
		}}, nil, nil

	case *harnesspb.TransactionStep_Mutate:
		captured, err := applyTxMutations(entry, tx, st.Mutate, pendingKeys)
		return nil, captured, err

	case *harnesspb.TransactionStep_ParallelReads:
		found, err := runTxParallelReads(entry, tx, st.ParallelReads.Keys)
		if err != nil {
			return nil, nil, err
		}
		return &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_ParallelReadsResult{
			ParallelReadsResult: &harnesspb.TxParallelReadsResult{Results: found},
		}}, nil, nil

	case *harnesspb.TransactionStep_FailCallback:
		if st.FailCallback.RetryableDatastoreError {
			return nil, nil, status.Error(codes.Aborted, st.FailCallback.Message)
		}
		return nil, nil, &callbackError{msg: st.FailCallback.Message}
	}
	return nil, nil, nil
}
