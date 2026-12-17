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
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestSimServerGRPC(t *testing.T) {
	srv, err := NewSimServer()
	if err != nil {
		t.Fatalf("NewSimServer failed: %v", err)
	}
	defer func() { _ = srv.Close() }()

	conn, err := grpc.NewClient(srv.Addr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient failed: %v", err)
	}
	defer func() { _ = conn.Close() }()

	client := pb.NewDatastoreClient(conn)
	srv.Expect(
		Expectation{Method: "BeginTransaction", Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx-1")}},
		Expectation{Method: "Lookup", Resp: &pb.LookupResponse{}},
		Expectation{Method: "Commit", Resp: &pb.CommitResponse{IndexUpdates: 1}},
	)

	txResp, err := client.BeginTransaction(context.Background(), &pb.BeginTransactionRequest{ProjectId: "p1"})
	if err != nil || string(txResp.Transaction) != "tx-1" {
		t.Fatalf("BeginTransaction failed: resp=%v err=%v", txResp, err)
	}
	if _, err := client.Lookup(context.Background(), &pb.LookupRequest{ProjectId: "p1"}); err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if _, err := client.Commit(context.Background(), &pb.CommitRequest{ProjectId: "p1"}); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
	if err := srv.VerifyAllExpectationsMet(); err != nil {
		t.Fatalf("VerifyAllExpectationsMet failed: %v", err)
	}
}
