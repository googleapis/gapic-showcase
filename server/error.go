// Copyright 2027 Google LLC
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

package server

import (
	"context"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	nonGRPCErrorMessage = "non-gRPC error"
	showcaseErrorDomain = "showcase server"
)

// ErrorStatus returns the gRPC status for err, wrapping non-gRPC errors as
// codes.Internal with an errdetails.ErrorInfo detail. The boolean reports
// whether err already carried a gRPC status.
func ErrorStatus(err error) (*status.Status, bool) {
	if err == nil {
		return nil, true
	}
	if st, ok := status.FromError(err); ok {
		return st, true
	}
	st := status.New(codes.Internal, nonGRPCErrorMessage)
	detailed, detailErr := st.WithDetails(&errdetails.ErrorInfo{
		Reason: strings.ToValidUTF8(err.Error(), "\uFFFD"),
		Domain: showcaseErrorDomain,
	})
	if detailErr != nil {
		return st, false
	}
	return detailed, false
}

// ErrorUnaryInterceptor converts non-gRPC errors returned by unary handlers
// into standard gRPC Internal status errors with errdetails.ErrorInfo details.
func ErrorUnaryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	return resp, normalizeError(err)
}

// ErrorStreamInterceptor converts non-gRPC errors returned by streaming
// handlers into standard gRPC Internal status errors with errdetails.ErrorInfo details.
func ErrorStreamInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return normalizeError(handler(srv, ss))
}

func normalizeError(err error) error {
	st, ok := ErrorStatus(err)
	if ok {
		return err
	}
	return st.Err()
}
