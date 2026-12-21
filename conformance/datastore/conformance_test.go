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
	"net"
	"strings"
	"testing"
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/goharness"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
)

// knownGoDivergences lists conformance scenarios where cloud.google.com/go/datastore v1.28.1
// is known to diverge from the Cloud Datastore Client Library Specification.
var knownGoDivergences = []string{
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

func TestGoDatastoreHarnessConformance(t *testing.T) {
	srv := goharness.NewServer()
	t.Cleanup(srv.Close)
	addr := startInProcessHarness(t, srv)

	cfg := SuiteConfig{
		HarnessAddr: addr,
		Transports:  []harnesspb.Transport{harnesspb.Transport_TRANSPORT_GRPC},
		Timeout:     15 * time.Second,
	}
	if len(knownGoDivergences) > 0 {
		cfg.SkipPattern = "^(" + strings.Join(knownGoDivergences, "|") + ")$"
	}

	report, err := RunSuite(t.Context(), cfg)
	if err != nil {
		t.Fatalf("RunSuite: %v", err)
	}

	var buf strings.Builder
	_ = FormatReport(&buf, report, false)
	t.Log("\n" + buf.String())

	if report.Failed != 0 {
		t.Errorf("report.Failed = %d, want 0 when skipping known Go divergences", report.Failed)
	}
	if got, want := report.Passed+report.Skipped, len(AllScenarios()); got != want {
		t.Errorf("passed+skipped = %d, want %d", got, want)
	}
}

func TestGoKnownDivergencesDetected(t *testing.T) {
	if len(knownGoDivergences) == 0 {
		t.Skip("no known Go divergences registered yet")
	}
	srv := goharness.NewServer()
	t.Cleanup(srv.Close)
	addr := startInProcessHarness(t, srv)

	report, err := RunSuite(t.Context(), SuiteConfig{
		HarnessAddr: addr,
		Transports:  []harnesspb.Transport{harnesspb.Transport_TRANSPORT_GRPC},
		RunPattern:  "^(" + strings.Join(knownGoDivergences, "|") + ")$",
		Timeout:     15 * time.Second,
	})
	if err != nil {
		t.Fatalf("RunSuite: %v", err)
	}

	var buf strings.Builder
	_ = FormatReport(&buf, report, false)
	t.Log("\n" + buf.String())

	if report.Passed != 0 || report.Skipped != 0 || report.Failed != len(knownGoDivergences) {
		t.Errorf("known divergences: got passed=%d failed=%d skipped=%d, want 0 pass, %d fail, 0 skip",
			report.Passed, report.Failed, report.Skipped, len(knownGoDivergences))
	}
}

func TestReferenceConformanceAllScenarios(t *testing.T) {
	srv := newReferenceHarnessServer()
	t.Cleanup(srv.Close)
	addr := startInProcessHarness(t, srv)

	report, err := RunSuite(t.Context(), SuiteConfig{
		HarnessAddr: addr,
		Transports:  []harnesspb.Transport{harnesspb.Transport_TRANSPORT_GRPC, harnesspb.Transport_TRANSPORT_HTTP_JSON},
		Strict:      true,
		Timeout:     15 * time.Second,
	})
	if err != nil {
		t.Fatalf("RunSuite: %v", err)
	}

	var buf strings.Builder
	_ = FormatReport(&buf, report, false)
	t.Log("\n" + buf.String())

	wantTotal := 2 * len(AllScenarios())
	if report.Failed != 0 || report.Skipped != 0 || report.Passed != wantTotal {
		t.Errorf("reference conformance under --strict: got passed=%d failed=%d skipped=%d, want %d pass, 0 fail, 0 skip",
			report.Passed, report.Failed, report.Skipped, wantTotal)
	}
}

func startInProcessHarness(t *testing.T, srv harnesspb.DatastoreHarnessServer) string {
	t.Helper()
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
