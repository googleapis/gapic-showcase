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

// errScenarioSkipped signals that the client library or harness does not
// implement the feature required by a scenario.
var errScenarioSkipped = errors.New("feature not implemented")

func skipError(errProto *harnesspb.ClientError, contextMsg string) error {
	return fmt.Errorf("%w (%s): %s", errScenarioSkipped, contextMsg, summarizeClientError(errProto))
}

func checkNoError(errProto *harnesspb.ClientError, op string) error {
	if errProto == nil {
		return nil
	}
	if errProto.Kind == harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		return skipError(errProto, op)
	}
	return fmt.Errorf("%s returned unexpected error: %s", op, summarizeClientError(errProto))
}

func assertClientError(errProto *harnesspb.ClientError, wantKind harnesspb.ErrorKind, wantCode ...harnesspb.RpcCode) error {
	if errProto == nil {
		return fmt.Errorf("expected error of kind %s, got nil", wantKind)
	}
	if errProto.Kind == harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED && wantKind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		return skipError(errProto, fmt.Sprintf("want %s", wantKind))
	}
	if errProto.Kind != wantKind {
		return fmt.Errorf("expected error kind %s, got %s", wantKind, summarizeClientError(errProto))
	}
	if len(wantCode) > 0 {
		if errProto.RpcCode == nil {
			return fmt.Errorf("expected rpc_code %s on error %s, got nil", wantCode[0], summarizeClientError(errProto))
		}
		if errProto.GetRpcCode() != wantCode[0] {
			return fmt.Errorf("expected rpc_code %s, got %s (%s)", wantCode[0], errProto.GetRpcCode(), summarizeClientError(errProto))
		}
	}
	return nil
}
