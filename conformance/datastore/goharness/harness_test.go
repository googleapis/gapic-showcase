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
	"testing"
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestHarnessLifecycleAndFeatureChecks(t *testing.T) {
	srv := NewServer()
	defer srv.Close()

	ctx := context.Background()
	for _, tc := range []struct {
		name string
		req  *harnesspb.CreateClientRequest
	}{
		{"rest", &harnesspb.CreateClientRequest{Transport: harnesspb.Transport_TRANSPORT_HTTP_JSON}},
		{"namespace", &harnesspb.CreateClientRequest{NamespaceId: "ns1"}},
		{"policy", &harnesspb.CreateClientRequest{Policy: &harnesspb.ClientPolicySpec{}}},
	} {
		resp, err := srv.CreateClient(ctx, tc.req)
		if err != nil || resp.Error == nil || resp.Error.Kind != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
			t.Fatalf("%s: expected FEATURE_NOT_IMPLEMENTED, got resp=%+v err=%v", tc.name, resp, err)
		}
	}

	resp, err := srv.CreateClient(ctx, &harnesspb.CreateClientRequest{
		ProjectId: "p1", DatabaseId: "db1", Endpoint: "127.0.0.1:1", Transport: harnesspb.Transport_TRANSPORT_GRPC,
	})
	if err != nil || resp.Error != nil || resp.ClientId == "" {
		t.Fatalf("CreateClient failed: resp=%+v err=%v", resp, err)
	}
	entry, err := srv.getClient(resp.ClientId)
	if err != nil {
		t.Fatalf("getClient failed: %v", err)
	}
	if _, _, err := clientForReadSpec(ctx, entry, &harnesspb.ReadSpec{
		ReadConsistency: harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL,
	}, true); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for eventual point lookup, got %v", err)
	}
	c, cleanup, err := clientForReadSpec(ctx, entry, &harnesspb.ReadSpec{
		ReadTime: timestamppb.New(time.Now()),
	}, false)
	if err != nil || c == nil {
		t.Fatalf("clientForReadSpec(ReadTime) failed: %v", err)
	}
	cleanup()

	if _, err := srv.CloseClient(ctx, &harnesspb.CloseClientRequest{ClientId: resp.ClientId}); err != nil {
		t.Fatalf("CloseClient failed: %v", err)
	}
	if _, err := srv.getClient(resp.ClientId); err == nil {
		t.Fatal("expected NotFound after CloseClient")
	}
}
