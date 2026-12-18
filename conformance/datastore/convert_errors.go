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
	"maps"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// rpcCodePtr returns a pointer to the given RpcCode enum value.
func rpcCodePtr(c harnesspb.RpcCode) *harnesspb.RpcCode {
	return &c
}

// grpcCodeToRpcCode converts a gRPC codes.Code to harnesspb.RpcCode.
func grpcCodeToRpcCode(c codes.Code) harnesspb.RpcCode {
	return harnesspb.RpcCode(c)
}

// rpcCodeToGRPC converts a harnesspb.RpcCode to gRPC codes.Code.
func rpcCodeToGRPC(c harnesspb.RpcCode) codes.Code {
	return codes.Code(c)
}

// extractErrorInfo extracts the first errdetails.ErrorInfo from a gRPC status error.
func extractErrorInfo(err error) *harnesspb.ErrorInfoSpec {
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, d := range st.Details() {
		if ei, ok := d.(*errdetails.ErrorInfo); ok {
			return &harnesspb.ErrorInfoSpec{
				Reason:   ei.Reason,
				Domain:   ei.Domain,
				Metadata: maps.Clone(ei.Metadata),
			}
		}
	}
	return nil
}

// formatClientError formats a ClientError concisely for diagnostics.
func formatClientError(e *harnesspb.ClientError) string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("kind=%s rpc_code=%v http_status=%v msg=%q", e.Kind, e.RpcCode, e.HttpStatus, e.Message)
}
