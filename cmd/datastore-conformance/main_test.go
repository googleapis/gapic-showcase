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

func TestCLIValidation(t *testing.T) {
	var out bytes.Buffer
	if err := runCLI(context.Background(), []string{}, &out); err == nil {
		t.Fatal("expected error when neither --harness-addr nor a positional command is passed")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--", "echo"}, &out); err == nil {
		t.Fatal("expected error when both --harness-addr and a positional command are passed")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--transports", "invalid"}, &out); err == nil {
		t.Fatal("expected error on invalid --transports")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--run", "["}, &out); err == nil {
		t.Fatal("expected error on invalid --run regex")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--skip", "["}, &out); err == nil {
		t.Fatal("expected error on invalid --skip regex")
	}

	out.Reset()
	if err := runCLI(context.Background(), []string{"--help"}, &out); err != nil {
		t.Fatalf("--help failed: %v", err)
	}
	for _, token := range []string{"[-- <command> [args...]]", "--harness-addr", "--transports", "--run", "--skip", "--strict", "--timeout", "--verbose", "--json"} {
		if !strings.Contains(out.String(), token) {
			t.Fatalf("--help missing expected token %s:\n%s", token, out.String())
		}
	}
}

func TestCLIDatastoreHarnessAddr(t *testing.T) {
	addr := startGoHarnessGRPC(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var jsonBuf bytes.Buffer
	args := []string{"--json", "--harness-addr", addr, "--transports=grpc"}
	if len(goSkipPatterns) > 0 {
		args = append(args, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
	}
	if err := runCLI(ctx, args, &jsonBuf); err != nil {
		t.Fatalf("runCLI JSON failed: %v\noutput:\n%s", err, jsonBuf.String())
	}

	var report ds.SuiteReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON report: %v\nraw:\n%s", err, jsonBuf.String())
	}
	if report.Failed != 0 {
		t.Fatalf("expected 0 failed, got %d", report.Failed)
	}

	t.Run("verbose", func(t *testing.T) {
		var textBuf bytes.Buffer
		vTextArgs := []string{"--verbose", "--harness-addr", addr, "--transports=grpc"}
		vJsonArgs := []string{"--verbose", "--json", "--harness-addr", addr, "--transports=grpc"}
		if len(goSkipPatterns) > 0 {
			skipArg := "^(" + strings.Join(goSkipPatterns, "|") + ")$"
			vTextArgs = append(vTextArgs, "--skip", skipArg)
			vJsonArgs = append(vJsonArgs, "--skip", skipArg)
		}
		if err := runCLI(ctx, vTextArgs, &textBuf); err != nil {
			t.Fatalf("runCLI --verbose text failed: %v\noutput:\n%s", err, textBuf.String())
		}
		var vJsonBuf bytes.Buffer
		if err := runCLI(ctx, vJsonArgs, &vJsonBuf); err != nil {
			t.Fatalf("runCLI --verbose --json failed: %v\noutput:\n%s", err, vJsonBuf.String())
		}
	})
}

func TestCLIDatastoreHarnessCmd(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "datastore-goharness")
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	buildCmd := exec.Command("go", "build", "-o", binPath, "./conformance/datastore/goharness/cmd")
	buildCmd.Dir = repoRoot
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build datastore goharness failed: %v\n%s", err, string(out))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var jsonBuf bytes.Buffer
	args := []string{"--json"}
	if len(goSkipPatterns) > 0 {
		args = append(args, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
	}
	args = append(args, "--", binPath)
	if err := runCLI(ctx, args, &jsonBuf); err != nil {
		t.Fatalf("runCLI subprocess command failed: %v\noutput:\n%s", err, jsonBuf.String())
	}
	var report ds.SuiteReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON report: %v\nraw:\n%s", err, jsonBuf.String())
	}
	if report.Failed != 0 {
		t.Fatalf("unexpected subprocess report: passed=%d failed=%d skipped=%d", report.Passed, report.Failed, report.Skipped)
	}

	t.Run("go_run_wrapper", func(t *testing.T) {
		wrapCtx, wrapCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer wrapCancel()

		var wrapBuf bytes.Buffer
		wArgs := []string{"--json"}
		if len(goSkipPatterns) > 0 {
			wArgs = append(wArgs, "--skip", "^("+strings.Join(goSkipPatterns, "|")+")$")
		}
		wArgs = append(wArgs, "--", "go", "-C", repoRoot, "run", "./conformance/datastore/goharness/cmd")
		if err := runCLI(wrapCtx, wArgs, &wrapBuf); err != nil {
			t.Fatalf("runCLI go run wrapper failed: %v\noutput:\n%s", err, wrapBuf.String())
		}
		var wrapReport ds.SuiteReport
		if err := json.Unmarshal(wrapBuf.Bytes(), &wrapReport); err != nil {
			t.Fatalf("invalid wrapper JSON report: %v\nraw:\n%s", err, wrapBuf.String())
		}
		if wrapReport.Failed != 0 {
			t.Fatalf("unexpected wrapper report: %+v", wrapReport)
		}
	})
}
