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
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
)

func TestAssertRoutingHeaders(t *testing.T) {
	t.Run("default_database_valid", func(t *testing.T) {
		// Default database accepts projects/<p> and forbids database_id in request-params.
		mdDefault := metadata.Pairs(
			"x-goog-request-params", "project_id=my-proj",
			"google-cloud-resource-prefix", "projects/my-proj",
			"x-goog-api-client", "gl-go/1.27 gccl/1.28.1 grpc/1.85.0",
		)
		if err := assertRoutingHeaders(mdDefault, "my-proj", "", harnesspb.Transport_TRANSPORT_GRPC); err != nil {
			t.Errorf("valid default-db gRPC headers rejected: %v", err)
		}
	})

	t.Run("default_database_rejects_empty_db_param", func(t *testing.T) {
		// Default database rejects database_id= even if empty.
		mdWithDB := metadata.Pairs(
			"x-goog-request-params", "project_id=my-proj&database_id=",
			"google-cloud-resource-prefix", "projects/my-proj",
			"x-goog-api-client", "gccl/1.0 grpc/1.0",
		)
		if err := assertRoutingHeaders(mdWithDB, "my-proj", "", harnesspb.Transport_TRANSPORT_GRPC); err == nil {
			t.Error("expected rejection of database_id= when databaseID is empty")
		}
	})

	t.Run("named_database_prefixes", func(t *testing.T) {
		// Named database accepts BOTH projects/<p> and projects/<p>/databases/<db> per SPEC.md §4.4.
		for _, prefix := range []string{"projects/p1", "projects/p1/databases/db%20one", "projects/p1/databases/db+one"} {
			mdNamed := metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=db%20one",
				"google-cloud-resource-prefix", prefix,
				"x-goog-api-client", "gccl/1.0 rest/0.9",
			)
			if err := assertRoutingHeaders(mdNamed, "p1", "db one", harnesspb.Transport_TRANSPORT_HTTP_JSON); err != nil {
				t.Errorf("named-db headers with prefix %q rejected: %v", prefix, err)
			}
		}
	})

	t.Run("api_client_version_tokens", func(t *testing.T) {
		// Empty gccl/ version or wrong transport token must fail, whereas empty grpc/ suffix is permitted.
		mdNoGrpcVer := metadata.Pairs(
			"x-goog-request-params", "project_id=p1",
			"google-cloud-resource-prefix", "projects/p1",
			"x-goog-api-client", "gccl/1.28.1 grpc/",
		)
		if err := assertRoutingHeaders(mdNoGrpcVer, "p1", "", harnesspb.Transport_TRANSPORT_GRPC); err != nil {
			t.Errorf("expected grpc/ without version suffix to be accepted: %v", err)
		}
		mdBadClient := metadata.Pairs(
			"x-goog-request-params", "project_id=p1",
			"google-cloud-resource-prefix", "projects/p1",
			"x-goog-api-client", "gccl/ grpc/1.0",
		)
		if err := assertRoutingHeaders(mdBadClient, "p1", "", harnesspb.Transport_TRANSPORT_GRPC); err == nil {
			t.Error("expected rejection of empty gccl/ version")
		}
	})
}
