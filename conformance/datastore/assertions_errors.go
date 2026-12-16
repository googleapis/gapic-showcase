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
	"fmt"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// ErrScenarioSkipped signals that the harness reported FEATURE_NOT_IMPLEMENTED for a scenario.
var ErrScenarioSkipped = errors.New("feature not implemented by harness")

// SkipError wraps an unimplemented feature error as ErrScenarioSkipped.
func SkipError(errProto *harnesspb.ClientError, contextMsg string) error {
	return fmt.Errorf("%w (%s): %s", ErrScenarioSkipped, contextMsg, FormatClientError(errProto))
}

// CheckNoError verifies that a harness ClientError is nil, returning ErrScenarioSkipped
// if the harness reports ERROR_KIND_FEATURE_NOT_IMPLEMENTED.
func CheckNoError(errProto *harnesspb.ClientError, op string) error {
	if errProto == nil {
		return nil
	}
	if errProto.Kind == harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		return SkipError(errProto, op)
	}
	return fmt.Errorf("%s returned unexpected error: %s", op, FormatClientError(errProto))
}

// AssertClientError asserts that errProto is non-nil and matches the expected ErrorKind
// (and optional RpcCode). If the harness returns ERROR_KIND_FEATURE_NOT_IMPLEMENTED when
// a different kind was expected, it returns ErrScenarioSkipped.
func AssertClientError(errProto *harnesspb.ClientError, wantKind harnesspb.ErrorKind, wantCode ...harnesspb.RpcCode) error {
	if errProto == nil {
		return fmt.Errorf("expected error of kind %s, got nil", wantKind)
	}
	if errProto.Kind == harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED && wantKind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		return SkipError(errProto, fmt.Sprintf("want %s", wantKind))
	}
	if errProto.Kind != wantKind {
		return fmt.Errorf("expected error kind %s, got %s", wantKind, FormatClientError(errProto))
	}
	if len(wantCode) > 0 {
		if errProto.RpcCode == nil {
			return fmt.Errorf("expected rpc_code %s on error %s, got nil", wantCode[0], FormatClientError(errProto))
		}
		if errProto.GetRpcCode() != wantCode[0] {
			return fmt.Errorf("expected rpc_code %s, got %s (%s)", wantCode[0], errProto.GetRpcCode(), FormatClientError(errProto))
		}
	}
	return nil
}
