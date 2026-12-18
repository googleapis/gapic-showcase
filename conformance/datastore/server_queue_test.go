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
	"errors"
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestExpectQueue(t *testing.T) {
	t.Run("optional_and_implicit_rollback", func(t *testing.T) {
		q := newExpectQueue()
		q.expect(
			expectation{method: "BeginTransaction", optional: true, resp: &pb.BeginTransactionResponse{Transaction: []byte("tx1")}},
			expectation{method: "Commit", err: status.Error(codes.Aborted, "conflict")},
			expectation{method: "Commit", resp: &pb.CommitResponse{}},
			expectation{method: "Rollback", optional: true, resp: &pb.RollbackResponse{}},
		)
		if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); status.Code(err) != codes.Aborted {
			t.Errorf("Commit code = %v, want Aborted (err=%v)", status.Code(err), err)
		}
		// Implicit rollback right after Aborted Commit is absorbed without consuming the retry Commit.
		if _, err := q.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.RollbackRequest{Transaction: []byte("tx1")}); err != nil {
			t.Errorf("absorbed rollback unexpected error: %v", err)
		}
		if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); err != nil {
			t.Errorf("retry Commit unexpected error: %v", err)
		}
		if err := q.verifyAllExpectationsMet(); err != nil {
			t.Errorf("verifyAllExpectationsMet() = %v, want nil", err)
		}
		if gotCalls, gotRollbacks := len(q.recordedCalls()), len(q.recordedImplicitRollbacks()); gotCalls != 2 || gotRollbacks != 1 {
			t.Errorf("call counts = (calls=%d, implicit=%d), want (2, 1)", gotCalls, gotRollbacks)
		}
		q.reset()
		if gotCalls, gotRollbacks := len(q.recordedCalls()), len(q.recordedImplicitRollbacks()); gotCalls != 0 || gotRollbacks != 0 {
			t.Errorf("after reset: calls=%d implicit=%d, want (0, 0)", gotCalls, gotRollbacks)
		}
	})

	t.Run("custom_handle_and_implicit_rollback_disabled", func(t *testing.T) {
		q := newExpectQueue()
		q.setImplicitRollbackConfig(false, nil)
		q.expect(
			expectation{
				method: "Commit",
				handle: func(proto.Message, metadata.MD, harnesspb.Transport) (proto.Message, error) {
					return nil, status.Error(codes.Aborted, "conflict")
				},
			},
		)
		if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); status.Code(err) != codes.Aborted {
			t.Errorf("Commit code = %v, want Aborted", status.Code(err))
		}
		if _, err := q.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.RollbackRequest{}); status.Code(err) != codes.FailedPrecondition {
			t.Errorf("Rollback code with implicit rollback disabled = %v, want FailedPrecondition", status.Code(err))
		}
	})
}

func TestExpectQueue_Error(t *testing.T) {
	t.Run("unexpected_rpc", func(t *testing.T) {
		q := newExpectQueue()
		if _, err := q.dispatch("Lookup", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.LookupRequest{}); status.Code(err) != codes.FailedPrecondition {
			t.Errorf("dispatch empty code = %v, want FailedPrecondition", status.Code(err))
		}
		if err := q.verifyAllExpectationsMet(); err == nil {
			t.Error("verifyAllExpectationsMet() = nil, want unexpected RPC error")
		}
	})

	t.Run("method_mismatch", func(t *testing.T) {
		q := newExpectQueue()
		q.expect(expectation{method: "Lookup", resp: &pb.LookupResponse{}})
		if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); status.Code(err) != codes.FailedPrecondition {
			t.Errorf("dispatch mismatch code = %v, want FailedPrecondition", status.Code(err))
		}
		if err := q.verifyAllExpectationsMet(); err == nil {
			t.Error("verifyAllExpectationsMet() = nil, want method mismatch error")
		}
	})

	t.Run("validation_errors", func(t *testing.T) {
		wantErr := errors.New("bad header")
		q := newExpectQueue()
		q.expect(expectation{
			method:   "Lookup",
			resp:     &pb.LookupResponse{},
			validate: func(proto.Message, metadata.MD, harnesspb.Transport) error { return wantErr },
		})
		if _, err := q.dispatch("Lookup", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.LookupRequest{}); err != nil {
			t.Errorf("dispatch unexpected error: %v", err)
		}
		if gotErr := q.verifyAllExpectationsMet(); !errors.Is(gotErr, wantErr) {
			t.Errorf("verifyAllExpectationsMet() = %v, want %v", gotErr, wantErr)
		}

		q.reset()
		q.setImplicitRollbackConfig(true, func(*pb.RollbackRequest, metadata.MD, harnesspb.Transport) error {
			return wantErr
		})
		q.expect(expectation{method: "Commit", err: status.Error(codes.Aborted, "conflict")})
		if _, err := q.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.CommitRequest{}); status.Code(err) != codes.Aborted {
			t.Errorf("Commit code = %v, want Aborted", status.Code(err))
		}
		if _, err := q.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, metadata.MD{}, &pb.RollbackRequest{}); err != nil {
			t.Errorf("Rollback unexpected error: %v", err)
		}
		if gotErr := q.verifyAllExpectationsMet(); !errors.Is(gotErr, wantErr) {
			t.Errorf("verifyAllExpectationsMet() = %v, want %v", gotErr, wantErr)
		}
	})

	t.Run("unconsumed_expectation", func(t *testing.T) {
		q := newExpectQueue()
		q.expect(expectation{method: "Lookup", resp: &pb.LookupResponse{}})
		if err := q.verifyAllExpectationsMet(); err == nil {
			t.Error("verifyAllExpectationsMet() = nil, want unconsumed expectation error")
		}
	})
}
