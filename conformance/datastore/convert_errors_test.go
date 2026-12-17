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
	p := RpcCodePtr(harnesspb.RpcCode_RPC_CODE_ABORTED)
	if p == nil || *p != harnesspb.RpcCode_RPC_CODE_ABORTED {
		t.Fatalf("RpcCodePtr failed: %v", p)
	}
	if GRPCCodeToRpcCode(codes.AlreadyExists) != harnesspb.RpcCode_RPC_CODE_ALREADY_EXISTS {
		t.Fatal("GRPCCodeToRpcCode mismatch")
	}
	if RpcCodeToGRPC(harnesspb.RpcCode_RPC_CODE_NOT_FOUND) != codes.NotFound {
		t.Fatal("RpcCodeToGRPC mismatch")
	}

	if ExtractErrorInfo(errors.New("plain")) != nil {
		t.Fatal("plain error should yield nil ErrorInfoSpec")
	}
	st, err := status.New(codes.AlreadyExists, "exists").WithDetails(&errdetails.ErrorInfo{
		Reason:   "ALREADY_EXISTS",
		Domain:   "datastore.googleapis.com",
		Metadata: map[string]string{"k": "v"},
	})
	if err != nil {
		t.Fatalf("WithDetails failed: %v", err)
	}
	ei := ExtractErrorInfo(st.Err())
	if ei == nil || ei.Reason != "ALREADY_EXISTS" || ei.Domain != "datastore.googleapis.com" || ei.Metadata["k"] != "v" {
		t.Fatalf("ExtractErrorInfo mismatch: %+v", ei)
	}

	if FormatClientError(nil) != "<nil>" {
		t.Fatal("FormatClientError(nil) should be <nil>")
	}
	msg := FormatClientError(&harnesspb.ClientError{
		Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
		RpcCode: RpcCodePtr(harnesspb.RpcCode_RPC_CODE_ABORTED),
		Message: "contended",
	})
	if !strings.Contains(msg, "ERROR_KIND_SERVICE") || !strings.Contains(msg, "contended") {
		t.Fatalf("unexpected formatted error: %s", msg)
	}
}
