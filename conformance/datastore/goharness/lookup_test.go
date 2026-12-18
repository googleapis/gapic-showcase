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
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestLookupUnsupportedFeatures(t *testing.T) {
	srv := NewServer()
	t.Cleanup(srv.Close)

	cr, err := srv.CreateClient(t.Context(), &harnesspb.CreateClientRequest{
		ProjectId: "p1", Endpoint: "127.0.0.1:1", Transport: harnesspb.Transport_TRANSPORT_GRPC,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cr.ClientId == "" {
		t.Fatalf("CreateClient() returned empty ClientId: %+v", cr)
	}

	t.Run("get_unsupported", func(t *testing.T) {
		for _, test := range []struct {
			name string
			req  *harnesspb.GetHarnessRequest
		}{
			{
				name: "property_mask",
				req:  &harnesspb.GetHarnessRequest{ClientId: cr.ClientId, PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}}},
			},
			{
				name: "namespace_override",
				req:  &harnesspb.GetHarnessRequest{ClientId: cr.ClientId, NamespaceId: "ns1"},
			},
			{
				name: "request_options",
				req:  &harnesspb.GetHarnessRequest{ClientId: cr.ClientId, RequestOptions: &harnesspb.RequestOptionsSpec{}},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resp, err := srv.Get(t.Context(), test.req)
				if err != nil {
					t.Fatal(err)
				}
				if got := resp.GetError().GetKind(); got != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
					t.Errorf("Get() error kind = %v, want FEATURE_NOT_IMPLEMENTED (resp=%+v)", got, resp)
				}
			})
		}
	})

	t.Run("get_multi_unsupported", func(t *testing.T) {
		for _, test := range []struct {
			name string
			req  *harnesspb.GetMultiHarnessRequest
		}{
			{
				name: "property_mask",
				req:  &harnesspb.GetMultiHarnessRequest{ClientId: cr.ClientId, PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}}},
			},
			{
				name: "namespace_override",
				req:  &harnesspb.GetMultiHarnessRequest{ClientId: cr.ClientId, NamespaceId: "ns1"},
			},
			{
				name: "request_options",
				req:  &harnesspb.GetMultiHarnessRequest{ClientId: cr.ClientId, RequestOptions: &harnesspb.RequestOptionsSpec{}},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resp, err := srv.GetMulti(t.Context(), test.req)
				if err != nil {
					t.Fatal(err)
				}
				if got := resp.GetError().GetKind(); got != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
					t.Errorf("GetMulti() error kind = %v, want FEATURE_NOT_IMPLEMENTED (resp=%+v)", got, resp)
				}
			})
		}
	})
}
