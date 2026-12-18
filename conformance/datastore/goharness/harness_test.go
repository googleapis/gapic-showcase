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
	"errors"
	"testing"
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestHarnessLifecycleAndFeatureChecks(t *testing.T) {
	srv := NewServer()
	t.Cleanup(srv.Close)

	t.Run("unsupported_create_options", func(t *testing.T) {
		for _, test := range []struct {
			name string
			req  *harnesspb.CreateClientRequest
		}{
			{name: "rest", req: &harnesspb.CreateClientRequest{Transport: harnesspb.Transport_TRANSPORT_HTTP_JSON}},
			{name: "namespace", req: &harnesspb.CreateClientRequest{NamespaceId: "ns1"}},
			{name: "policy", req: &harnesspb.CreateClientRequest{Policy: &harnesspb.ClientPolicySpec{}}},
		} {
			t.Run(test.name, func(t *testing.T) {
				resp, err := srv.CreateClient(t.Context(), test.req)
				if err != nil {
					t.Fatal(err)
				}
				if got := resp.GetError().GetKind(); got != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
					t.Errorf("CreateClient() error kind = %v, want FEATURE_NOT_IMPLEMENTED (resp=%+v)", got, resp)
				}
			})
		}
	})

	t.Run("client_lifecycle_and_read_spec", func(t *testing.T) {
		resp, err := srv.CreateClient(t.Context(), &harnesspb.CreateClientRequest{
			ProjectId: "p1", DatabaseId: "db1", Endpoint: "127.0.0.1:1", Transport: harnesspb.Transport_TRANSPORT_GRPC,
		})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetError() != nil || resp.ClientId == "" {
			t.Fatalf("CreateClient() = %+v, want non-empty ClientId without error", resp)
		}

		entry, err := srv.getClient(resp.ClientId)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := clientForReadSpec(t.Context(), entry, &harnesspb.ReadSpec{
			ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL,
		}, true); !errors.Is(err, errFeatureNotImplemented) {
			t.Errorf("clientForReadSpec(eventual point lookup) err = %v, want %v", err, errFeatureNotImplemented)
		}

		c, cleanup, err := clientForReadSpec(t.Context(), entry, &harnesspb.ReadSpec{
			ReadTime: timestamppb.New(time.Now()),
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		if c == nil {
			t.Error("clientForReadSpec(ReadTime) returned nil client")
		}
		cleanup()

		if _, err := srv.CloseClient(t.Context(), &harnesspb.CloseClientRequest{ClientId: resp.ClientId}); err != nil {
			t.Errorf("CloseClient() error = %v", err)
		}
		if _, err := srv.getClient(resp.ClientId); err == nil {
			t.Error("getClient() after CloseClient = nil, want NotFound error")
		}
	})
}
