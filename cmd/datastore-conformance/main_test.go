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

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ds "github.com/googleapis/gapic-showcase/conformance/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/goharness"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
)

var goSkipPatterns = []string{
	"HeaderKeyClientIndependenceAndEquality",
	"KeyDecodedOutputsCarryFullPartition",
	"LookupEmptyPartitionIdCanonicalization",
	"LookupExposesEntityMetadata",
	"LookupFullFidelityReadTimeAndMissingVersion",
	"MutationDeletePreservesBatch",
	"MutationExposesMutationResultMetadata",
	"MutationUpsertIncompleteKeyEmitsInsert",
	"MutationWriteResultAndCommitMetadata",
	"QueryAggregationMultiRowAndReadTime",
	"QueryNegativeOffsetPassThrough",
	"QueryProjectionKeylessEntity",
	"QueryResultEntityMetadataAndMoreResults",
	"QueryUnknownOrUnspecifiedMoreResultsError",
	"RetryNoRetryBeginTransactionDeadlineExceeded",
	"TxBeginLaterParallelReadsSerialized",
	"TxPendingMutationTokensForAllWritesAndStaleAttempt",
	"TxReadOnlyLazyZeroReadsNoRpc",
	"TxReadOnlyRejectsWrite",
	"ValueLegacyMeaningPreservedAndClearedOnReplace",
	"ValueOutOfRangeGeoPointPassThrough",
	"ValueUnknownWireTypePreservedOrExplicitError",
}

func TestCLIValidation_Error(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "no_target", args: []string{}},
		{name: "both_addr_and_cmd", args: []string{"--harness-addr", "127.0.0.1:1", "--", "echo"}},
		{name: "invalid_transports", args: []string{"--harness-addr", "127.0.0.1:1", "--transports", "invalid"}},
		{name: "invalid_run_regex", args: []string{"--harness-addr", "127.0.0.1:1", "--run", "["}},
		{name: "invalid_skip_regex", args: []string{"--harness-addr", "127.0.0.1:1", "--skip", "["}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := runCLI(t.Context(), test.args, &out); err == nil {
				t.Errorf("runCLI(%q) = nil, want error", test.args)
			}
		})
	}
}

func TestCLIValidation_Help(t *testing.T) {
	var out bytes.Buffer
	if err := runCLI(t.Context(), []string{"--help"}, &out); err != nil {
		t.Fatalf("runCLI(--help): %v", err)
	}
	for _, token := range []string{"[-- <command> [args...]]", "--harness-addr", "--transports", "--run", "--skip", "--strict", "--timeout", "--verbose", "--json"} {
		if !strings.Contains(out.String(), token) {
			t.Errorf("--help output missing expected token %q:\n%s", token, out.String())
		}
	}
}

func TestCLIDatastoreHarnessAddr(t *testing.T) {
	addr := startGoHarnessGRPC(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	var jsonBuf bytes.Buffer
	args := []string{"--json", "--harness-addr", addr, "--transports=grpc"}
	if len(goSkipPatterns) > 0 {
		args = append(args, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
	}
	if err := runCLI(ctx, args, &jsonBuf); err != nil {
		t.Fatalf("runCLI JSON: %v\noutput:\n%s", err, jsonBuf.String())
	}

	var report ds.SuiteReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON report: %v\nraw:\n%s", err, jsonBuf.String())
	}
	if report.Failed != 0 {
		t.Errorf("report.Failed = %d, want 0", report.Failed)
	}
}

func TestCLIDatastoreHarnessAddr_Verbose(t *testing.T) {
	addr := startGoHarnessGRPC(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	vTextArgs := []string{"--verbose", "--harness-addr", addr, "--transports=grpc"}
	vJSONArgs := []string{"--verbose", "--json", "--harness-addr", addr, "--transports=grpc"}
	if len(goSkipPatterns) > 0 {
		skipArg := "^(" + strings.Join(goSkipPatterns, "|") + ")$"
		vTextArgs = append(vTextArgs, "--skip", skipArg)
		vJSONArgs = append(vJSONArgs, "--skip", skipArg)
	}

	var textBuf bytes.Buffer
	if err := runCLI(ctx, vTextArgs, &textBuf); err != nil {
		t.Errorf("runCLI --verbose text: %v\noutput:\n%s", err, textBuf.String())
	}
	var vJSONBuf bytes.Buffer
	if err := runCLI(ctx, vJSONArgs, &vJSONBuf); err != nil {
		t.Errorf("runCLI --verbose --json: %v\noutput:\n%s", err, vJSONBuf.String())
	}
}

func TestCLIDatastoreHarnessCmd(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "datastore-goharness")
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	buildCmd := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, "./conformance/datastore/goharness/cmd")
	buildCmd.Dir = repoRoot
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build datastore goharness: %v\n%s", err, string(out))
	}

	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()

	var jsonBuf bytes.Buffer
	args := []string{"--json"}
	if len(goSkipPatterns) > 0 {
		args = append(args, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
	}
	args = append(args, "--", binPath)
	if err := runCLI(ctx, args, &jsonBuf); err != nil {
		t.Fatalf("runCLI subprocess command: %v\noutput:\n%s", err, jsonBuf.String())
	}
	var report ds.SuiteReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON report: %v\nraw:\n%s", err, jsonBuf.String())
	}
	if report.Failed != 0 {
		t.Errorf("subprocess report: passed=%d failed=%d skipped=%d, want 0 failed", report.Passed, report.Failed, report.Skipped)
	}
}

func TestCLIDatastoreHarnessCmd_GoRunWrapper(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	var wrapBuf bytes.Buffer
	args := []string{"--json"}
	if len(goSkipPatterns) > 0 {
		args = append(args, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
	}
	args = append(args, "--", "go", "-C", repoRoot, "run", "./conformance/datastore/goharness/cmd")
	if err := runCLI(ctx, args, &wrapBuf); err != nil {
		t.Fatalf("runCLI go run wrapper: %v\noutput:\n%s", err, wrapBuf.String())
	}
	var wrapReport ds.SuiteReport
	if err := json.Unmarshal(wrapBuf.Bytes(), &wrapReport); err != nil {
		t.Fatalf("invalid wrapper JSON report: %v\nraw:\n%s", err, wrapBuf.String())
	}
	if wrapReport.Failed != 0 {
		t.Errorf("wrapper report: %+v, want 0 failed", wrapReport)
	}
}

func startGoHarnessGRPC(t *testing.T) string {
	t.Helper()
	srv := goharness.NewServer()
	t.Cleanup(srv.Close)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	gs := grpc.NewServer()
	harnesspb.RegisterDatastoreHarnessServer(gs, srv)

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = gs.Serve(lis)
	}()
	t.Cleanup(func() {
		gs.Stop()
		_ = lis.Close()
		<-done
	})
	return lis.Addr().String()
}
