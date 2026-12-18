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

type expectation struct {
	method   string
	optional bool
	validate func(req proto.Message, md metadata.MD, transport harnesspb.Transport) error
	handle   func(req proto.Message, md metadata.MD, transport harnesspb.Transport) (proto.Message, error)
	resp     proto.Message
	err      error
}

type recordedCall struct {
	method        string
	transport     harnesspb.Transport
	metadata      metadata.MD
	req           proto.Message
	validationErr error
}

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
