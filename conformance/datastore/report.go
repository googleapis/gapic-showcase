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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// ObservedRPC captures a summary of one wire RPC observed during a scenario run.
type ObservedRPC struct {
	Method        string              `json:"method"`
	Transport     string              `json:"transport"`
	Headers       map[string][]string `json:"headers,omitempty"`
	ValidationErr string              `json:"validation_err,omitempty"`
}

// ScenarioOutcome represents the result of running a single scenario on a transport.
type ScenarioOutcome struct {
	Scenario      string        `json:"scenario"`
	Category      string        `json:"category"`
	SpecRef       string        `json:"spec_ref"`
	Transport     string        `json:"transport"`
	Status        string        `json:"status"` // PASS, FAIL, SKIP
	DurationMS    int64         `json:"duration_ms"`
	Reason        string        `json:"reason,omitempty"`
	ObservedRPCs  []ObservedRPC `json:"observed_rpcs,omitempty"`
	HarnessStderr string        `json:"harness_stderr,omitempty"`
}

// SuiteReport summarizes all scenario outcomes in a conformance run.
type SuiteReport struct {
	Passed   int               `json:"passed"`
	Failed   int               `json:"failed"`
	Skipped  int               `json:"skipped"`
	Outcomes []ScenarioOutcome `json:"outcomes"`
}

// transportLabel returns a concise lowercase transport identifier for reporting.
func transportLabel(t harnesspb.Transport) string {
	switch t {
	case harnesspb.Transport_TRANSPORT_GRPC:
		return "grpc"
	case harnesspb.Transport_TRANSPORT_HTTP_JSON:
		return "rest"
	default:
		return t.String()
	}
}

// ParseTransports parses a comma-separated list of transport names ("grpc", "rest").
func ParseTransports(raw string) ([]harnesspb.Transport, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("empty transports list")
	}
	var out []harnesspb.Transport
	for part := range strings.SplitSeq(raw, ",") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "grpc":
			out = append(out, harnesspb.Transport_TRANSPORT_GRPC)
		case "rest", "http", "http_json", "http-json":
			out = append(out, harnesspb.Transport_TRANSPORT_HTTP_JSON)
		default:
			return nil, fmt.Errorf("unknown transport %q (supported: grpc, rest)", part)
		}
	}
	return out, nil
}

// FormatReport writes a human-readable or JSON report to w.
func FormatReport(w io.Writer, report *SuiteReport, asJSON bool) error {
	if report == nil {
		return errors.New("nil report")
	}
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	for _, o := range report.Outcomes {
		reason := ""
		if o.Reason != "" {
			reason = " " + o.Reason
		}
		if _, err := fmt.Fprintf(w, "[%-4s] [%s] %-45s (%dms)%s\n", o.Status, o.Transport, o.Scenario, o.DurationMS, reason); err != nil {
			return err
		}
		for i, rpc := range o.ObservedRPCs {
			line := fmt.Sprintf("       rpc[%d] %s (%s)", i, rpc.Method, rpc.Transport)
			if rpc.ValidationErr != "" {
				line += " validation_err=" + rpc.ValidationErr
			}
			if _, err := fmt.Fprintf(w, "%s headers=%v\n", line, rpc.Headers); err != nil {
				return err
			}
		}
		if o.HarnessStderr != "" {
			if _, err := fmt.Fprintf(w, "       harness_stderr: %s\n", strings.TrimSpace(o.HarnessStderr)); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "\nSummary: %d passed, %d failed, %d skipped (total %d)\n",
		report.Passed, report.Failed, report.Skipped, len(report.Outcomes))
	return err
}
