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
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestSummarizeClientError(t *testing.T) {
	for _, test := range []struct {
		name string
		err  *harnesspb.ClientError
		want string
	}{
		{
			name: "nil",
			err:  nil,
			want: "<nil>",
		},
		{
			name: "empty_non_nil",
			err:  &harnesspb.ClientError{},
			want: `kind=ERROR_KIND_UNSPECIFIED rpc_code=<nil> http_status=<nil> msg=""`,
		},
		{
			name: "rpc_code_without_http_status",
			err: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode: harnesspb.RpcCode_RPC_CODE_ABORTED.Enum(),
				Message: "contended",
			},
			want: `kind=ERROR_KIND_SERVICE rpc_code=RPC_CODE_ABORTED http_status=<nil> msg="contended"`,
		},
		{
			name: "http_status_without_rpc_code",
			err: &harnesspb.ClientError{
				Kind:       harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				HttpStatus: new(int32(503)),
				Message:    "unavailable",
			},
			want: `kind=ERROR_KIND_SERVICE rpc_code=<nil> http_status=503 msg="unavailable"`,
		},
		{
			name: "rpc_code_and_http_status",
			err: &harnesspb.ClientError{
				Kind:       harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode:    harnesspb.RpcCode_RPC_CODE_UNAVAILABLE.Enum(),
				HttpStatus: new(int32(503)),
				Message:    "unavailable",
			},
			want: `kind=ERROR_KIND_SERVICE rpc_code=RPC_CODE_UNAVAILABLE http_status=503 msg="unavailable"`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := summarizeClientError(test.err)
			if got != test.want {
				t.Errorf("summarizeClientError() = %q, want %q", got, test.want)
			}
		})
	}
}
