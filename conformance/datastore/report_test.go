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
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestParseTransports(t *testing.T) {
	for _, test := range []struct {
		name string
		raw  string
		want []harnesspb.Transport
	}{
		{
			name: "grpc_and_rest",
			raw:  "grpc, rest",
			want: []harnesspb.Transport{
				harnesspb.Transport_TRANSPORT_GRPC,
				harnesspb.Transport_TRANSPORT_HTTP_JSON,
			},
		},
		{
			name: "rest_aliases",
			raw:  "HTTP, http_json, http-json",
			want: []harnesspb.Transport{
				harnesspb.Transport_TRANSPORT_HTTP_JSON,
				harnesspb.Transport_TRANSPORT_HTTP_JSON,
				harnesspb.Transport_TRANSPORT_HTTP_JSON,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseTransports(test.raw)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("ParseTransports(%q) mismatch (-want +got):\n%s", test.raw, diff)
			}
		})
	}
}

func TestParseTransports_Error(t *testing.T) {
	for _, test := range []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "whitespace_only", raw: "   "},
		{name: "unknown_transport", raw: "quic"},
		{name: "empty_segment", raw: "grpc, "},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got, err := ParseTransports(test.raw); err == nil {
				t.Errorf("ParseTransports(%q) = %v, want error", test.raw, got)
			}
		})
	}
}

func TestTransportLabel(t *testing.T) {
	for _, test := range []struct {
		name      string
		transport harnesspb.Transport
		want      string
	}{
		{name: "grpc", transport: harnesspb.Transport_TRANSPORT_GRPC, want: "grpc"},
		{name: "http_json", transport: harnesspb.Transport_TRANSPORT_HTTP_JSON, want: "rest"},
		{name: "unspecified", transport: harnesspb.Transport_TRANSPORT_UNSPECIFIED, want: "TRANSPORT_UNSPECIFIED"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := transportLabel(test.transport); got != test.want {
				t.Errorf("transportLabel(%v) = %q, want %q", test.transport, got, test.want)
			}
		})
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

	t.Run("text", func(t *testing.T) {
		var txt bytes.Buffer
		if err := FormatReport(&txt, rep, false); err != nil {
			t.Fatal(err)
		}
		want := `[PASS] [grpc] S1                                            (5ms)
[SKIP] [rest] S2                                            (1ms) unimpl
       rpc[0] Lookup (rest) validation_err=bad header headers=map[x-goog-api-client:[gccl/1.0]]
       harness_stderr: harness warning

Summary: 1 passed, 0 failed, 1 skipped (total 2)
`
		if diff := cmp.Diff(want, txt.String()); diff != "" {
			t.Errorf("FormatReport text mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("json", func(t *testing.T) {
		var js bytes.Buffer
		if err := FormatReport(&js, rep, true); err != nil {
			t.Fatal(err)
		}
		var got SuiteReport
		if err := json.Unmarshal(js.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(rep, &got); diff != "" {
			t.Errorf("FormatReport JSON mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("empty_report", func(t *testing.T) {
		empty := &SuiteReport{}
		var txt bytes.Buffer
		if err := FormatReport(&txt, empty, false); err != nil {
			t.Fatal(err)
		}
		wantTxt := "\nSummary: 0 passed, 0 failed, 0 skipped (total 0)\n"
		if diff := cmp.Diff(wantTxt, txt.String()); diff != "" {
			t.Errorf("FormatReport empty text mismatch (-want +got):\n%s", diff)
		}

		var js bytes.Buffer
		if err := FormatReport(&js, empty, true); err != nil {
			t.Fatal(err)
		}
		var got SuiteReport
		if err := json.Unmarshal(js.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(empty, &got); diff != "" {
			t.Errorf("FormatReport empty JSON mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestFormatReport_Error(t *testing.T) {
	t.Run("nil_report", func(t *testing.T) {
		for _, asJSON := range []bool{false, true} {
			var buf bytes.Buffer
			if err := FormatReport(&buf, nil, asJSON); err == nil {
				t.Errorf("FormatReport(nil, asJSON=%t) = nil, want error", asJSON)
			}
		}
	})

	t.Run("writer_error", func(t *testing.T) {
		wantErr := errors.New("write failed")
		rep := &SuiteReport{
			Outcomes: []ScenarioOutcome{
				{Scenario: "S1", Transport: "grpc", Status: "PASS"},
			},
		}
		for _, asJSON := range []bool{false, true} {
			gotErr := FormatReport(errWriter{err: wantErr}, rep, asJSON)
			if !errors.Is(gotErr, wantErr) {
				t.Errorf("FormatReport(asJSON=%t) err = %v, want %v", asJSON, gotErr, wantErr)
			}
		}
	})
}

type errWriter struct {
	err error
}

func (w errWriter) Write([]byte) (int, error) {
	return 0, w.err
}
