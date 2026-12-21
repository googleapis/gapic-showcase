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

func TestRunQuery_UnsupportedOptions(t *testing.T) {
	srv, clientID := newQueryTestClient(t)

	for _, test := range []struct {
		name string
		req  *harnesspb.RunQueryHarnessRequest
	}{
		{name: "property_mask", req: &harnesspb.RunQueryHarnessRequest{ClientId: clientID, PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}}}},
		{name: "request_options", req: &harnesspb.RunQueryHarnessRequest{ClientId: clientID, RequestOptions: &harnesspb.RequestOptionsSpec{}}},
		{name: "check_explain_before_done", req: &harnesspb.RunQueryHarnessRequest{ClientId: clientID, CheckExplainBeforeDone: true}},
		{name: "gql", req: &harnesspb.RunQueryHarnessRequest{ClientId: clientID, QuerySpec: &harnesspb.RunQueryHarnessRequest_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT *"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp, err := srv.RunQuery(t.Context(), test.req)
			if err != nil {
				t.Fatal(err)
			}
			want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
			if got := resp.GetError().GetKind(); got != want {
				t.Errorf("RunQuery() error kind = %v, want %v (resp=%+v)", got, want, resp)
			}
		})
	}
}

func TestRunAggregationQuery_UnsupportedOptions(t *testing.T) {
	srv, clientID := newQueryTestClient(t)

	for _, test := range []struct {
		name string
		req  *harnesspb.RunAggregationQueryHarnessRequest
	}{
		{name: "request_options", req: &harnesspb.RunAggregationQueryHarnessRequest{ClientId: clientID, RequestOptions: &harnesspb.RequestOptionsSpec{}}},
		{name: "gql", req: &harnesspb.RunAggregationQueryHarnessRequest{ClientId: clientID, BaseQuery: &harnesspb.RunAggregationQueryHarnessRequest_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT COUNT(*)"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp, err := srv.RunAggregationQuery(t.Context(), test.req)
			if err != nil {
				t.Fatal(err)
			}
			want := harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED
			if got := resp.GetError().GetKind(); got != want {
				t.Errorf("RunAggregationQuery() error kind = %v, want %v (resp=%+v)", got, want, resp)
			}
		})
	}
}

func newQueryTestClient(t *testing.T) (*Server, string) {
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
