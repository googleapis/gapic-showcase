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
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/google/go-cmp/cmp"
	pb "github.com/googleapis/gapic-showcase/server/genproto"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"
)

type customGRPCStatusError struct {
	st *status.Status
}

func (e *customGRPCStatusError) Error() string {
	return e.st.Message()
}

func (e *customGRPCStatusError) GRPCStatus() *status.Status {
	return e.st
}

func TestErrorStatus(t *testing.T) {
	abortedWithDetails, err := status.New(codes.Aborted, "aborted").WithDetails(&errdetails.ErrorInfo{
		Reason: "EXISTING_REASON",
		Domain: "existing.domain",
	})
	if err != nil {
		t.Fatalf("building status with details: %v", err)
	}
	customStatus := status.New(codes.FailedPrecondition, "custom status")

	for _, test := range []struct {
		name        string
		err         error
		wantOK      bool
		wantCode    codes.Code
		wantMessage string
		wantDetails []any
	}{
		{
			name:   "nil_error",
			err:    nil,
			wantOK: true,
		},
		{
			name:        "plain_error",
			err:         errors.New("boom"),
			wantOK:      false,
			wantCode:    codes.Internal,
			wantMessage: nonGRPCErrorMessage,
			wantDetails: []any{&errdetails.ErrorInfo{Reason: "boom", Domain: showcaseErrorDomain}},
		},
		{
			name:        "invalid_utf8_error",
			err:         errors.New("bad\xffutf8"),
			wantOK:      false,
			wantCode:    codes.Internal,
			wantMessage: nonGRPCErrorMessage,
			wantDetails: []any{&errdetails.ErrorInfo{Reason: "bad\uFFFDutf8", Domain: showcaseErrorDomain}},
		},
		{
			name:        "grpc_status_error",
			err:         status.Error(codes.NotFound, "missing"),
			wantOK:      true,
			wantCode:    codes.NotFound,
			wantMessage: "missing",
			wantDetails: []any{},
		},
		{
			name:        "grpc_status_with_details",
			err:         abortedWithDetails.Err(),
			wantOK:      true,
			wantCode:    codes.Aborted,
			wantMessage: "aborted",
			wantDetails: []any{&errdetails.ErrorInfo{Reason: "EXISTING_REASON", Domain: "existing.domain"}},
		},
		{
			name:        "wrapped_grpc_status_error",
			err:         fmt.Errorf("wrapped: %w", status.Error(codes.InvalidArgument, "bad arg")),
			wantOK:      true,
			wantCode:    codes.InvalidArgument,
			wantMessage: "wrapped: rpc error: code = InvalidArgument desc = bad arg",
			wantDetails: []any{},
		},
		{
			name:        "custom_grpc_status_interface",
			err:         &customGRPCStatusError{st: customStatus},
			wantOK:      true,
			wantCode:    codes.FailedPrecondition,
			wantMessage: "custom status",
			wantDetails: []any{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, gotOK := ErrorStatus(test.err)
			if gotOK != test.wantOK {
				t.Errorf("ErrorStatus() ok = %v, want %v", gotOK, test.wantOK)
			}
			if test.err == nil {
				if got != nil {
					t.Errorf("ErrorStatus(nil) = %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("ErrorStatus() = nil, want non-nil status")
			}
			if got.Code() != test.wantCode {
				t.Errorf("Code() = %v, want %v", got.Code(), test.wantCode)
			}
			if got.Message() != test.wantMessage {
				t.Errorf("Message() = %q, want %q", got.Message(), test.wantMessage)
			}
			if diff := cmp.Diff(test.wantDetails, got.Details(), protocmp.Transform()); diff != "" {
				t.Errorf("Details() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestErrorUnaryInterceptor(t *testing.T) {
	grpcErr := status.Error(codes.PermissionDenied, "denied")
	customErr := &customGRPCStatusError{st: status.New(codes.NotFound, "not found")}

	for _, test := range []struct {
		name        string
		handlerErr  error
		wantSameErr bool
		wantCode    codes.Code
		wantMessage string
		wantDetails []any
	}{
		{
			name:        "nil",
			handlerErr:  nil,
			wantSameErr: true,
		},
		{
			name:        "grpc_error_preserved",
			handlerErr:  grpcErr,
			wantSameErr: true,
		},
		{
			name:        "custom_grpc_status_preserved",
			handlerErr:  customErr,
			wantSameErr: true,
		},
		{
			name:        "non_grpc_error_converted",
			handlerErr:  errors.New("internal failure"),
			wantCode:    codes.Internal,
			wantMessage: nonGRPCErrorMessage,
			wantDetails: []any{&errdetails.ErrorInfo{Reason: "internal failure", Domain: showcaseErrorDomain}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotResp, gotErr := ErrorUnaryInterceptor(t.Context(), "req", &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) {
				return "resp", test.handlerErr
			})
			if gotResp != "resp" {
				t.Errorf("response = %v, want %q", gotResp, "resp")
			}
			if test.wantSameErr {
				if !errors.Is(gotErr, test.handlerErr) {
					t.Errorf("err = %v, want %v", gotErr, test.handlerErr)
				}
				return
			}
			assertConvertedError(t, gotErr, test.wantCode, test.wantMessage, test.wantDetails)
		})
	}
}

func TestErrorStreamInterceptor(t *testing.T) {
	grpcErr := status.Error(codes.Unavailable, "try again")

	for _, test := range []struct {
		name        string
		handlerErr  error
		wantSameErr bool
		wantCode    codes.Code
		wantMessage string
		wantDetails []any
	}{
		{
			name:        "nil",
			handlerErr:  nil,
			wantSameErr: true,
		},
		{
			name:        "grpc_error_preserved",
			handlerErr:  grpcErr,
			wantSameErr: true,
		},
		{
			name:        "non_grpc_error_converted",
			handlerErr:  errors.New("stream failure"),
			wantCode:    codes.Internal,
			wantMessage: nonGRPCErrorMessage,
			wantDetails: []any{&errdetails.ErrorInfo{Reason: "stream failure", Domain: showcaseErrorDomain}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := ErrorStreamInterceptor(nil, nil, &grpc.StreamServerInfo{}, func(any, grpc.ServerStream) error {
				return test.handlerErr
			})
			if test.wantSameErr {
				if !errors.Is(gotErr, test.handlerErr) {
					t.Errorf("err = %v, want %v", gotErr, test.handlerErr)
				}
				return
			}
			assertConvertedError(t, gotErr, test.wantCode, test.wantMessage, test.wantDetails)
		})
	}
}

func TestErrorInterceptors_GRPCWire(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(ErrorUnaryInterceptor),
		grpc.ChainStreamInterceptor(ErrorStreamInterceptor),
	)
	pb.RegisterEchoServer(srv, &stubEchoErrorServer{})
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := pb.NewEchoClient(conn)

	_, gotUnaryErr := client.Echo(t.Context(), &pb.EchoRequest{})
	assertConvertedError(t, gotUnaryErr, codes.Internal, nonGRPCErrorMessage, []any{
		&errdetails.ErrorInfo{Reason: "unary boom", Domain: showcaseErrorDomain},
	})

	stream, err := client.Expand(t.Context(), &pb.ExpandRequest{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	_, gotStreamErr := stream.Recv()
	assertConvertedError(t, gotStreamErr, codes.Internal, nonGRPCErrorMessage, []any{
		&errdetails.ErrorInfo{Reason: "stream boom", Domain: showcaseErrorDomain},
	})
}

type stubEchoErrorServer struct {
	pb.UnimplementedEchoServer
}

func (s *stubEchoErrorServer) Echo(context.Context, *pb.EchoRequest) (*pb.EchoResponse, error) {
	return nil, errors.New("unary boom")
}

func (s *stubEchoErrorServer) Expand(*pb.ExpandRequest, pb.Echo_ExpandServer) error {
	return errors.New("stream boom")
}

func assertConvertedError(t *testing.T, gotErr error, wantCode codes.Code, wantMessage string, wantDetails []any) {
	t.Helper()
	st, ok := status.FromError(gotErr)
	if !ok {
		t.Fatalf("status.FromError(%v) ok = false, want true", gotErr)
	}
	if st.Code() != wantCode {
		t.Errorf("Code() = %v, want %v", st.Code(), wantCode)
	}
	if st.Message() != wantMessage {
		t.Errorf("Message() = %q, want %q", st.Message(), wantMessage)
	}
	if diff := cmp.Diff(wantDetails, st.Details(), protocmp.Transform()); diff != "" {
		t.Errorf("Details() mismatch (-want +got):\n%s", diff)
	}
}
