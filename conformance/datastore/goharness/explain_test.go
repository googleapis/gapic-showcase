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
)

func TestExplainMetricsToView(t *testing.T) {
	if explainMetricsToView(nil) != nil {
		t.Fatal("expected nil for nil ExplainMetrics")
	}
	idx := map[string]any{"kind": "Task"}
	dbg := map[string]any{"docs": 2}
	dur := 5 * time.Millisecond
	view := explainMetricsToView(&ds.ExplainMetrics{
		PlanSummary: &ds.PlanSummary{IndexesUsed: []*map[string]any{&idx}},
		ExecutionStats: &ds.ExecutionStats{
			ResultsReturned:   2,
			ExecutionDuration: &dur,
			ReadOperations:    3,
			DebugStats:        &dbg,
		},
	})
	if len(view.GetPlanSummary().GetIndexesUsed()) != 1 || view.GetExecutionStats().GetReadOperations() != 3 {
		t.Fatalf("unexpected ExplainMetricsView: %+v", view)
	}
}
