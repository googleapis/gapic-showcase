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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func txReadOnlyLazyScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "TxReadOnlyLazyZeroReadsNoRpc",
			Category: "transactions",
			SpecRef:  "Spec §8.1, §8.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				before := len(env.Server.Calls())
				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, ReadOnly: true, BeginLater: true,
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(ReadOnly lazy empty)"); err != nil {
					return err
				}
				if len(env.Server.Calls()) != before {
					return fmt.Errorf("expected zero RPCs for lazy empty ReadOnly tx, got %d", len(env.Server.Calls())-before)
				}
				return nil
			},
		},
		{
			Name:     "TxReadOnlyLazySingleReadCommit",
			Category: "transactions",
			SpecRef:  "Spec §8.1, §8.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				txID := []byte("tx-rol")
				k := strKey("Acct", "rol")
				pbK := KeyToPB(absStrKey("p1", "", "", "Acct", "rol"))
				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if req.(*pb.LookupRequest).GetReadOptions().GetNewTransaction().GetReadOnly() == nil {
								return fmt.Errorf("expected Lookup with new_transaction.read_only, got %+v", req)
							}
							return nil
						},
						Resp: &pb.LookupResponse{Transaction: txID, Found: []*pb.EntityResult{{Entity: &pb.Entity{Key: pbK}}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							if !bytes.Equal(req.(*pb.CommitRequest).GetTransaction(), txID) {
								return fmt.Errorf("expected Commit(%q), got %q", txID, req.(*pb.CommitRequest).GetTransaction())
							}
							return nil
						},
						Resp: &pb.CommitResponse{},
					},
				)

				before := len(env.Server.Calls())
				tr, err := env.Harness.RunInTransaction(ctx, &harnesspb.RunInTransactionHarnessRequest{
					ClientId: cid, ReadOnly: true, BeginLater: true,
					Steps: []*harnesspb.TransactionStep{{Step: &harnesspb.TransactionStep_Get{Get: &harnesspb.TxGetStep{Key: k}}}},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(tr.Error, "RunInTransaction(ReadOnly lazy single read)"); err != nil {
					return err
				}
				if len(env.Server.Calls())-before != 2 {
					return fmt.Errorf("expected 2 RPCs (Lookup + Commit, zero BeginTransaction), got %d", len(env.Server.Calls())-before)
				}
				return nil
			},
		},
	}
}
