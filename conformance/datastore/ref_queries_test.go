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
	"fmt"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (s *referenceHarnessServer) RunQuery(ctx context.Context, req *harnesspb.RunQueryHarnessRequest) (*harnesspb.RunQueryHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	return refExecQuery(ctx, c, req.NamespaceId, req.GetStructuredQuery(), req.GetGqlQuery(), req.ReadSpec,
		req.PropertyMask, req.ExplainOptions, req.RequestOptions, req.StopAfterItems,
		req.CheckExplainBeforeDone, req.RoundTripUpsertResults, req.CheckAfterTerminalError, nil, nil, nil)
}

func (s *referenceHarnessServer) RunAggregationQuery(ctx context.Context, req *harnesspb.RunAggregationQueryHarnessRequest) (*harnesspb.RunAggregationQueryHarnessResponse, error) {
	c, err := s.getClient(req.ClientId)
	if err != nil {
		return nil, err
	}
	return refExecAggregation(ctx, c, req.NamespaceId, req.GetStructuredQuery(), req.GetGqlQuery(), req.Aggregations,
		req.ReadSpec, req.ExplainOptions, req.RequestOptions, nil, nil, nil)
}

func refExecQuery(
	ctx context.Context,
	c *refClient,
	reqNS string,
	sq *harnesspb.StructuredQuerySpec,
	gq *harnesspb.GqlQuerySpec,
	rs *harnesspb.ReadSpec,
	pm *harnesspb.PropertyMaskSpec,
	eo *harnesspb.ExplainOptionsSpec,
	ro *harnesspb.RequestOptionsSpec,
	stopAfter int32,
	checkExplainBeforeDone bool,
	roundTripUpsert bool,
	checkAfterTerminalErr bool,
	txState *refTxReadState,
	policyOverride *harnesspb.ClientPolicySpec,
	_ *pb.PartitionId,
) (*harnesspb.RunQueryHarnessResponse, error) {
	var curSQ *pb.Query
	var curGQ *pb.GqlQuery
	if sq != nil {
		curSQ = StructuredQueryToPB(sq)
		if sq.AncestorKey != nil {
			setAncestorInQuery(curSQ, refResolveKey(c, sq.AncestorKey, reqNS))
		}
	} else if gq != nil {
		curGQ = GqlQueryToPB(gq)
	}

	var keysOut []*harnesspb.KeySpec
	var entitiesOut []*harnesspb.EntitySpec
	var metaOut []*harnesspb.EntityMetadata
	var wireEntitiesOut []*pb.Entity
	var lastCursor []byte
	var lastMore harnesspb.MoreResultsTypeSpec
	var lastReadTime *timestamppb.Timestamp
	var lastExplain *harnesspb.ExplainMetricsView
	keysOnly := sq != nil && sq.KeysOnly

	for {
		readOpts, singleRPC := refTxOrReadOptions(rs, txState)
		qReq := &pb.RunQueryRequest{
			ProjectId:      c.projectID,
			DatabaseId:     c.databaseID,
			PartitionId:    c.partition(reqNS),
			ReadOptions:    readOpts,
			PropertyMask:   PropertyMaskToPB(pm),
			ExplainOptions: explainOptionsToPB(eo),
			RequestOptions: RequestOptionsToPB(ro),
		}
		if curSQ != nil {
			qReq.QueryType = &pb.RunQueryRequest_Query{Query: proto.Clone(curSQ).(*pb.Query)}
		} else if curGQ != nil {
			qReq.QueryType = &pb.RunQueryRequest_GqlQuery{GqlQuery: proto.Clone(curGQ).(*pb.GqlQuery)}
		}

		resp := &pb.RunQueryResponse{}
		var err error
		if singleRPC {
			err = c.callRPC(ctx, "runQuery", qReq, resp)
		} else {
			err = c.callIdempotent(ctx, "runQuery", policyOverride, qReq, resp)
		}
		if err != nil {
			var afterErr *harnesspb.ClientError
			if checkAfterTerminalErr {
				afterErr = toRefClientError(err)
			}
			return &harnesspb.RunQueryHarnessResponse{Error: toRefClientError(err), AfterTerminalError: afterErr}, nil
		}
		if txState != nil && len(resp.Transaction) > 0 && len(txState.txID) == 0 {
			txState.txID = append([]byte(nil), resp.Transaction...)
		}
		if resp.ExplainMetrics != nil {
			lastExplain = ExplainMetricsFromPB(resp.ExplainMetrics)
		}
		b := resp.GetBatch()
		if b == nil {
			break
		}
		if b.ReadTime != nil {
			lastReadTime = b.ReadTime
		}
		mr := MoreResultsTypeFromPB(b.MoreResults)
		if mr == harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_UNSPECIFIED {
			return &harnesspb.RunQueryHarnessResponse{
				Error: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, Message: fmt.Sprintf("unspecified/unknown more_results %v", b.MoreResults)},
			}, nil
		}
		lastMore = mr

		for i, er := range b.EntityResults {
			if checkExplainBeforeDone && (i+1 < len(b.EntityResults) || mr == harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NOT_FINISHED) {
				return &harnesspb.RunQueryHarnessResponse{
					Error: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, Message: "explain_metrics accessed before iterator exhaustion"},
				}, nil
			}
			ent := er.GetEntity()
			lastCursor = er.Cursor
			metaOut = append(metaOut, &harnesspb.EntityMetadata{
				Version: er.Version, CreateTime: er.CreateTime, UpdateTime: er.UpdateTime, Cursor: er.Cursor,
			})
			if keysOnly {
				keysOut = append(keysOut, refOutputKey(c, ent.GetKey()))
			} else {
				entitiesOut = append(entitiesOut, refOutputEntity(c, ent))
				wireEntitiesOut = append(wireEntitiesOut, proto.Clone(ent).(*pb.Entity))
			}
			if stopAfter > 0 && int32(len(keysOut)+len(entitiesOut)) >= stopAfter {
				return &harnesspb.RunQueryHarnessResponse{
					Keys: keysOut, Entities: entitiesOut, EntityMetadata: metaOut,
					Cursor: lastCursor, MoreResults: lastMore, ReadTime: lastReadTime, ExplainMetrics: lastExplain,
				}, nil
			}
		}

		if eo != nil && !eo.Analyze {
			if len(b.EntityResults) == 0 {
				break
			}
		}
		if mr != harnesspb.MoreResultsTypeSpec_MORE_RESULTS_TYPE_NOT_FINISHED {
			if len(b.EndCursor) > 0 {
				lastCursor = b.EndCursor
			}
			break
		}
		if checkExplainBeforeDone {
			return &harnesspb.RunQueryHarnessResponse{
				Error: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE, Message: "explain_metrics accessed before multi-batch exhaustion"},
			}, nil
		}
		nextCur := b.EndCursor
		if len(nextCur) == 0 {
			nextCur = b.SkippedCursor
		}
		if resp.Query != nil {
			curSQ = proto.Clone(resp.Query).(*pb.Query)
			curGQ = nil
		}
		if curSQ != nil {
			curSQ.StartCursor = nextCur
			if curSQ.Offset > 0 && b.SkippedResults > 0 {
				if curSQ.Offset > b.SkippedResults {
					curSQ.Offset -= b.SkippedResults
				} else {
					curSQ.Offset = 0
				}
			}
			if curSQ.Limit != nil && len(b.EntityResults) > 0 {
				rem := curSQ.Limit.Value - int32(len(b.EntityResults))
				if rem < 0 {
					rem = 0
				}
				curSQ.Limit = wrapperspb.Int32(rem)
			}
		}
	}

	if roundTripUpsert {
		for _, we := range wireEntitiesOut {
			stripMeaning18PB(we)
			if _, err := refCommitSingle(ctx, c, []*pb.Mutation{{Operation: &pb.Mutation_Upsert{Upsert: we}}}, nil); err != nil {
				return &harnesspb.RunQueryHarnessResponse{Error: toRefClientError(err)}, nil
			}
		}
	}
	return &harnesspb.RunQueryHarnessResponse{
		Keys: keysOut, Entities: entitiesOut, EntityMetadata: metaOut,
		Cursor: lastCursor, MoreResults: lastMore, ReadTime: lastReadTime, ExplainMetrics: lastExplain,
	}, nil
}

