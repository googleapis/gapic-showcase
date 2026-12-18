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
	"strings"
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestErrorConversionHelpers(t *testing.T) {
	t.Run("rpc_code_conversions", func(t *testing.T) {
		p := rpcCodePtr(harnesspb.RpcCode_RPC_CODE_ABORTED)
		if p == nil || *p != harnesspb.RpcCode_RPC_CODE_ABORTED {
			t.Errorf("rpcCodePtr failed: %v", p)
		}
		if got := grpcCodeToRpcCode(codes.AlreadyExists); got != harnesspb.RpcCode_RPC_CODE_ALREADY_EXISTS {
			t.Errorf("grpcCodeToRpcCode(AlreadyExists) = %v, want RPC_CODE_ALREADY_EXISTS", got)
		}
		if got := rpcCodeToGRPC(harnesspb.RpcCode_RPC_CODE_NOT_FOUND); got != codes.NotFound {
			t.Errorf("rpcCodeToGRPC(RPC_CODE_NOT_FOUND) = %v, want NotFound", got)
		}
	})

	t.Run("extract_error_info", func(t *testing.T) {
		if got := extractErrorInfo(errors.New("plain")); got != nil {
			t.Errorf("plain error yielded %+v, want nil ErrorInfoSpec", got)
		}
		st, err := status.New(codes.AlreadyExists, "exists").WithDetails(&errdetails.ErrorInfo{
			Reason:   "ALREADY_EXISTS",
			Domain:   "datastore.googleapis.com",
			Metadata: map[string]string{"k": "v"},
		})
		if err != nil {
			t.Fatalf("WithDetails failed: %v", err)
		}
		ei := extractErrorInfo(st.Err())
		if ei == nil {
			t.Fatal("extractErrorInfo returned nil, want populated ErrorInfoSpec")
		}
		if ei.Reason != "ALREADY_EXISTS" || ei.Domain != "datastore.googleapis.com" || ei.Metadata["k"] != "v" {
			t.Errorf("extractErrorInfo mismatch: %+v", ei)
		}
	})

	t.Run("format_client_error", func(t *testing.T) {
		if got := formatClientError(nil); got != "<nil>" {
			t.Errorf("formatClientError(nil) = %q, want %q", got, "<nil>")
		}
		msg := formatClientError(&harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			RpcCode: rpcCodePtr(harnesspb.RpcCode_RPC_CODE_ABORTED),
			Message: "contended",
		})
		if !strings.Contains(msg, "ERROR_KIND_SERVICE") || !strings.Contains(msg, "contended") {
			t.Errorf("unexpected formatted error: %s", msg)
		}
	})
}
