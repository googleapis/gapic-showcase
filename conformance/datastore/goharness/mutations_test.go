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

func TestPut_UnsupportedNamespace(t *testing.T) {
	srv, clientID := newMutationTestClient(t)

	resp, err := srv.Put(t.Context(), &harnesspb.PutHarnessRequest{ClientId: clientID, NamespaceId: "ns1"})
	if err != nil {
		t.Fatal(err)
	}
	want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
	if got := resp.GetError().GetKind(); got != want {
		t.Errorf("Put() error kind = %v, want %v (resp=%+v)", got, want, resp)
	}
}

func TestInsert_UnsupportedRequestOptions(t *testing.T) {
	srv, clientID := newMutationTestClient(t)

	resp, err := srv.Insert(t.Context(), &harnesspb.InsertHarnessRequest{ClientId: clientID, RequestOptions: &harnesspb.RequestOptionsSpec{}})
	if err != nil {
		t.Fatal(err)
	}
	want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
	if got := resp.GetError().GetKind(); got != want {
		t.Errorf("Insert() error kind = %v, want %v (resp=%+v)", got, want, resp)
	}
}

func TestUpdate_UnsupportedNamespace(t *testing.T) {
	srv, clientID := newMutationTestClient(t)

	resp, err := srv.Update(t.Context(), &harnesspb.UpdateHarnessRequest{ClientId: clientID, NamespaceId: "ns1"})
	if err != nil {
		t.Fatal(err)
	}
	want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
	if got := resp.GetError().GetKind(); got != want {
		t.Errorf("Update() error kind = %v, want %v (resp=%+v)", got, want, resp)
	}
}

func TestDelete_UnsupportedNamespace(t *testing.T) {
	srv, clientID := newMutationTestClient(t)

	resp, err := srv.Delete(t.Context(), &harnesspb.DeleteHarnessRequest{ClientId: clientID, NamespaceId: "ns1"})
	if err != nil {
		t.Fatal(err)
	}
	want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
	if got := resp.GetError().GetKind(); got != want {
		t.Errorf("Delete() error kind = %v, want %v (resp=%+v)", got, want, resp)
	}
}

func TestMutate_UnsupportedRequestOptions(t *testing.T) {
	srv, clientID := newMutationTestClient(t)

	resp, err := srv.Mutate(t.Context(), &harnesspb.MutateHarnessRequest{
		ClientId:       clientID,
		RequestOptions: &harnesspb.RequestOptionsSpec{RequestTags: []string{"t"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
	if got := resp.GetError().GetKind(); got != want {
		t.Errorf("Mutate() error kind = %v, want %v (resp=%+v)", got, want, resp)
	}
}

func newMutationTestClient(t *testing.T) (*Server, string) {
	t.Helper()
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
	return srv, cr.ClientId
}
