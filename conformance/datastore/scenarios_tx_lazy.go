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
	"bytes"
	"context"
	"fmt"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func txLazyScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxLazyBeginOnFirstReadAndCommit",
			Category: "transactions",
			SpecRef:  "Spec §8.1, §8.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				txID := []byte("tx-lazy")
				k1 := strKey("Task", "l1")
				pbK1 := KeyToPB(absStrKey("p1", "", "", "Task", "l1"))
				checkTx := func(got []byte, op string) error {
					if !bytes.Equal(got, txID) {
						return fmt.Errorf("%s expected transaction=%q, got %q", op, txID, got)
					}
					return nil
				}

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.LookupRequest).GetReadOptions().GetNewTransaction() == nil {
								return fmt.Errorf("expected first lazy read to send new_transaction")
							}
							return nil
						},
						Resp: &pb.LookupResponse{Transaction: txID, Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK1}}}},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTx(req.(*pb.RunQueryRequest).GetReadOptions().GetTransaction(), "RunQuery")
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTx(req.(*pb.RunAggregationQueryRequest).GetReadOptions().GetTransaction(), "RunAggregationQuery")
						},
						Resp: &pb.RunAggregationQueryResponse{
							Batch: &pb.AggregationResultBatch{AggregationResults: []*pb.AggregationResult{{AggregateProperties: map[string]*pb.Value{"c": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}}},
						},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							cr := req.(*pb.CommitRequest)
							if err := checkTx(cr.GetTransaction(), "Commit"); err != nil {
								return err
							}
							if len(cr.Mutations) != 1 {
								return fmt.Errorf("expected 1 buffered mutation in Commit, got %d", len(cr.Mutations))
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Version: 1}}},
					},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: k1}}},
						{Step: &harnesspb.TransactionStep_RunQuery{RunQuery: &harnesspb.TxRunQueryStep{QuerySpec: &harnesspb.TxRunQueryStep_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}}}}},
						{Step: &harnesspb.TransactionStep_RunAggregationQuery{RunAggregationQuery: &harnesspb.TxRunAggregationQueryStep{
							BaseQuery:    &harnesspb.TxRunAggregationQueryStep_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
							Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
						}}},
						{Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
							Mutations: []*harnesspb.MutationSpec{{Op: harnesspb.MutationOp_MUTATION_OP_UPSERT, Entity: &harnesspb.EntitySpec{Key: k1}}},
						}}},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(tr.Error, "RunInTransaction(lazy)")
			},
		},
		{
			Name:     "TxBeginLaterParallelReadsSerialized",
			Category: "transactions",
			SpecRef:  "Spec §8.2, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				txID := []byte("tx-ser")
				k1, k2 := strKey("Task", "s1"), strKey("Task", "s2")
				pbK1, pbK2 := KeyToPB(absStrKey("p1", "", "", "Task", "s1")), KeyToPB(absStrKey("p1", "", "", "Task", "s2"))

				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Handle: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							if req.(*pb.LookupRequest).GetReadOptions().GetNewTransaction() == nil {
								return nil, fmt.Errorf("expected first parallel read to send new_transaction")
							}
							time.Sleep(60 * time.Millisecond)
							return &pb.LookupResponse{Transaction: txID, Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK1}}}}, nil
						},
					},
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							got := req.(*pb.LookupRequest).GetReadOptions().GetTransaction()
							if !bytes.Equal(got, txID) {
								return fmt.Errorf("expected second parallel read to wait and send transaction=%q, got %q", txID, got)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK2}}}},
					},
					Expectation{Method: "Commit", Optional: true, Resp: &pb.CommitResponse{}},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, BeginLater: true, MaxAttempts: 1,
					Steps: []*harnesspb.TransactionStep{
						{Step: &harnesspb.TransactionStep_ParallelReads{ParallelReads: &harnesspb.TxParallelReadsStep{Keys: []*harnesspb.KeySpec{k1, k2}}}},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(tr.Error, "RunInTransaction(parallel serialized)")
			},
		},
	}
}
