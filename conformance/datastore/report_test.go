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
	"encoding/json"
	"strings"
	"testing"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestParseTransports(t *testing.T) {
	got, err := ParseTransports("grpc, rest")
	if err != nil {
		t.Fatalf("ParseTransports failed: %v", err)
	}
	if len(got) != 2 || got[0] != harnesspb.Transport_TRANSPORT_GRPC || got[1] != harnesspb.Transport_TRANSPORT_HTTP_JSON {
		t.Fatalf("unexpected transports: %v", got)
	}
	if _, err := ParseTransports(""); err == nil {
		t.Fatal("expected error for empty transports")
	}
	if _, err := ParseTransports("quic"); err == nil {
		t.Fatal("expected error for unknown transport")
	}
	if transportLabel(harnesspb.Transport_TRANSPORT_GRPC) != "grpc" || transportLabel(harnesspb.Transport_TRANSPORT_HTTP_JSON) != "rest" {
		t.Fatal("transportLabel mismatch")
	}
}

func TestFormatReport(t *testing.T) {
	rep := &SuiteReport{
		Passed:  1,
		Skipped: 1,
		Outcomes: []ScenarioOutcome{
			{Scenario: "S1", Category: "headers", SpecRef: "§3.2", Transport: "grpc", Status: "PASS", DurationMS: 5},
			{
				Scenario:   "S2",
				Category:   "headers",
				SpecRef:    "§3.2",
				Transport:  "rest",
				Status:     "SKIP",
				DurationMS: 1,
				Reason:     "unimpl",
				ObservedRPCs: []ObservedRPC{{
					Method:        "Lookup",
					Transport:     "rest",
					Headers:       map[string][]string{"x-goog-api-client": {"gccl/1.0"}},
					ValidationErr: "bad header",
				}},
				HarnessStderr: "harness warning\n",
			},
		},
	}

	var txt bytes.Buffer
	if err := FormatReport(&txt, rep, false); err != nil {
		t.Fatalf("FormatReport text failed: %v", err)
	}
	if !strings.Contains(txt.String(), "Summary: 1 passed, 0 failed, 1 skipped (total 2)") {
		t.Fatalf("unexpected text summary:\n%s", txt.String())
	}
	if !strings.Contains(txt.String(), "rpc[0] Lookup (rest)") || !strings.Contains(txt.String(), "harness_stderr: harness warning") {
		t.Fatalf("expected verbose RPC trace and stderr in text output:\n%s", txt.String())
	}

	var js bytes.Buffer
	if err := FormatReport(&js, rep, true); err != nil {
		t.Fatalf("FormatReport json failed: %v", err)
	}
	var decoded SuiteReport
	if err := json.Unmarshal(js.Bytes(), &decoded); err != nil || decoded.Passed != 1 || decoded.Skipped != 1 {
		t.Fatalf("unexpected JSON output: err=%v decoded=%+v", err, decoded)
	}
	if len(decoded.Outcomes[1].ObservedRPCs) != 1 || decoded.Outcomes[1].HarnessStderr != "harness warning\n" {
		t.Fatalf("expected ObservedRPCs and HarnessStderr in JSON output: %+v", decoded.Outcomes[1])
	}
}
