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
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSimServerREST(t *testing.T) {
	srv, err := NewSimServer()
	if err != nil {
		t.Fatalf("NewSimServer failed: %v", err)
	}
	defer func() { _ = srv.Close() }()

	srv.Expect(
		Expectation{Method: "Lookup", Resp: &pb.LookupResponse{}},
		Expectation{Method: "Commit", Err: status.Error(codes.Aborted, "conflict")},
	)

	baseURL := "http://" + srv.AddrFor(harnesspb.Transport_TRANSPORT_HTTP_JSON)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/projects/proj%2D1%3Alookup", bytes.NewBufferString(`{"databaseId":"db1"}`))
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}
	req.Header.Set("X-Goog-Api-Client", "gccl/1.0 rest/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("HTTP POST lookup failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got HTTP status %d, want 200", resp.StatusCode)
	}

	commitResp, err := http.Post(baseURL+"/v1/projects/proj-1:commit", "application/json", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatalf("HTTP POST commit failed: %v", err)
	}
	defer func() { _ = commitResp.Body.Close() }()
	if commitResp.StatusCode != http.StatusConflict {
		t.Fatalf("got HTTP status %d for ABORTED, want 409", commitResp.StatusCode)
	}

	calls := srv.Calls()
	if len(calls) != 2 || calls[0].Transport != harnesspb.Transport_TRANSPORT_HTTP_JSON {
		t.Fatalf("unexpected calls: %+v", calls)
	}
	if calls[0].Req.(*pb.LookupRequest).ProjectId != "proj-1" {
		t.Fatalf("expected backfilled project_id 'proj-1', got %q", calls[0].Req.(*pb.LookupRequest).ProjectId)
	}
	if got := calls[0].Metadata.Get("x-goog-api-client"); len(got) != 1 || got[0] != "gccl/1.0 rest/1.0" {
		t.Fatalf("unexpected headers: %v", calls[0].Metadata)
	}
	// Reject unknown fields in request JSON.
	badResp, err := http.Post(baseURL+"/v1/projects/p1:lookup", "application/json", bytes.NewBufferString(`{"unknownField":1}`))
	if err != nil {
		t.Fatalf("HTTP POST unknownField failed: %v", err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("got HTTP status %d for unknown field, want 400", badResp.StatusCode)
	}
}

func TestSimServerRESTH2C(t *testing.T) {
	srv, err := NewSimServer()
	if err != nil {
		t.Fatalf("NewSimServer failed: %v", err)
	}
	defer func() { _ = srv.Close() }()

	srv.Expect(Expectation{Method: "Lookup", Resp: &pb.LookupResponse{}})

	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	client := &http.Client{Transport: &http.Transport{Protocols: &protocols}}
	defer client.CloseIdleConnections()

	resp, err := client.Post("http://"+srv.HTTPAddr()+"/v1/projects/p-h2c:lookup", "application/json", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatalf("h2c POST lookup failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.ProtoMajor != 2 {
		t.Fatalf("expected HTTP/2 h2c response, got HTTP/%d.%d", resp.ProtoMajor, resp.ProtoMinor)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", resp.StatusCode)
	}
	if err := srv.VerifyAllExpectationsMet(); err != nil {
		t.Fatalf("VerifyAllExpectationsMet failed: %v", err)
	}
}
