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
	"context"
	"errors"
	"sync"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type refTxReadState struct {
	mu       sync.Mutex
	txID     []byte
	readOnly bool
	readTime *timestamppb.Timestamp
	prevTx   []byte
}

func refTxOrReadOptions(rs *harnesspb.ReadSpec, txState *refTxReadState) (ro *pb.ReadOptions, singleNonIdempotentRPC bool) {
	if txState == nil {
		return ReadSpecToPB(rs), false
	}
	txState.mu.Lock()
	defer txState.mu.Unlock()
	if len(txState.txID) > 0 {
		return &pb.ReadOptions{ConsistencyType: &pb.ReadOptions_Transaction{Transaction: append([]byte(nil), txState.txID...)}}, false
	}
	opts := refBuildTxOptions(txState.readOnly, txState.readTime, txState.prevTx)
	return &pb.ReadOptions{ConsistencyType: &pb.ReadOptions_NewTransaction{NewTransaction: opts}}, true
}

func refBuildTxOptions(readOnly bool, readTime *timestamppb.Timestamp, prevTx []byte) *pb.TransactionOptions {
	if readOnly {
		ro := &pb.TransactionOptions_ReadOnly{}
		if readTime != nil {
			ro.ReadTime = timestamppb.New(readTime.AsTime())
		}
		return &pb.TransactionOptions{Mode: &pb.TransactionOptions_ReadOnly_{ReadOnly: ro}}
	}
	rw := &pb.TransactionOptions_ReadWrite{}
	if len(prevTx) > 0 {
		rw.PreviousTransaction = append([]byte(nil), prevTx...)
	}
	return &pb.TransactionOptions{Mode: &pb.TransactionOptions_ReadWrite_{ReadWrite: rw}}
}

func (s *referenceHarnessServer) RunInTransaction(ctx context.Context, req *harnesspb.RunInTransactionHarnessRequest) (*harnesspb.RunInTransactionHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	maxAttempts := int(req.MaxAttempts)
	if maxAttempts <= 0 {
		maxAttempts = 5
	}

	var prevTx []byte
	var staleTokenCaptured bool
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		txState := &refTxReadState{readOnly: req.ReadOnly, readTime: req.ReadTime, prevTx: prevTx}
		if !req.BeginLater {
			bgResp := &pb.BeginTransactionResponse{}
			if err := c.callIdempotent(ctx, "beginTransaction", req.Policy, &pb.BeginTransactionRequest{
				ProjectId:          c.projectID,
				DatabaseId:         c.databaseID,
				TransactionOptions: refBuildTxOptions(req.ReadOnly, req.ReadTime, prevTx),
			}, bgResp); err != nil {
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: int32(attempt), Error: toRefClientError(err)}, nil
			}
			txState.txID = bgResp.Transaction
		}

		res, retryErr := s.runRefTxAttempt(ctx, c, req, txState, int32(attempt), &staleTokenCaptured)
		if retryErr == nil {
			if res.Error == nil && staleTokenCaptured && attempt > 1 {
				res.StaleTokenError = &harnesspb.ClientError{
					Kind:    harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE,
					Message: "cannot resolve pending token from an aborted prior transaction attempt",
				}
			}
			return res, nil
		}
		prevTx = txState.txID
		if len(txState.txID) > 0 && !req.ReadOnly {
			// Rollback if transaction ID exists on retryable failure (best effort).
			_ = c.callRPC(ctx, "rollback", &pb.RollbackRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, Transaction: txState.txID}, &pb.RollbackResponse{})
		}
		if attempt == maxAttempts {
			return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: int32(attempt), Error: toRefClientError(retryErr)}, nil
		}
	}
	return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: int32(maxAttempts)}, nil
}

type refPendingToken struct {
	id  string
	key *pb.Key
	idx int
}

