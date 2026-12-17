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
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestExplainMetricsRoundTrip(t *testing.T) {
	if ExplainMetricsFromPB(nil) != nil || ExplainMetricsToPB(nil) != nil {
		t.Fatal("nil inputs should yield nil")
	}

	idx, err := structpb.NewStruct(map[string]any{"query_scope": "Collection group"})
	if err != nil {
		t.Fatalf("NewStruct failed: %v", err)
	}
	dbg, err := structpb.NewStruct(map[string]any{"documents_scanned": 5})
	if err != nil {
		t.Fatalf("NewStruct failed: %v", err)
	}
	orig := &pb.ExplainMetrics{
		PlanSummary: &pb.PlanSummary{IndexesUsed: []*structpb.Struct{idx}},
		ExecutionStats: &pb.ExecutionStats{
			ResultsReturned:   3,
			ExecutionDuration: durationpb.New(12 * time.Millisecond),
			ReadOperations:    4,
			DebugStats:        dbg,
		},
	}

	back := ExplainMetricsToPB(ExplainMetricsFromPB(orig))
	if diff := cmp.Diff(orig, back, protocmp.Transform()); diff != "" {
		t.Fatalf("explain metrics round-trip mismatch (-want +got):\n%s", diff)
	}
}
