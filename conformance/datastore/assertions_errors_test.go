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

func TestCheckNoError(t *testing.T) {
	unimpl := &harnesspb.ClientError{
		Kind:    harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
		Message: "unsupported",
	}

	t.Run("nil", func(t *testing.T) {
		if err := checkNoError(nil, "Get"); err != nil {
			t.Errorf("checkNoError(nil) = %v, want nil", err)
		}
	})

	t.Run("feature_not_implemented", func(t *testing.T) {
		gotErr := checkNoError(unimpl, "Get")
		if !errors.Is(gotErr, errScenarioSkipped) {
			t.Errorf("checkNoError(unimpl) = %v, want %v", gotErr, errScenarioSkipped)
		}
	})

	t.Run("service_error", func(t *testing.T) {
		gotErr := checkNoError(&harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_SERVICE}, "Get")
		if gotErr == nil {
			t.Error("checkNoError(service error) = nil, want error")
		}
		if errors.Is(gotErr, errScenarioSkipped) {
			t.Errorf("checkNoError(service error) = %v, should not wrap errScenarioSkipped", gotErr)
		}
	})
}

func TestAssertClientError(t *testing.T) {
	for _, test := range []struct {
		name     string
		errProto *harnesspb.ClientError
		wantKind harnesspb.ErrorKind
		wantCode []harnesspb.RpcCode
	}{
		{
			name:     "matching_kind_without_code",
			errProto: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION,
		},
		{
			name: "matching_service_kind_and_code",
			errProto: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode: harnesspb.RpcCode_RPC_CODE_ABORTED.Enum(),
			},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			wantCode: []harnesspb.RpcCode{harnesspb.RpcCode_RPC_CODE_ABORTED},
		},
		{
			name:     "feature_not_implemented_expected",
			errProto: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := assertClientError(test.errProto, test.wantKind, test.wantCode...); err != nil {
				t.Errorf("assertClientError() = %v, want nil", err)
			}
		})
	}
}

func TestAssertClientError_Error(t *testing.T) {
	for _, test := range []struct {
		name     string
		errProto *harnesspb.ClientError
		wantKind harnesspb.ErrorKind
		wantCode []harnesspb.RpcCode
		wantSkip bool
	}{
		{
			name:     "nil_error",
			errProto: nil,
			wantKind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION,
		},
		{
			name:     "feature_not_implemented_returns_skip",
			errProto: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED, Message: "unsupported"},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			wantSkip: true,
		},
		{
			name:     "wrong_kind",
			errProto: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_TIMEOUT},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_SERVICE,
		},
		{
			name:     "missing_rpc_code",
			errProto: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_SERVICE},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			wantCode: []harnesspb.RpcCode{harnesspb.RpcCode_RPC_CODE_ABORTED},
		},
		{
			name: "wrong_rpc_code",
			errProto: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode: harnesspb.RpcCode_RPC_CODE_ABORTED.Enum(),
			},
			wantKind: harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			wantCode: []harnesspb.RpcCode{harnesspb.RpcCode_RPC_CODE_NOT_FOUND},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := assertClientError(test.errProto, test.wantKind, test.wantCode...)
			if gotErr == nil {
				t.Fatal("assertClientError() = nil, want error")
			}
			if gotSkip := errors.Is(gotErr, errScenarioSkipped); gotSkip != test.wantSkip {
				t.Errorf("errors.Is(errScenarioSkipped) = %t, want %t (err=%v)", gotSkip, test.wantSkip, gotErr)
			}
		})
	}
}