func (s *referenceHarnessServer) runRefTxAttempt(
	ctx context.Context,
	c *refClient,
	req *harnesspb.RunInTransactionHarnessRequest,
	txState *refTxReadState,
	attempt int32,
	staleCaptured *bool,
) (*harnesspb.RunInTransactionHarnessResponse, error) {
	var stepResults []*harnesspb.TransactionStepResult
	var muts []*pb.Mutation
	var tokens []refPendingToken

	rollbackIfStarted := func() {
		if len(txState.txID) > 0 {
			_ = c.callRPC(ctx, "rollback", &pb.RollbackRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, Transaction: txState.txID}, &pb.RollbackResponse{})
		}
	}

	for _, step := range req.Steps {
		switch st := step.Step.(type) {
		case *harnesspb.TransactionStep_Get:
			wireKey := refResolveKey(c, st.Get.Key, st.Get.NamespaceId)
			ro, single := refTxOrReadOptions(nil, txState)
			lResp := &pb.LookupResponse{}
			var err error
			if single {
				err = c.callRPC(ctx, "lookup", &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, PropertyMask: PropertyMaskToPB(st.Get.PropertyMask), Keys: []*pb.Key{wireKey}}, lResp)
			} else {
				err = c.callIdempotent(ctx, "lookup", req.Policy, &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, PropertyMask: PropertyMaskToPB(st.Get.PropertyMask), Keys: []*pb.Key{wireKey}}, lResp)
			}
			if err != nil {
				if !req.ReadOnly && (isAbortedTxErr(err) || (len(txState.txID) == 0 && isRetryableServiceErr(err))) {
					return nil, err
				}
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
			}
			if len(lResp.Transaction) > 0 && len(txState.txID) == 0 {
				txState.txID = append([]byte(nil), lResp.Transaction...)
			}
			fe := &harnesspb.FoundEntity{Found: false}
			if len(lResp.Found) > 0 {
				er := lResp.Found[0]
				fe = &harnesspb.FoundEntity{Found: true, Entity: refOutputEntity(c, er.Entity), Metadata: &harnesspb.EntityMetadata{Version: er.Version, CreateTime: er.CreateTime, UpdateTime: er.UpdateTime, Cursor: er.Cursor}}
			}
			stepResults = append(stepResults, &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_GetResult{GetResult: fe}})

		case *harnesspb.TransactionStep_GetMulti:
			keys := make([]*pb.Key, len(st.GetMulti.Keys))
			for i, k := range st.GetMulti.Keys {
				keys[i] = refResolveKey(c, k, st.GetMulti.NamespaceId)
			}
			ro, single := refTxOrReadOptions(nil, txState)
			lResp := &pb.LookupResponse{}
			var err error
			if single {
				err = c.callRPC(ctx, "lookup", &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, PropertyMask: PropertyMaskToPB(st.GetMulti.PropertyMask), Keys: keys}, lResp)
			} else {
				err = c.callIdempotent(ctx, "lookup", req.Policy, &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, PropertyMask: PropertyMaskToPB(st.GetMulti.PropertyMask), Keys: keys}, lResp)
			}
			if err != nil {
				if !req.ReadOnly && (isAbortedTxErr(err) || (len(txState.txID) == 0 && isRetryableServiceErr(err))) {
					return nil, err
				}
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
			}
			if len(lResp.Transaction) > 0 && len(txState.txID) == 0 {
				txState.txID = append([]byte(nil), lResp.Transaction...)
			}
			byKey := map[string]*harnesspb.FoundEntity{}
			for _, er := range lResp.Found {
				byKey[refCanonicalKey(c, er.GetEntity().GetKey())] = &harnesspb.FoundEntity{Found: true, Entity: refOutputEntity(c, er.Entity)}
			}
			found := make([]*harnesspb.FoundEntity, len(keys))
			for i, k := range keys {
				if f, ok := byKey[refCanonicalKey(c, k)]; ok {
					found[i] = f
				} else {
					found[i] = &harnesspb.FoundEntity{Found: false}
				}
			}
			stepResults = append(stepResults, &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_GetMultiResult{GetMultiResult: &harnesspb.GetMultiHarnessResponse{Results: found}}})

		case *harnesspb.TransactionStep_RunQuery:
			qResp, err := refExecQuery(ctx, c, st.RunQuery.NamespaceId, st.RunQuery.GetStructuredQuery(), st.RunQuery.GetGqlQuery(), nil, st.RunQuery.PropertyMask, st.RunQuery.ExplainOptions, nil, st.RunQuery.StopAfterItems, false, false, false, txState, req.Policy, nil)
			if err != nil {
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
			}
			if qResp.Error != nil {
				if !req.ReadOnly && qResp.Error.Kind == harnesspb.ErrorKind_ERROR_KIND_SERVICE && (qResp.Error.GetRpcCode() == harnesspb.RpcCode_RPC_CODE_ABORTED || (len(txState.txID) == 0 && qResp.Error.GetRpcCode() == harnesspb.RpcCode_RPC_CODE_UNAVAILABLE)) {
					return nil, &refKindError{kind: qResp.Error.Kind, rpcCode: qResp.Error.RpcCode, msg: qResp.Error.Message}
				}
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: qResp.Error}, nil
			}
			stepResults = append(stepResults, &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_RunQueryResult{RunQueryResult: qResp}})

		case *harnesspb.TransactionStep_RunAggregationQuery:
			aResp, err := refExecAggregation(ctx, c, st.RunAggregationQuery.NamespaceId, st.RunAggregationQuery.GetStructuredQuery(), st.RunAggregationQuery.GetGqlQuery(), st.RunAggregationQuery.Aggregations, nil, st.RunAggregationQuery.ExplainOptions, nil, txState, req.Policy, nil)
			if err != nil {
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
			}
			if aResp.Error != nil {
				if !req.ReadOnly && aResp.Error.Kind == harnesspb.ErrorKind_ERROR_KIND_SERVICE && (aResp.Error.GetRpcCode() == harnesspb.RpcCode_RPC_CODE_ABORTED || (len(txState.txID) == 0 && aResp.Error.GetRpcCode() == harnesspb.RpcCode_RPC_CODE_UNAVAILABLE)) {
					return nil, &refKindError{kind: aResp.Error.Kind, rpcCode: aResp.Error.RpcCode, msg: aResp.Error.Message}
				}
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: aResp.Error}, nil
			}
			stepResults = append(stepResults, &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_RunAggregationQueryResult{RunAggregationQueryResult: aResp}})

		case *harnesspb.TransactionStep_ParallelReads:
			// Serialize first read under begin_later to establish txID before launching rest concurrently.
			found := make([]*harnesspb.FoundEntity, len(st.ParallelReads.Keys))
			startIdx := 0
			if len(txState.txID) == 0 && len(st.ParallelReads.Keys) > 0 {
				fe, rErr := refTxSingleGet(ctx, c, req.Policy, txState, st.ParallelReads.Keys[0])
				if rErr != nil {
					if !req.ReadOnly && (isAbortedTxErr(rErr) || (len(txState.txID) == 0 && isRetryableServiceErr(rErr))) {
						return nil, rErr
					}
					rollbackIfStarted()
					return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(rErr)}, nil
				}
				found[0] = fe
				startIdx = 1
			}
			var wg sync.WaitGroup
			var firstErr error
			var errMu sync.Mutex
			for i := startIdx; i < len(st.ParallelReads.Keys); i++ {
				i := i
				wg.Add(1)
				go func() {
					defer wg.Done()
					fe, rErr := refTxSingleGet(ctx, c, req.Policy, txState, st.ParallelReads.Keys[i])
					if rErr != nil {
						errMu.Lock()
						if firstErr == nil {
							firstErr = rErr
						}
						errMu.Unlock()
						return
					}
					found[i] = fe
				}()
			}
			wg.Wait()
			if firstErr != nil {
				if !req.ReadOnly && (isAbortedTxErr(firstErr) || (len(txState.txID) == 0 && isRetryableServiceErr(firstErr))) {
					return nil, firstErr
				}
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(firstErr)}, nil
			}
			stepResults = append(stepResults, &harnesspb.TransactionStepResult{Result: &harnesspb.TransactionStepResult_ParallelReadsResult{ParallelReadsResult: &harnesspb.TxParallelReadsResult{Results: found}}})

		case *harnesspb.TransactionStep_Mutate:
			if req.ReadOnly {
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{
					CallbackAttempts: attempt,
					Error:            &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, Message: "cannot mutate inside read-only transaction"},
				}, nil
			}
			stepMuts, err := refMutationsFromSpec(c, st.Mutate.Mutations, "")
			if err != nil {
				rollbackIfStarted()
				return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
			}
			for i, m := range stepMuts {
				idx := len(muts)
				muts = append(muts, m)
				if i < len(st.Mutate.PendingTokenIds) && st.Mutate.PendingTokenIds[i] != "" {
					tokens = append(tokens, refPendingToken{id: st.Mutate.PendingTokenIds[i], key: mutationKey(m), idx: idx})
				}
				if st.Mutate.CaptureStaleAttemptToken && attempt == 1 {
					*staleCaptured = true
				}
			}

		case *harnesspb.TransactionStep_FailCallback:
			if st.FailCallback.RetryableDatastoreError && !req.ReadOnly {
				return nil, status.Error(codes.Aborted, st.FailCallback.Message)
			}
			rollbackIfStarted()
			return &harnesspb.RunInTransactionHarnessResponse{
				CallbackAttempts: attempt,
				Error:            &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CALLBACK, Message: st.FailCallback.Message},
			}, nil
		}
	}

	if req.ReadOnly && len(txState.txID) == 0 {
		return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, StepResults: stepResults}, nil
	}
	if !req.ReadOnly && len(txState.txID) == 0 && len(muts) == 0 {
		return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, StepResults: stepResults}, nil
	}

	cmtReq := &pb.CommitRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, Mode: pb.CommitRequest_TRANSACTIONAL, Mutations: muts}
	if len(txState.txID) > 0 {
		cmtReq.TransactionSelector = &pb.CommitRequest_Transaction{Transaction: txState.txID}
	} else {
		cmtReq.TransactionSelector = &pb.CommitRequest_SingleUseTransaction{SingleUseTransaction: refBuildTxOptions(req.ReadOnly, req.ReadTime, txState.prevTx)}
	}
	cmtResp := &pb.CommitResponse{}
	if err := c.callRPC(ctx, "commit", cmtReq, cmtResp); err != nil {
		if isAbortedTxErr(err) && !req.ReadOnly {
			return nil, err
		}
		return &harnesspb.RunInTransactionHarnessResponse{CallbackAttempts: attempt, Error: toRefClientError(err)}, nil
	}

	resolvedKeys := make(map[string]*harnesspb.KeySpec, len(tokens))
	resolvedResults := make(map[string]*harnesspb.MutationResultSpec, len(tokens))
	for _, tk := range tokens {
		mr := refMutationResult(c, cmtResp, tk.idx, tk.key)
		resolvedResults[tk.id] = mr
		if mr.Key != nil {
			resolvedKeys[tk.id] = mr.Key
		}
	}
	return &harnesspb.RunInTransactionHarnessResponse{
		CallbackAttempts:        attempt,
		StepResults:             stepResults,
		CommitTime:              cmtResp.CommitTime,
		IndexUpdates:            cmtResp.IndexUpdates,
		ResolvedPendingKeys:     resolvedKeys,
		ResolvedMutationResults: resolvedResults,
	}, nil
}

