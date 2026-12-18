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
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
)

// assertRoutingHeaders verifies x-goog-request-params, google-cloud-resource-prefix,
// and x-goog-api-client on a Datastore RPC according to SPEC.md §4.4.
func assertRoutingHeaders(md metadata.MD, projectID, databaseID string, wantTransport harnesspb.Transport) error {
	if err := assertRequestParamsHeader(md.Get("x-goog-request-params"), projectID, databaseID); err != nil {
		return err
	}
	if err := assertResourcePrefixHeader(md.Get("google-cloud-resource-prefix"), projectID, databaseID); err != nil {
		return err
	}
	return assertAPIClientHeader(md.Get("x-goog-api-client"), wantTransport)
}

func assertRequestParamsHeader(vals []string, projectID, databaseID string) error {
	if len(vals) == 0 {
		return errors.New("missing x-goog-request-params header")
	}
	joined := strings.Join(vals, "&")
	tokens := strings.FieldsFunc(joined, func(r rune) bool {
		return r == '&' || r == ',' || r == ' '
	})
	wantProj := "project_id=" + url.QueryEscape(projectID)
	wantProjAlt := "project_id=" + url.PathEscape(projectID)
	wantDB := "database_id=" + url.QueryEscape(databaseID)
	wantDBAlt := "database_id=" + url.PathEscape(databaseID)
	hasProj, hasDB := false, false
	for _, tok := range tokens {
		if tok == wantProj || tok == wantProjAlt {
			hasProj = true
		}
		if strings.HasPrefix(tok, "database_id=") {
			if databaseID == "" {
				return fmt.Errorf("unexpected database_id param %q in x-goog-request-params for default database", tok)
			}
			if tok != wantDB && tok != wantDBAlt {
				return fmt.Errorf("x-goog-request-params database_id mismatch: got %q, want %q", tok, wantDB)
			}
			hasDB = true
		}
	}
	if !hasProj {
		return fmt.Errorf("x-goog-request-params %v missing %q", vals, wantProj)
	}
	if databaseID != "" && !hasDB {
		return fmt.Errorf("x-goog-request-params %v missing %q", vals, wantDB)
	}
	return nil
}

func assertResourcePrefixHeader(vals []string, projectID, databaseID string) error {
	if len(vals) == 0 {
		return errors.New("missing google-cloud-resource-prefix header")
	}
	projRaw := "projects/" + projectID
	projEsc := "projects/" + url.QueryEscape(projectID)
	projPathEsc := "projects/" + url.PathEscape(projectID)
	accepted := []string{projRaw, projEsc, projPathEsc}
	if databaseID != "" {
		accepted = append(accepted,
			projRaw+"/databases/"+databaseID,
			projEsc+"/databases/"+url.QueryEscape(databaseID),
			projPathEsc+"/databases/"+url.PathEscape(databaseID),
		)
	}
	if slices.ContainsFunc(vals, func(v string) bool {
		return slices.Contains(accepted, v)
	}) {
		return nil
	}
	if databaseID == "" {
		return fmt.Errorf("google-cloud-resource-prefix %v did not match %q", vals, projRaw)
	}
	return fmt.Errorf("google-cloud-resource-prefix %v did not match %q or %q", vals, projRaw+"/databases/"+databaseID, projRaw)
}

func assertAPIClientHeader(vals []string, wantTransport harnesspb.Transport) error {
	if len(vals) == 0 {
		return errors.New("missing x-goog-api-client header")
	}
	tokens := strings.Fields(strings.Join(vals, " "))
	if !slices.ContainsFunc(tokens, func(tok string) bool {
		return strings.HasPrefix(tok, "gccl/") && len(tok) > len("gccl/")
	}) {
		return fmt.Errorf("x-goog-api-client %v missing non-empty gccl/<version> token", vals)
	}
	var transportPrefix string
	switch wantTransport {
	case harnesspb.Transport_TRANSPORT_GRPC:
		transportPrefix = "grpc/"
	case harnesspb.Transport_TRANSPORT_HTTP_JSON:
		transportPrefix = "rest/"
	default:
		return nil
	}
	if !slices.ContainsFunc(tokens, func(tok string) bool {
		return strings.HasPrefix(tok, transportPrefix)
	}) {
		return fmt.Errorf("x-goog-api-client %v missing %s token", vals, transportPrefix)
	}
	return nil
}
