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
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// RunSuite executes matching scenarios against the configured harness address or command.
func RunSuite(ctx context.Context, cfg SuiteConfig) (*SuiteReport, error) {
	runRe, skipRe, err := validateSuiteConfig(&cfg)
	if err != nil {
		return nil, err
	}
	addr := cfg.HarnessAddr
	var drainStderr func() string
	if cfg.HarnessCmd != "" {
		launchedAddr, stopCmd, drainFn, err := launchHarnessCmd(ctx, cfg.HarnessCmd, cfg.HarnessArgs)
		if err != nil {
			return nil, err
		}
		defer stopCmd()
		addr = launchedAddr
		drainStderr = drainFn
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial harness %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()
	return executeScenarios(ctx, cfg, harnesspb.NewDatastoreHarnessClient(conn), drainStderr, runRe, skipRe), nil
}

func executeScenarios(ctx context.Context, cfg SuiteConfig, client harnesspb.DatastoreHarnessClient, drainStderr func() string, runRe, skipRe *regexp.Regexp) *SuiteReport {
	report := &SuiteReport{}
	for _, tr := range cfg.Transports {
		for _, sc := range AllScenarios() {
			if runRe != nil && !runRe.MatchString(sc.Name) {
				continue
			}
			var outcome ScenarioOutcome
			if skipRe != nil && skipRe.MatchString(sc.Name) {
				outcome = ScenarioOutcome{Scenario: sc.Name, Category: sc.Category, SpecRef: sc.SpecRef, Transport: transportLabel(tr), Status: "SKIP", Reason: "matched --skip filter"}
			} else {
				outcome = runSingleScenario(ctx, cfg, client, drainStderr, tr, sc)
			}
			switch outcome.Status {
			case "PASS":
				report.Passed++
			case "SKIP":
				report.Skipped++
			default:
				report.Failed++
			}
			report.Outcomes = append(report.Outcomes, outcome)
		}
	}
	return report
}

func isSkippedScenarioErr(err error) bool {
	if errors.Is(err, ErrScenarioSkipped) {
		return true
	}
	st, ok := status.FromError(err)
	return ok && st.Code() == codes.Unimplemented
}

func toObservedRPCs(calls []RecordedCall) []ObservedRPC {
	out := make([]ObservedRPC, 0, len(calls))
	for _, c := range calls {
		hdrs := make(map[string][]string, len(c.Metadata))
		maps.Copy(hdrs, c.Metadata)
		item := ObservedRPC{Method: c.Method, Transport: transportLabel(c.Transport), Headers: hdrs}
		if c.ValidationErr != nil {
			item.ValidationErr = c.ValidationErr.Error()
		}
		out = append(out, item)
	}
	return out
}

func runSingleScenario(ctx context.Context, cfg SuiteConfig, client harnesspb.DatastoreHarnessClient, drainStderr func() string, tr harnesspb.Transport, sc Scenario) ScenarioOutcome {
	out := ScenarioOutcome{Scenario: sc.Name, Category: sc.Category, SpecRef: sc.SpecRef, Transport: transportLabel(tr), Status: "PASS"}
	if drainStderr != nil {
		_ = drainStderr()
	}
	sim, err := NewSimServer()
	if err != nil {
		out.Status, out.Reason = "FAIL", fmt.Sprintf("start simulated backend: %v", err)
		return out
	}
	defer func() { _ = sim.Close() }()

	scCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	start := time.Now()
	scErr := sc.Run(scCtx, &ScenarioEnv{Harness: client, Server: sim, Transport: tr})
	if scErr == nil {
		scErr = sim.VerifyAllExpectationsMet()
	}
	out.DurationMS = time.Since(start).Milliseconds()
	if cfg.Verbose {
		out.ObservedRPCs = toObservedRPCs(sim.Calls())
	}
	if scErr != nil {
		out.Reason = scErr.Error()
		if cfg.Verbose && drainStderr != nil {
			out.HarnessStderr = drainStderr()
		}
		if isSkippedScenarioErr(scErr) && !cfg.Strict {
			out.Status = "SKIP"
		} else {
			out.Status = "FAIL"
		}
	}
	return out
}
