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

func TestQueryUnsupportedFeatures(t *testing.T) {
	srv := NewServer()
	defer srv.Close()

	ctx := context.Background()
	cr, err := srv.CreateClient(ctx, &harnesspb.CreateClientRequest{
		ProjectId: "p1", Endpoint: "127.0.0.1:1", Transport: harnesspb.Transport_TRANSPORT_GRPC,
	})
	if err != nil || cr.ClientId == "" {
		t.Fatalf("CreateClient failed: %+v err=%v", cr, err)
	}

	qr, err := srv.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
		ClientId:  cr.ClientId,
		QuerySpec: &harnesspb.RunQueryHarnessRequest_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT *"}},
	})
	if err != nil || qr.Error.GetKind() != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		t.Fatalf("expected FEATURE_NOT_IMPLEMENTED for GQL query, got %+v err=%v", qr, err)
	}

	ar, err := srv.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
		ClientId:  cr.ClientId,
		BaseQuery: &harnesspb.RunAggregationQueryHarnessRequest_GqlQuery{GqlQuery: &harnesspb.GqlQuerySpec{QueryString: "SELECT COUNT(*)"}},
	})
	if err != nil || ar.Error.GetKind() != harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED {
		t.Fatalf("expected FEATURE_NOT_IMPLEMENTED for GQL aggregation, got %+v err=%v", ar, err)
	}
}
