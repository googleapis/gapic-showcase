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

package goharness

import (
	"context"
	"errors"
	"fmt"
	"testing"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestToClientError(t *testing.T) {
	if toClientError(nil) != nil {
		t.Fatal("expected nil for nil error")
	}
	if ce := featureNotImplemented("nope"); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED || ce.Message != "nope" {
		t.Fatalf("featureNotImplemented mismatch: %+v", ce)
	}
	if ce := toClientError(fmt.Errorf("wrap: %w", errFeatureNotImplemented)); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		t.Fatalf("unexpected kind: %v", ce.Kind)
	}
	if ce := toClientError(&callbackError{msg: "boom"}); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_CALLBACK {
		t.Fatalf("unexpected kind: %v", ce.Kind)
	}
	if ce := toClientError(ds.ErrConcurrentTransaction); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_SERVICE || ce.GetRpcCode() != harnesspb.RpcCode_RPC_CODE_ABORTED {
		t.Fatalf("unexpected ErrConcurrentTransaction mapping: %+v", ce)
	}
	st, err := status.New(codes.NotFound, "missing").WithDetails(&errdetails.ErrorInfo{Reason: "NOT_FOUND", Domain: "datastore.googleapis.com"})
	if err != nil {
		t.Fatalf("WithDetails failed: %v", err)
	}
	if ce := toClientError(st.Err()); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_SERVICE || ce.ErrorInfo.GetReason() != "NOT_FOUND" {
		t.Fatalf("unexpected gRPC status mapping: %+v", ce)
	}
	if ce := toClientError(context.DeadlineExceeded); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_TIMEOUT {
		t.Fatalf("unexpected timeout mapping: %v", ce.Kind)
	}
	if ce := toClientError(errors.New("datastore: internal error: server returned the wrong number of entities")); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE {
		t.Fatalf("unexpected internal state mapping: %v", ce.Kind)
	}
	if ce := toClientError(ds.MultiError{nil, ds.ErrInvalidKey}); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION {
		t.Fatalf("unexpected MultiError mapping: %v", ce.Kind)
	}
	if ce := toClientError(errors.New("other")); ce.Kind != harnesspb.ErrorKind_ERROR_KIND_UNSPECIFIED {
		t.Fatalf("unexpected fallback mapping: %v", ce.Kind)
	}
}
