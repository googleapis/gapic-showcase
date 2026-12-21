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
	"bytes"
	"net/http"
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSimServerREST_LookupAndCommit(t *testing.T) {
	srv, err := newSimServer()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.close() })

	srv.expect(
		expectation{method: "Lookup", resp: &pb.LookupResponse{}},
		expectation{method: "Commit", err: status.Error(codes.Aborted, "conflict")},
	)
	baseURL := "http://" + srv.addrFor(harnesspb.Transport_TRANSPORT_HTTP_JSON)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, baseURL+"/v1/projects/proj%2D1%3Alookup", bytes.NewBufferString(`{"databaseId":"db1"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Goog-Api-Client", "gccl/1.0 rest/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Lookup HTTP status = %d, want 200", resp.StatusCode)
	}

	commitReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, baseURL+"/v1/projects/proj-1:commit", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	commitReq.Header.Set("Content-Type", "application/json")
	commitResp, err := http.DefaultClient.Do(commitReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = commitResp.Body.Close()
	if commitResp.StatusCode != http.StatusConflict {
		t.Errorf("ABORTED HTTP status = %d, want 409", commitResp.StatusCode)
	}

	calls := srv.recordedCalls()
	if len(calls) != 2 {
		t.Fatalf("len(calls) = %d, want 2", len(calls))
	}
	if calls[0].transport != harnesspb.Transport_TRANSPORT_HTTP_JSON {
		t.Errorf("calls[0].transport = %v, want TRANSPORT_HTTP_JSON", calls[0].transport)
	}
	if got := calls[0].req.(*pb.LookupRequest).ProjectId; got != "proj-1" {
		t.Errorf("backfilled project_id = %q, want %q", got, "proj-1")
	}
	if diff := cmp.Diff([]string{"gccl/1.0 rest/1.0"}, calls[0].metadata.Get("x-goog-api-client")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestSimServerREST_RejectsUnknownField(t *testing.T) {
	srv, err := newSimServer()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.close() })

	baseURL := "http://" + srv.addrFor(harnesspb.Transport_TRANSPORT_HTTP_JSON)
	badReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, baseURL+"/v1/projects/p1:lookup", bytes.NewBufferString(`{"unknownField":1}`))
	if err != nil {
		t.Fatal(err)
	}
	badReq.Header.Set("Content-Type", "application/json")
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown field HTTP status = %d, want 400", badResp.StatusCode)
	}
}

func TestSimServerRESTH2C(t *testing.T) {
	srv, err := newSimServer()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.close() })

	srv.expect(expectation{method: "Lookup", resp: &pb.LookupResponse{}})

	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	client := &http.Client{Transport: &http.Transport{Protocols: &protocols}}
	t.Cleanup(client.CloseIdleConnections)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+srv.httpAddr()+"/v1/projects/p-h2c:lookup", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.ProtoMajor != 2 {
		t.Errorf("HTTP proto = HTTP/%d.%d, want HTTP/2", resp.ProtoMajor, resp.ProtoMinor)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("HTTP status = %d, want 200", resp.StatusCode)
	}
	if err := srv.verifyAllExpectationsMet(); err != nil {
		t.Errorf("verifyAllExpectationsMet() = %v, want nil", err)
	}
}
