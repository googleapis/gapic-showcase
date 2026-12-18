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
	for _, test := range []struct {
		name       string
		md         metadata.MD
		projectID  string
		databaseID string
		transport  harnesspb.Transport
	}{
		{
			name: "default_database_grpc",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=my-proj",
				"google-cloud-resource-prefix", "projects/my-proj",
				"x-goog-api-client", "gl-go/1.27 gccl/1.28.1 grpc/1.85.0",
			),
			projectID: "my-proj",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "default_database_grpc_without_version_suffix",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.28.1 grpc/",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "named_database_project_prefix_rest",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=db%20one",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 rest/0.9",
			),
			projectID:  "p1",
			databaseID: "db one",
			transport:  harnesspb.Transport_TRANSPORT_HTTP_JSON,
		},
		{
			name: "named_database_path_escaped_prefix_rest",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=db%20one",
				"google-cloud-resource-prefix", "projects/p1/databases/db%20one",
				"x-goog-api-client", "gccl/1.0 rest/0.9",
			),
			projectID:  "p1",
			databaseID: "db one",
			transport:  harnesspb.Transport_TRANSPORT_HTTP_JSON,
		},
		{
			name: "named_database_query_escaped_prefix_rest",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=db+one",
				"google-cloud-resource-prefix", "projects/p1/databases/db+one",
				"x-goog-api-client", "gccl/1.0 rest/0.9",
			),
			projectID:  "p1",
			databaseID: "db one",
			transport:  harnesspb.Transport_TRANSPORT_HTTP_JSON,
		},
		{
			name: "multi_value_request_params_header",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"x-goog-request-params", "database_id=db1",
				"google-cloud-resource-prefix", "projects/p1/databases/db1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID:  "p1",
			databaseID: "db1",
			transport:  harnesspb.Transport_TRANSPORT_GRPC,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := assertRoutingHeaders(test.md, test.projectID, test.databaseID, test.transport); err != nil {
				t.Errorf("assertRoutingHeaders() unexpected error: %v", err)
			}
		})
	}
}

func TestAssertRoutingHeaders_Error(t *testing.T) {
	for _, test := range []struct {
		name       string
		md         metadata.MD
		projectID  string
		databaseID string
		transport  harnesspb.Transport
	}{
		{
			name:      "empty_metadata",
			md:        metadata.MD{},
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_request_params",
			md: metadata.Pairs(
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_project_id",
			md: metadata.Pairs(
				"x-goog-request-params", "database_id=db1",
				"google-cloud-resource-prefix", "projects/p1/databases/db1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID:  "p1",
			databaseID: "db1",
			transport:  harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "default_database_rejects_empty_database_id",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=my-proj&database_id=",
				"google-cloud-resource-prefix", "projects/my-proj",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID: "my-proj",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "named_database_missing_database_id",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID:  "p1",
			databaseID: "db1",
			transport:  harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "named_database_wrong_database_id",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=other",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID:  "p1",
			databaseID: "db1",
			transport:  harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_resource_prefix",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "wrong_resource_prefix_default_db",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1/databases/db1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "wrong_resource_prefix_named_db",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1&database_id=db1",
				"google-cloud-resource-prefix", "projects/p1/databases/other",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID:  "p1",
			databaseID: "db1",
			transport:  harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_api_client",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "empty_gccl_version",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/ grpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_grpc_token",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 rest/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "substring_grpc_not_a_token",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 mygrpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_GRPC,
		},
		{
			name: "missing_rest_token",
			md: metadata.Pairs(
				"x-goog-request-params", "project_id=p1",
				"google-cloud-resource-prefix", "projects/p1",
				"x-goog-api-client", "gccl/1.0 grpc/1.0",
			),
			projectID: "p1",
			transport: harnesspb.Transport_TRANSPORT_HTTP_JSON,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := assertRoutingHeaders(test.md, test.projectID, test.databaseID, test.transport); err == nil {
				t.Errorf("assertRoutingHeaders(%v, %q, %q, %v) = nil, want error", test.md, test.projectID, test.databaseID, test.transport)
			}
		})
	}
}
