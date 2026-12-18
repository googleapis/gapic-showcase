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
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestSimServerGRPC(t *testing.T) {
	srv, err := newSimServer()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.close() })

	if got, want := srv.addrFor(harnesspb.Transport_TRANSPORT_GRPC), srv.addr(); got != want {
		t.Errorf("addrFor(gRPC) = %q, want %q", got, want)
	}

	conn, err := grpc.NewClient(srv.addr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := pb.NewDatastoreClient(conn)
	srv.expect(
		expectation{method: "BeginTransaction", resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-1")}},
		expectation{method: "Lookup", resp: &pb.LookupResponse{}},
		expectation{method: "Commit", resp: &pb.CommitResponse{IndexUpdates: 1}},
	)

	t.Run("rpc_sequence", func(t *testing.T) {
		txResp, err := client.BeginTransaction(t.Context(), &pb.BeginTransactionRequest{ProjectId: "p1"})
		if err != nil {
			t.Errorf("BeginTransaction error: %v", err)
		}
		if txResp != nil && string(txResp.Transaction) != "tx-1" {
			t.Errorf("BeginTransaction transaction = %q, want %q", txResp.Transaction, "tx-1")
		}
		if _, err := client.Lookup(t.Context(), &pb.LookupRequest{ProjectId: "p1"}); err != nil {
			t.Errorf("Lookup error: %v", err)
		}
		if _, err := client.Commit(t.Context(), &pb.CommitRequest{ProjectId: "p1"}); err != nil {
			t.Errorf("Commit error: %v", err)
		}
		if err := srv.verifyAllExpectationsMet(); err != nil {
			t.Errorf("verifyAllExpectationsMet() = %v, want nil", err)
		}
	})
}
