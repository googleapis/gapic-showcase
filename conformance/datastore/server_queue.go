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
	"fmt"
	"sync"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Expectation scripts a single expected Datastore data-plane RPC on SimServer.
type Expectation struct {
	Method   string
	Optional bool
	Validate func(req proto.Message, md metadata.MD, transport harnesspb.Transport) error
	Handle   func(req proto.Message, md metadata.MD, transport harnesspb.Transport) (proto.Message, error)
	Resp     proto.Message
	Err      error
}

// RecordedCall captures an observed Datastore data-plane RPC and its request details.
type RecordedCall struct {
	Method        string
	Transport     harnesspb.Transport
	Metadata      metadata.MD
	Req           proto.Message
	ValidationErr error
}

type expectQueue struct {
	mu                              sync.Mutex
	expectations                    []Expectation
	calls                           []RecordedCall
	implicitRollbacks               []RecordedCall
	unexpectedErrors                []error
	allowImplicitRollbackAfterAbort bool
	lastCommitAborted               bool
	implicitRollbackValidator       func(req *pb.RollbackRequest, md metadata.MD, transport harnesspb.Transport) error
}

func newExpectQueue() *expectQueue {
	return &expectQueue{allowImplicitRollbackAfterAbort: true}
}

// Reset clears queued expectations and recorded calls.
func (q *expectQueue) Reset() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expectations = nil
	q.calls = nil
	q.implicitRollbacks = nil
	q.unexpectedErrors = nil
	q.lastCommitAborted = false
	q.allowImplicitRollbackAfterAbort = true
	q.implicitRollbackValidator = nil
}

// SetImplicitRollbackConfig configures whether an implicit Rollback sent after an
// ABORTED Commit is accepted without consuming the next retry expectation.
func (q *expectQueue) SetImplicitRollbackConfig(allow bool, validator func(*pb.RollbackRequest, metadata.MD, harnesspb.Transport) error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.allowImplicitRollbackAfterAbort = allow
	q.implicitRollbackValidator = validator
}

// Expect appends one or more scripted expectations in FIFO order.
func (q *expectQueue) Expect(exps ...Expectation) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expectations = append(q.expectations, exps...)
}

// Calls returns a copy of all matched recorded RPCs.
func (q *expectQueue) Calls() []RecordedCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]RecordedCall(nil), q.calls...)
}

// ImplicitRollbacks returns a copy of benign implicit Rollback calls absorbed after ABORTED Commits.
func (q *expectQueue) ImplicitRollbacks() []RecordedCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]RecordedCall(nil), q.implicitRollbacks...)
}

// VerifyAllExpectationsMet checks that every non-optional expected RPC ran and passed validation.
func (q *expectQueue) VerifyAllExpectationsMet() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.unexpectedErrors) > 0 {
		return q.unexpectedErrors[0]
	}
	for i, c := range q.calls {
		if c.ValidationErr != nil {
			return fmt.Errorf("call %d (%s) validation failed: %w", i, c.Method, c.ValidationErr)
		}
	}
	for i, rb := range q.implicitRollbacks {
		if rb.ValidationErr != nil {
			return fmt.Errorf("implicit rollback %d validation failed: %w", i, rb.ValidationErr)
		}
	}
	var remaining []string
	for _, e := range q.expectations {
		if !e.Optional {
			remaining = append(remaining, e.Method)
		}
	}
	if len(remaining) > 0 {
		return fmt.Errorf("unconsumed expectations remaining: %v", remaining)
	}
	return nil
}

func (q *expectQueue) dispatch(method string, transport harnesspb.Transport, md metadata.MD, req proto.Message) (proto.Message, error) {
	reqCopy := proto.Clone(req)
	mdCopy := md.Copy()

	q.mu.Lock()
	if method == "Rollback" && q.lastCommitAborted && q.allowImplicitRollbackAfterAbort {
		if nextIsRollback := len(q.expectations) > 0 && q.expectations[0].Method == "Rollback"; !nextIsRollback {
			q.lastCommitAborted = false
			var valErr error
			if q.implicitRollbackValidator != nil {
				if rbReq, ok := reqCopy.(*pb.RollbackRequest); ok {
					valErr = q.implicitRollbackValidator(rbReq, mdCopy, transport)
				}
			}
			q.implicitRollbacks = append(q.implicitRollbacks, RecordedCall{
				Method: method, Transport: transport, Metadata: mdCopy, Req: reqCopy, ValidationErr: valErr,
			})
			q.mu.Unlock()
			return &pb.RollbackResponse{}, nil
		}
	}
	for len(q.expectations) > 0 && q.expectations[0].Method != method && q.expectations[0].Optional {
		q.expectations = q.expectations[1:]
	}
	if len(q.expectations) == 0 {
		err := fmt.Errorf("unexpected RPC %s (no remaining scripted expectations)", method)
		q.unexpectedErrors = append(q.unexpectedErrors, err)
		q.mu.Unlock()
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	exp := q.expectations[0]
	q.expectations = q.expectations[1:]
	if exp.Method != method {
		err := fmt.Errorf("expected RPC %s, got %s", exp.Method, method)
		q.unexpectedErrors = append(q.unexpectedErrors, err)
		q.mu.Unlock()
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	q.mu.Unlock()

	var valErr error
	if exp.Validate != nil {
		valErr = exp.Validate(reqCopy, mdCopy, transport)
	}
	var resp proto.Message
	var rpcErr error
	if exp.Handle != nil {
		resp, rpcErr = exp.Handle(reqCopy, mdCopy, transport)
	} else {
		resp, rpcErr = exp.Resp, exp.Err
	}

	q.mu.Lock()
	q.calls = append(q.calls, RecordedCall{
		Method: method, Transport: transport, Metadata: mdCopy, Req: reqCopy, ValidationErr: valErr,
	})
	if method == "Commit" && status.Code(rpcErr) == codes.Aborted {
		q.lastCommitAborted = true
	} else if method != "Rollback" {
		q.lastCommitAborted = false
	}
	q.mu.Unlock()
	return resp, rpcErr
}
