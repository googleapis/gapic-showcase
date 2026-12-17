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

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestErrorAssertions(t *testing.T) {
	if err := CheckNoError(nil, "Get"); err != nil {
		t.Fatalf("CheckNoError(nil) failed: %v", err)
	}
	unimpl := &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED, Message: "unsupported"}
	if err := CheckNoError(unimpl, "Get"); !errors.Is(err, ErrScenarioSkipped) {
		t.Fatalf("expected ErrScenarioSkipped, got %v", err)
	}
	if err := CheckNoError(&harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_SERVICE}, "Get"); err == nil || errors.Is(err, ErrScenarioSkipped) {
		t.Fatalf("expected non-skip error, got %v", err)
	}

	if err := AssertClientError(nil, harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION); err == nil {
		t.Fatal("expected error for nil ClientError")
	}
	if err := AssertClientError(unimpl, harnesspb.ErrorKind_ERROR_KIND_SERVICE); !errors.Is(err, ErrScenarioSkipped) {
		t.Fatalf("expected skip when harness unimplemented, got %v", err)
	}
	svcErr := &harnesspb.ClientError{
		Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
		RpcCode: RpcCodePtr(harnesspb.RpcCode_RPC_CODE_ABORTED),
	}
	if err := AssertClientError(svcErr, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_ABORTED); err != nil {
		t.Fatalf("unexpected failure for matching service error: %v", err)
	}
	if err := AssertClientError(svcErr, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_NOT_FOUND); err == nil {
		t.Fatal("expected mismatch for wrong rpc_code")
	}
}
