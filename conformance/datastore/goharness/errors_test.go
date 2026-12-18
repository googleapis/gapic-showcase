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

package goharness

import (
	"context"
	"errors"
	"fmt"
	"testing"

	ds "cloud.google.com/go/datastore"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestToClientError(t *testing.T) {
	st, err := status.New(codes.NotFound, "missing").WithDetails(&errdetails.ErrorInfo{
		Reason: "NOT_FOUND",
		Domain: "datastore.googleapis.com",
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("feature_not_implemented_helper", func(t *testing.T) {
		want := &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
			Message: "nope",
		}
		if diff := cmp.Diff(want, featureNotImplemented("nope"), protocmp.Transform()); diff != "" {
			t.Errorf("featureNotImplemented() mismatch (-want +got):\n%s", diff)
		}
	})

	for _, test := range []struct {
		name string
		err  error
		want *harnesspb.ClientError
	}{
		{name: "nil", err: nil, want: nil},
		{
			name: "wrapped_feature_not_implemented",
			err:  fmt.Errorf("wrap: %w", errFeatureNotImplemented),
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
				Message: "wrap: feature not implemented",
			},
		},
		{
			name: "callback_error",
			err:  &callbackError{msg: "boom"},
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_CALLBACK,
				Message: "boom",
			},
		},
		{
			name: "concurrent_transaction",
			err:  ds.ErrConcurrentTransaction,
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode: harnesspb.RpcCode_RPC_CODE_ABORTED.Enum(),
				Message: ds.ErrConcurrentTransaction.Error(),
			},
		},
		{
			name: "grpc_status_with_error_info",
			err:  st.Err(),
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
				RpcCode: harnesspb.RpcCode_RPC_CODE_NOT_FOUND.Enum(),
				Message: "missing",
				ErrorInfo: &harnesspb.ErrorInfoSpec{
					Reason:   "NOT_FOUND",
					Domain:   "datastore.googleapis.com",
					Metadata: map[string]string{},
				},
			},
		},
		{
			name: "deadline_exceeded",
			err:  context.DeadlineExceeded,
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_TIMEOUT,
				Message: context.DeadlineExceeded.Error(),
			},
		},
		{
			name: "internal_state_prefix",
			err:  errors.New("datastore: internal error: server returned the wrong number of entities"),
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE,
				Message: "datastore: internal error: server returned the wrong number of entities",
			},
		},
		{
			name: "multi_error_validation",
			err:  ds.MultiError{nil, ds.ErrInvalidKey},
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION,
				Message: ds.ErrInvalidKey.Error(),
			},
		},
		{
			name: "fallback_unspecified",
			err:  errors.New("other"),
			want: &harnesspb.ClientError{
				Kind:    harnesspb.ErrorKind_ERROR_KIND_UNSPECIFIED,
				Message: "other",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if diff := cmp.Diff(test.want, toClientError(test.err), protocmp.Transform()); diff != "" {
				t.Errorf("toClientError() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
