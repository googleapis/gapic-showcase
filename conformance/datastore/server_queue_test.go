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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestExpectQueueOptionalAndImplicitRollback(t *testing.T) {
	q := newExpectQueue()
	q.Expect(
		Expectation{Method: "BeginTransaction", Optional: true, Resp: &pb.BeginTransactionResponse{Transaction: []byte("tx1")}},
		Expectation{Method: "Commit", Err: status.Error(codes.Aborted, "conflict")},
		Expectation{Method: "Commit", Resp: &pb.CommitResponse{}},
		Expectation{Method: "Rollback", Optional: true, Resp: &pb.RollbackResponse{}},
	)

	// Skip optional BeginTransaction and go straight to Commit.
	if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); status.Code(err) != codes.Aborted {
		t.Fatalf("expected Aborted, got %v", err)
	}
	// Implicit rollback right after Aborted Commit should be absorbed without consuming the retry Commit.
	if _, err := q.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.RollbackRequest{Transaction: []byte("tx1")}); err != nil {
		t.Fatalf("expected absorbed rollback, got %v", err)
	}
	if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); err != nil {
		t.Fatalf("expected retry Commit to succeed, got %v", err)
	}
	if err := q.VerifyAllExpectationsMet(); err != nil {
		t.Fatalf("expected remaining optional expectation to be ignored, got %v", err)
	}
	if len(q.Calls()) != 2 || len(q.ImplicitRollbacks()) != 1 {
		t.Fatalf("unexpected call counts: calls=%d implicit=%d", len(q.Calls()), len(q.ImplicitRollbacks()))
	}
}
