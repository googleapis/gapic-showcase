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

func TestMutationUnsupportedChecks(t *testing.T) {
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

	for _, test := range []struct {
		name string
		call func() (harnesspb.ErrorKind, error)
	}{
		{
			name: "put_namespace",
			call: func() (harnesspb.ErrorKind, error) {
				r, err := srv.Put(t.Context(), &harnesspb.PutHarnessRequest{ClientId: cr.ClientId, NamespaceId: "ns1"})
				return r.GetError().GetKind(), err
			},
		},
		{
			name: "insert_request_options",
			call: func() (harnesspb.ErrorKind, error) {
				r, err := srv.Insert(t.Context(), &harnesspb.InsertHarnessRequest{ClientId: cr.ClientId, RequestOptions: &harnesspb.RequestOptionsSpec{}})
				return r.GetError().GetKind(), err
			},
		},
		{
			name: "update_namespace",
			call: func() (harnesspb.ErrorKind, error) {
				r, err := srv.Update(t.Context(), &harnesspb.UpdateHarnessRequest{ClientId: cr.ClientId, NamespaceId: "ns1"})
				return r.GetError().GetKind(), err
			},
		},
		{
			name: "delete_namespace",
			call: func() (harnesspb.ErrorKind, error) {
				r, err := srv.Delete(t.Context(), &harnesspb.DeleteHarnessRequest{ClientId: cr.ClientId, NamespaceId: "ns1"})
				return r.GetError().GetKind(), err
			},
		},
		{
			name: "mutate_request_options",
			call: func() (harnesspb.ErrorKind, error) {
				r, err := srv.Mutate(t.Context(), &harnesspb.MutateHarnessRequest{
					ClientId:       cr.ClientId,
					RequestOptions: &harnesspb.RequestOptionsSpec{RequestTags: []string{"t"}},
				})
				return r.GetError().GetKind(), err
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			kind, err := test.call()
			if err != nil {
				t.Fatal(err)
			}
			if kind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
				t.Errorf("%s error kind = %v, want FEATURE_NOT_IMPLEMENTED", test.name, kind)
			}
		})
	}
}
