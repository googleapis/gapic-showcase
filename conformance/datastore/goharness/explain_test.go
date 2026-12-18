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

package goharness

import (
	"testing"
	"time"

	ds "cloud.google.com/go/datastore"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestExplainMetricsToView(t *testing.T) {
	t.Run("nil_and_empty", func(t *testing.T) {
		if got := explainMetricsToView(nil); got != nil {
			t.Errorf("explainMetricsToView(nil) = %v, want nil", got)
		}
		if diff := cmp.Diff(&harnesspb.ExplainMetricsView{}, explainMetricsToView(&ds.ExplainMetrics{}), protocmp.Transform()); diff != "" {
			t.Errorf("explainMetricsToView(empty) mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("populated", func(t *testing.T) {
		idx := map[string]any{"kind": "Task"}
		dbg := map[string]any{"docs": 2}
		wantIdx, err := structpb.NewStruct(idx)
		if err != nil {
			t.Fatal(err)
		}
		wantDbg, err := structpb.NewStruct(dbg)
		if err != nil {
			t.Fatal(err)
		}
		got := explainMetricsToView(&ds.ExplainMetrics{
			PlanSummary: &ds.PlanSummary{IndexesUsed: []*map[string]any{&idx}},
			ExecutionStats: &ds.ExecutionStats{
				ResultsReturned:   2,
				ExecutionDuration: new(5 * time.Millisecond),
				ReadOperations:    3,
				DebugStats:        &dbg,
			},
		})
		want := &harnesspb.ExplainMetricsView{
			PlanSummary: &harnesspb.PlanSummaryView{IndexesUsed: []*structpb.Struct{wantIdx}},
			ExecutionStats: &harnesspb.ExecutionStatsView{
				ResultsReturned:   2,
				ExecutionDuration: durationpb.New(5 * time.Millisecond),
				ReadOperations:    3,
				DebugStats:        wantDbg,
			},
		}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("explainMetricsToView() mismatch (-want +got):\n%s", diff)
		}
	})
}
