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
	"slices"
	"sync"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// expectation scripts a single Datastore RPC in an expectQueue. When handle is
// non-nil it produces the response and error dynamically; otherwise resp and
// err are returned as-is. Setting optional allows dispatch to skip this entry
// when a later method arrives (for example, an optional BeginTransaction before
// a single-use Commit; see SPEC.md section 4.3).
type expectation struct {
	method   string
	optional bool
	validate func(req proto.Message, md metadata.MD, transport harnesspb.Transport) error
	handle   func(req proto.Message, md metadata.MD, transport harnesspb.Transport) (proto.Message, error)
	resp     proto.Message
	err      error
}

// recordedCall records a dispatched RPC's transport, metadata, cloned request,
// and any validation error for post-scenario inspection and reporting.
type recordedCall struct {
	method        string
	transport     harnesspb.Transport
	metadata      metadata.MD
	req           proto.Message
	validationErr error
}

// expectQueue scripts and verifies the FIFO sequence of Datastore RPCs handled
// by the simulated conformance server during a single scenario. Before invoking
// the harness, a scenario registers expected RPCs via expect; as the client
// under test issues gRPC or HTTP/JSON calls, the server forwards each request
// to dispatch, which matches it against the next expectation, runs any validate
// callback, records the call, and returns the scripted response or error.
//
// When the scenario ends, the runner calls verifyAllExpectationsMet to fail on
// unexpected RPCs, validation errors, or unconsumed non-optional expectations.
// Optional expectations and implicit post-abort Rollback absorption accommodate
// specification-permitted wire variations; see SPEC.md section 4.3 for details.
type expectQueue struct {
	mu                              sync.Mutex
	expectations                    []expectation
	calls                           []recordedCall
	implicitRollbacks               []recordedCall
	unexpectedErrors                []error
	allowImplicitRollbackAfterAbort bool
	lastCommitAborted               bool
	implicitRollbackValidator       func(req *pb.RollbackRequest, md metadata.MD, transport harnesspb.Transport) error
}

func newExpectQueue() *expectQueue {
	return &expectQueue{allowImplicitRollbackAfterAbort: true}
}

func (q *expectQueue) reset() {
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

// setImplicitRollbackConfig controls whether a best-effort Rollback immediately
// after an ABORTED Commit is absorbed into implicitRollbacks without consuming
// the next queued expectation (SPEC.md section 4.3).
func (q *expectQueue) setImplicitRollbackConfig(allow bool, validator func(*pb.RollbackRequest, metadata.MD, harnesspb.Transport) error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.allowImplicitRollbackAfterAbort = allow
	q.implicitRollbackValidator = validator
}

func (q *expectQueue) expect(exps ...expectation) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expectations = append(q.expectations, exps...)
}

func (q *expectQueue) recordedCalls() []recordedCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return slices.Clone(q.calls)
}

func (q *expectQueue) recordedImplicitRollbacks() []recordedCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return slices.Clone(q.implicitRollbacks)
}

// verifyAllExpectationsMet returns the first unexpected-RPC error, validation
// error, or list of unconsumed non-optional expectations.
func (q *expectQueue) verifyAllExpectationsMet() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.unexpectedErrors) > 0 {
		return q.unexpectedErrors[0]
	}
	for i, c := range q.calls {
		if c.validationErr != nil {
			return fmt.Errorf("call %d (%s) validation: %w", i, c.method, c.validationErr)
		}
	}
	for i, rb := range q.implicitRollbacks {
		if rb.validationErr != nil {
			return fmt.Errorf("implicit rollback %d validation: %w", i, rb.validationErr)
		}
	}
	var remaining []string
	for _, e := range q.expectations {
		if !e.optional {
			remaining = append(remaining, e.method)
		}
	}
	if len(remaining) > 0 {
		return fmt.Errorf("unconsumed expectations remaining: %v", remaining)
	}
	return nil
}

// dispatch matches an incoming gRPC or HTTP/JSON RPC against the queue, runs
// any validate/handle callbacks, and records the call. Unexpected or
// out-of-order RPCs are recorded and fail with codes.FailedPrecondition.
func (q *expectQueue) dispatch(method string, transport harnesspb.Transport, md metadata.MD, req proto.Message) (proto.Message, error) {
	reqCopy := proto.Clone(req)
	mdCopy := md.Copy()

	q.mu.Lock()
	if method == "Rollback" && q.lastCommitAborted && q.allowImplicitRollbackAfterAbort {
		nextIsRollback := len(q.expectations) > 0 && q.expectations[0].method == "Rollback"
		if !nextIsRollback {
			q.lastCommitAborted = false
			var valErr error
			if q.implicitRollbackValidator != nil {
				if rbReq, ok := reqCopy.(*pb.RollbackRequest); ok {
					valErr = q.implicitRollbackValidator(rbReq, mdCopy, transport)
				}
			}
			q.implicitRollbacks = append(q.implicitRollbacks, recordedCall{
				method: method, transport: transport, metadata: mdCopy, req: reqCopy, validationErr: valErr,
			})
			q.mu.Unlock()
			return &pb.RollbackResponse{}, nil
		}
	}
	for len(q.expectations) > 0 && q.expectations[0].method != method && q.expectations[0].optional {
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
	if exp.method != method {
		err := fmt.Errorf("expected RPC %s, got %s", exp.method, method)
		q.unexpectedErrors = append(q.unexpectedErrors, err)
		q.mu.Unlock()
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	q.mu.Unlock()

	var valErr error
	if exp.validate != nil {
		valErr = exp.validate(reqCopy, mdCopy, transport)
	}
	resp, rpcErr := exp.resp, exp.err
	if exp.handle != nil {
		resp, rpcErr = exp.handle(reqCopy, mdCopy, transport)
	}

	q.mu.Lock()
	q.calls = append(q.calls, recordedCall{
		method: method, transport: transport, metadata: mdCopy, req: reqCopy, validationErr: valErr,
	})
	if method == "Commit" && status.Code(rpcErr) == codes.Aborted {
		q.lastCommitAborted = true
	} else if method != "Rollback" {
		q.lastCommitAborted = false
	}
	q.mu.Unlock()
	return resp, rpcErr
}
