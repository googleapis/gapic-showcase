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
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestLookupUnsupportedFeatures(t *testing.T) {
	srv := NewServer()
	defer srv.Close()

	ctx := context.Background()
	cr, err := srv.CreateClient(ctx, &harnesspb.CreateClientRequest{
		ProjectId: "p1", Endpoint: "127.0.0.1:1", Transport: harnesspb.Transport_TRANSPORT_GRPC,
	})
	if err != nil || cr.ClientId == "" {
		t.Fatalf("CreateClient failed: %+v err=%v", cr, err)
	}

	gr, err := srv.Get(ctx, &harnesspb.GetHarnessRequest{
		ClientId: cr.ClientId, PropertyMask: &harnesspb.PropertyMaskSpec{Paths: []string{"a"}},
	})
	if err != nil || gr.Error.GetKind() != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		t.Fatalf("expected FEATURE_NOT_IMPLEMENTED on Get PropertyMask, got %+v err=%v", gr, err)
	}

	mr, err := srv.GetMulti(ctx, &harnesspb.GetMultiHarnessRequest{
		ClientId: cr.ClientId, NamespaceId: "ns1",
	})
	if err != nil || mr.Error.GetKind() != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		t.Fatalf("expected FEATURE_NOT_IMPLEMENTED on GetMulti NamespaceId, got %+v err=%v", mr, err)
	}
}
