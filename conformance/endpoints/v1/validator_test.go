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

package endpoints

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
)

var expectedFixtureFiles = []string{
	"auth_universe_domain_tests.json",
	"client_universe_domain_tests.json",
	"impersonated_adc_universe_tests.json",
	"impersonated_config_universe_tests.json",
	"auth_endpoint_tests.json",
	"legacy_default_host_tests.json",
	"client_endpoint_tests.json",
	"request_path_join_tests.json",
	"session_uri_tests.json",
}

// validRuleIDs enumerates every normative rule ID referenced by the test suite.
var validRuleIDs = map[string]bool{
	"UD-01": true, "UD-02": true, "UD-03": true, "UD-04": true,
	"UD-05": true, "UD-06": true, "UD-07": true, "UD-08": true,
	"AUTH-01": true, "AUTH-02": true, "AUTH-03": true, "AUTH-04": true,
	"AUTH-05": true, "AUTH-06": true,
	"LEG-01": true, "LEG-02": true, "LEG-03": true,
	"PARSE-01": true, "PARSE-02": true, "PARSE-03": true, "PARSE-04": true,
	"PARSE-05": true, "PARSE-06": true, "PARSE-07": true, "PARSE-08": true,
	"PARSE-09": true,
	"HOST-01":  true, "HOST-02": true, "HOST-03": true, "HOST-04": true,
	"HOST-05": true, "HOST-06": true, "HOST-07": true,
	"RES-01": true, "RES-02": true, "RES-03": true, "RES-04": true,
	"RES-05": true, "RES-06": true, "RES-07": true, "RES-08": true,
	"PATH-01": true, "PATH-02": true, "PATH-03": true, "PATH-04": true,
	"URI-01": true, "URI-02": true, "URI-03": true, "URI-04": true,
	"URI-05": true, "URI-06": true, "URI-07": true,
}