func refTxSingleGet(ctx context.Context, c *refClient, policy *harnesspb.ClientPolicySpec, txState *refTxReadState, ks *harnesspb.KeySpec) (*harnesspb.FoundEntity, error) {
	wireKey := refResolveKey(c, ks, "")
	ro, single := refTxOrReadOptions(nil, txState)
	lResp := &pb.LookupResponse{}
	var err error
	if single {
		err = c.callRPC(ctx, "lookup", &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, Keys: []*pb.Key{wireKey}}, lResp)
	} else {
		err = c.callIdempotent(ctx, "lookup", policy, &pb.LookupRequest{ProjectId: c.projectID, DatabaseId: c.databaseID, ReadOptions: ro, Keys: []*pb.Key{wireKey}}, lResp)
	}
	if err != nil {
		return nil, err
	}
	if len(lResp.Transaction) > 0 {
		txState.mu.Lock()
		if len(txState.txID) == 0 {
			txState.txID = append([]byte(nil), lResp.Transaction...)
		}
		txState.mu.Unlock()
	}
	if len(lResp.Found) > 0 {
		return &harnesspb.FoundEntity{Found: true, Entity: refOutputEntity(c, lResp.Found[0].Entity)}, nil
	}
	return &harnesspb.FoundEntity{Found: false}, nil
}

func mutationKey(m *pb.Mutation) *pb.Key {
	switch op := m.Operation.(type) {
	case *pb.Mutation_Insert:
		return op.Insert.GetKey()
	case *pb.Mutation_Upsert:
		return op.Upsert.GetKey()
	case *pb.Mutation_Update:
		return op.Update.GetKey()
	case *pb.Mutation_Delete:
		return op.Delete
	}
	return nil
}

func isAbortedTxErr(err error) bool {
	if st, ok := status.FromError(err); ok {
		return st.Code() == codes.Aborted
	}
	var rk *refKindError
	if errors.As(err, &rk) && rk.rpcCode != nil {
		return *rk.rpcCode == harnesspb.RpcCode_RPC_CODE_ABORTED
	}
	return false
}