func refExecAggregation(
	ctx context.Context,
	c *refClient,
	reqNS string,
	sq *harnesspb.StructuredQuerySpec,
	gq *harnesspb.GqlQuerySpec,
	aggs []*harnesspb.AggregationSpec,
	rs *harnesspb.ReadSpec,
	eo *harnesspb.ExplainOptionsSpec,
	ro *harnesspb.RequestOptionsSpec,
	txState *refTxReadState,
	policyOverride *harnesspb.ClientPolicySpec,
	_ *pb.PartitionId,
) (*harnesspb.RunAggregationQueryHarnessResponse, error) {
	readOpts, singleRPC := refTxOrReadOptions(rs, txState)
	aqReq := &pb.RunAggregationQueryRequest{
		ProjectId:      c.projectID,
		DatabaseId:     c.databaseID,
		PartitionId:    c.partition(reqNS),
		ReadOptions:    readOpts,
		ExplainOptions: explainOptionsToPB(eo),
		RequestOptions: RequestOptionsToPB(ro),
	}
	if sq != nil {
		pbSQ := StructuredQueryToPB(sq)
		if sq.AncestorKey != nil {
			setAncestorInQuery(pbSQ, refResolveKey(c, sq.AncestorKey, reqNS))
		}
		aqReq.QueryType = &pb.RunAggregationQueryRequest_AggregationQuery{
			AggregationQuery: &pb.AggregationQuery{
				QueryType:    &pb.AggregationQuery_NestedQuery{NestedQuery: pbSQ},
				Aggregations: AggregationsToPB(aggs),
			},
		}
	} else if gq != nil {
		aqReq.QueryType = &pb.RunAggregationQueryRequest_GqlQuery{GqlQuery: GqlQueryToPB(gq)}
	}
	resp := &pb.RunAggregationQueryResponse{}
	var err error
	if singleRPC {
		err = c.callRPC(ctx, "runAggregationQuery", aqReq, resp)
	} else {
		err = c.callIdempotent(ctx, "runAggregationQuery", policyOverride, aqReq, resp)
	}
	if err != nil {
		return &harnesspb.RunAggregationQueryHarnessResponse{Error: toRefClientError(err)}, nil
	}
	if txState != nil && len(resp.Transaction) > 0 && len(txState.txID) == 0 {
		txState.txID = append([]byte(nil), resp.Transaction...)
	}
	var rows []*harnesspb.AggregationResultRow
	var firstResults map[string]*harnesspb.ValueSpec
	if b := resp.GetBatch(); b != nil {
		for _, ar := range b.AggregationResults {
			m := make(map[string]*harnesspb.ValueSpec, len(ar.AggregateProperties))
			for k, v := range ar.AggregateProperties {
				m[k] = refOutputValue(c, v)
			}
			rows = append(rows, &harnesspb.AggregationResultRow{Properties: m})
		}
		if len(rows) == 1 {
			firstResults = rows[0].Properties
		}
	}
	return &harnesspb.RunAggregationQueryHarnessResponse{
		Results:        firstResults,
		Rows:           rows,
		ReadTime:       resp.GetBatch().GetReadTime(),
		ExplainMetrics: ExplainMetricsFromPB(resp.ExplainMetrics),
	}, nil
}

func explainOptionsToPB(eo *harnesspb.ExplainOptionsSpec) *pb.ExplainOptions {
	if eo == nil {
		return nil
	}
	return &pb.ExplainOptions{Analyze: eo.Analyze}
}

func setAncestorInQuery(q *pb.Query, k *pb.Key) {
	if q == nil || k == nil {
		return
	}
	if q.Filter == nil {
		return
	}
	if pf := q.Filter.GetPropertyFilter(); pf != nil && pf.Op == pb.PropertyFilter_HAS_ANCESTOR {
		pf.Value = &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: k}}
		return
	}
	if cf := q.Filter.GetCompositeFilter(); cf != nil {
		for _, ch := range cf.Filters {
			if pf := ch.GetPropertyFilter(); pf != nil && pf.Op == pb.PropertyFilter_HAS_ANCESTOR {
				pf.Value = &pb.Value{ValueType: &pb.Value_KeyValue{KeyValue: k}}
			}
		}
	}
}