func TestFixturesConformToSchema(t *testing.T) {
	seenIDs := make(map[string]string)
	coveredRules := make(map[string]bool)
	unmarshal := protojson.UnmarshalOptions{DiscardUnknown: false}

	jsonFiles, err := filepath.Glob("*.json")
	if err != nil {
		t.Fatalf("failed to glob fixture files: %v", err)
	}
	if len(jsonFiles) != len(expectedFixtureFiles) {
		t.Fatalf("found %d JSON files (%v), want %d (%v)", len(jsonFiles), jsonFiles, len(expectedFixtureFiles), expectedFixtureFiles)
	}

	for _, file := range expectedFixtureFiles {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("ReadFile(%s): %v", file, err)
			}

			var tf TestFile
			if err := unmarshal.Unmarshal(raw, &tf); err != nil {
				t.Fatalf("protojson.Unmarshal(%s): %v", file, err)
			}

			total := len(tf.AuthUniverseDomainTests) +
				len(tf.ClientUniverseDomainTests) +
				len(tf.ImpersonatedAdcUniverseTests) +
				len(tf.ImpersonatedConfigUniverseTests) +
				len(tf.AuthEndpointTests) +
				len(tf.LegacyDefaultHostTests) +
				len(tf.ClientEndpointTests) +
				len(tf.RequestPathJoinTests) +
				len(tf.SessionUriTests)
			if total == 0 {
				t.Fatalf("%s contains zero test cases", file)
			}

			validateCommon := func(id, desc string, rules []string) {
				t.Helper()
				if id == "" {
					t.Errorf("test in %s has empty id", file)
				} else if prev, dup := seenIDs[id]; dup {
					t.Errorf("duplicate test id %q (in %s and %s)", id, prev, file)
				} else {
					seenIDs[id] = file
				}
				if strings.TrimSpace(desc) == "" {
					t.Errorf("test %q has empty description", id)
				}
				if len(rules) == 0 {
					t.Errorf("test %q has no rule_ids", id)
				}
				for _, r := range rules {
					if !validRuleIDs[r] {
						t.Errorf("test %q references unknown rule_id %q", id, r)
					}
					coveredRules[r] = true
				}
			}

			for _, tc := range tf.AuthUniverseDomainTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.ExpectedUniverseDomain == "" {
					t.Errorf("%s: expected_universe_domain must be non-empty", tc.Id)
				}
			}

			for _, tc := range tf.ClientUniverseDomainTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.AliasUniverseDomain != nil && tc.ConfiguredUniverseDomain == nil {
					t.Errorf("%s: alias_universe_domain requires configured_universe_domain", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *ClientUniverseDomainTest_ExpectedUniverseDomain:
					if exp.ExpectedUniverseDomain == "" {
						t.Errorf("%s: expected_universe_domain must be non-empty", tc.Id)
					}
				case *ClientUniverseDomainTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.ImpersonatedAdcUniverseTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if len(tc.ImpersonationHops) == 0 {
					t.Errorf("%s: impersonation_hops must have at least 1 hop", tc.Id)
				}
				for i, hop := range tc.ImpersonationHops {
					if hop.ImpersonationUrl == "" {
						t.Errorf("%s: impersonation_hops[%d].impersonation_url must be non-empty", tc.Id, i)
					}
				}
				if tc.LeafSource == nil {
					t.Errorf("%s: leaf_source must be set", tc.Id)
				} else if tc.LeafSource.Kind == AdcLeafCredential_KIND_UNSPECIFIED {
					t.Errorf("%s: leaf_source.kind must be specified", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *ImpersonatedAdcUniverseTest_ExpectedUniverse:
					if exp.ExpectedUniverse.GetOuterUniverseDomain() == "" || exp.ExpectedUniverse.GetLeafSourceUniverseDomain() == "" {
						t.Errorf("%s: expected_universe outer and leaf domains must be non-empty", tc.Id)
					}
				case *ImpersonatedAdcUniverseTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.ImpersonatedConfigUniverseTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.Source == nil {
					t.Errorf("%s: source must be set", tc.Id)
				} else if tc.Source.Kind == ProgrammaticSourceCredential_KIND_UNSPECIFIED {
					t.Errorf("%s: source.kind must be specified", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *ImpersonatedConfigUniverseTest_ExpectedUniverse:
					if exp.ExpectedUniverse.GetOuterUniverseDomain() == "" || exp.ExpectedUniverse.GetLeafSourceUniverseDomain() == "" {
						t.Errorf("%s: expected_universe outer and leaf domains must be non-empty", tc.Id)
					}
				case *ImpersonatedConfigUniverseTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.AuthEndpointTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				switch inp := tc.EndpointInput.(type) {
				case *AuthEndpointTest_Template:
					if inp.Template.GetService() != "sts" && inp.Template.GetService() != "iamcredentials" {
						t.Errorf("%s: template.service must be \"sts\" or \"iamcredentials\", got %q", tc.Id, inp.Template.GetService())
					}
					if !strings.HasPrefix(inp.Template.GetPath(), "/") {
						t.Errorf("%s: template.path must start with '/', got %q", tc.Id, inp.Template.GetPath())
					}
					if tc.UniverseDomain == "" {
						t.Errorf("%s: template universe_domain must be non-empty (empty string is governed by UD-02 fallback)", tc.Id)
					}
				case *AuthEndpointTest_Fixed:
					if inp.Fixed.GetRawUrl() == "" {
						t.Errorf("%s: fixed.raw_url must be non-empty", tc.Id)
					}
				default:
					t.Errorf("%s: endpoint_input must be set", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *AuthEndpointTest_ExpectedUrl:
					if exp.ExpectedUrl == "" {
						t.Errorf("%s: expected_url must be non-empty", tc.Id)
					}
				case *AuthEndpointTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.LegacyDefaultHostTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.TransportProfile == TransportProfile_TRANSPORT_PROFILE_UNSPECIFIED {
					t.Errorf("%s: transport_profile must be specified", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *LegacyDefaultHostTest_ExpectedKind:
					if exp.ExpectedKind.GetKind() == nil {
						t.Errorf("%s: expected_kind oneof must be set", tc.Id)
					}
				case *LegacyDefaultHostTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.ClientEndpointTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.TransportProfile == TransportProfile_TRANSPORT_PROFILE_UNSPECIFIED {
					t.Errorf("%s: transport_profile must be specified", tc.Id)
				}
				if tc.DefaultEndpoint == nil {
					t.Errorf("%s: default_endpoint must be set", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *ClientEndpointTest_ExpectedEndpoint:
					ep := exp.ExpectedEndpoint
					if ep.Scheme == "" || ep.Host == "" || ep.UriHost == "" || ep.Port == 0 || ep.Authority == "" || ep.UniverseDomain == "" {
						t.Errorf("%s: expected_endpoint has missing required fields: %+v", tc.Id, ep)
					}
					if ep.RoutingMode == RoutingMode_ROUTING_MODE_UNSPECIFIED {
						t.Errorf("%s: expected_endpoint.routing_mode must be specified", tc.Id)
					}
				case *ClientEndpointTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}

			for _, tc := range tf.RequestPathJoinTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.EndpointOverride == "" {
					t.Errorf("%s: endpoint_override must be set", tc.Id)
				}
				if tc.RequestPath == nil {
					t.Errorf("%s: request_path must be set", tc.Id)
				}
				if tc.ExpectedUrl == "" {
					t.Errorf("%s: expected_url must be non-empty", tc.Id)
				}
			}

			for _, tc := range tf.SessionUriTests {
				validateCommon(tc.Id, tc.Description, tc.RuleIds)
				if tc.DefaultEndpoint == nil {
					t.Errorf("%s: default_endpoint must be set", tc.Id)
				}
				if tc.UniverseDomain == "" {
					t.Errorf("%s: universe_domain must be set", tc.Id)
				}
				if tc.SessionUri == "" {
					t.Errorf("%s: session_uri must be set", tc.Id)
				}
				switch exp := tc.Expected.(type) {
				case *SessionUriTest_ExpectedRequest:
					req := exp.ExpectedRequest
					if req.Scheme == "" || req.DialHost == "" || req.DialPort == 0 || req.HostHeader == "" {
						t.Errorf("%s: expected_request has missing required fields: %+v", tc.Id, req)
					}
				case *SessionUriTest_ExpectedError:
					if exp.ExpectedError == ErrorCode_ERROR_CODE_UNSPECIFIED {
						t.Errorf("%s: expected_error must not be UNSPECIFIED", tc.Id)
					}
				default:
					t.Errorf("%s: expected outcome must be set", tc.Id)
				}
			}
		})
	}

	for ruleID := range validRuleIDs {
		if !coveredRules[ruleID] {
			t.Errorf("normative rule %q has zero conformance test coverage", ruleID)
		}
	}
}
