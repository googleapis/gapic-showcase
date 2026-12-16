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
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func txReadOnlyScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxReadOnlyWithReadTime",
			Category: "transactions",
			SpecRef:  "Spec §8.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Acct", "ro")
				pbK := KeyToPB(absStrKey("p1", "", "", "Acct", "ro"))
				readTS := time.Unix(1700000000, 0).UTC()
				env.Server.Expect(
					Expectation{
						Method: "BeginTransaction",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							ro := req.(*pb.BeginTransactionRequest).GetTransactionOptions().GetReadOnly()
							if ro == nil || !ro.GetReadTime().AsTime().Equal(readTS) {
								return fmt.Errorf("expected ReadOnly(read_time=%v), got %+v", readTS, req)
							}
							return nil
						},
						Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-ro")},
					},
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}}},
					Expectation{Method: "Commit", Resp: &pb.CommitResponse{}},
				)

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, ReadOnly: true, ReadTime: timestamppb.New(readTS),
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: k}}}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(tr.Error, "RunInTransaction(ReadOnly+ReadTime)")
			},
		},
		{
			Name:     "TxReadOnlyRejectsWrite",
			Category: "transactions",
			SpecRef:  "Spec §8.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, ReadOnly: true, BeginLater: true, MaxAttempts: 1,
					Steps: []*harnesspb.TransactionStep{{
						Step: &harnesspb.TransactionStep_Mutate{Mutate: &harnesspb.TxMutateStep{
							UseConvenienceMethods: true,
							Mutations: []*harnesspb.MutationSpec{{
								Op:     harnesspb.MutationOp_MUTATION_OP_UPSERT,
								Entity: &harnesspb.EntitySpec{Key: strKey("Task", "nope"), Properties: map[string]*harnesspb.ValueSpec{"x": intVal(1)}},
							}},
						}},
					}},
				})
				if err != nil {
					return err
				}
				if tr.Error == nil {
					return fmt.Errorf("expected error when writing inside ReadOnly tx, got nil")
				}
				if tr.Error.Kind != harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION &&
					tr.Error.Kind != harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE {
					return fmt.Errorf("expected CLIENT_VALIDATION or CLIENT_STATE, got %s", FormatClientError(tr.Error))
				}
				if len(env.Server.Calls()) != 0 {
					return fmt.Errorf("expected zero RPCs when write rejected locally, got %d", len(env.Server.Calls()))
				}
				return nil
			},
		},
	}
}
