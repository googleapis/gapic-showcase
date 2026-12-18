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

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// summarizeClientError formats a ClientError concisely for diagnostics.
func summarizeClientError(e *harnesspb.ClientError) string {
	if e == nil {
		return "<nil>"
	}
	httpStatus := "<nil>"
	if e.HttpStatus != nil {
		httpStatus = fmt.Sprintf("%d", e.GetHttpStatus())
	}
	return fmt.Sprintf("kind=%s rpc_code=%v http_status=%s msg=%q", e.Kind, e.RpcCode, httpStatus, e.Message)
}
