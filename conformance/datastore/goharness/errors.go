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

// Package goharness implements a harnesspb.DatastoreHarnessServer wrapping cloud.google.com/go/datastore.
package goharness

import (
	"context"
	"errors"
	"maps"
	"strings"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errFeatureNotImplemented = errors.New("feature not implemented")

type callbackError struct {
	msg string
}

// Error implements error.
func (e *callbackError) Error() string {
	return e.msg
}

func featureNotImplemented(msg string) *harnesspb.ClientError {
	return &harnesspb.ClientError{
		Kind:    harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
		Message: msg,
	}
}

func toClientError(err error) *harnesspb.ClientError {
	if err == nil {
		return nil
	}
	if me, ok := errors.AsType[ds.MultiError](err); ok {
		for _, sub := range me {
			if sub != nil {
				err = sub
				break
			}
		}
	}
	if errors.Is(err, errFeatureNotImplemented) {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED,
			Message: err.Error(),
		}
	}
	if cbErr, ok := errors.AsType[*callbackError](err); ok {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_CALLBACK,
			Message: cbErr.Error(),
		}
	}
	if errors.Is(err, ds.ErrConcurrentTransaction) {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			RpcCode: harnesspb.RpcCode_RPC_CODE_ABORTED.Enum(),
			Message: err.Error(),
		}
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.OK {
		ce := &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			RpcCode: harnesspb.RpcCode(st.Code()).Enum(),
			Message: st.Message(),
		}
		for _, d := range st.Details() {
			if ei, ok := d.(*errdetails.ErrorInfo); ok {
				ce.ErrorInfo = &harnesspb.ErrorInfoSpec{
					Reason:   ei.Reason,
					Domain:   ei.Domain,
					Metadata: maps.Clone(ei.Metadata),
				}
				break
			}
		}
		return ce
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_TIMEOUT,
			Message: err.Error(),
		}
	}
	if strings.HasPrefix(err.Error(), "datastore: internal error:") {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_CLIENT_STATE,
			Message: err.Error(),
		}
	}
	if errors.Is(err, ds.ErrInvalidKey) ||
		errors.Is(err, ds.ErrInvalidEntityType) ||
		errors.Is(err, ds.ErrDifferentKeyAndDstLength) ||
		errors.Is(err, ds.ErrDifferentKeyAndTransformsLength) ||
		strings.HasPrefix(err.Error(), "datastore:") {
		return &harnesspb.ClientError{
			Kind:    harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION,
			Message: err.Error(),
		}
	}
	return &harnesspb.ClientError{
		Kind:    harnesspb.ErrorKind_ERROR_KIND_UNSPECIFIED,
		Message: err.Error(),
	}
}
