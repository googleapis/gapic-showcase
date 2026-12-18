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
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestExplainMetricsFromPB(t *testing.T) {
	t.Run("nil_and_empty", func(t *testing.T) {
		if got := explainMetricsFromPB(nil); got != nil {
			t.Errorf("explainMetricsFromPB(nil) = %v, want nil", got)
		}
		if diff := cmp.Diff(&harnesspb.ExplainMetricsView{}, explainMetricsFromPB(&pb.ExplainMetrics{}), protocmp.Transform()); diff != "" {
			t.Errorf("explainMetricsFromPB(empty) mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("populated", func(t *testing.T) {
		idx, err := structpb.NewStruct(map[string]any{"query_scope": "Collection group"})
		if err != nil {
			t.Fatal(err)
		}
		dbg, err := structpb.NewStruct(map[string]any{"documents_scanned": 5})
		if err != nil {
			t.Fatal(err)
		}
		got := explainMetricsFromPB(&pb.ExplainMetrics{
			PlanSummary: &pb.PlanSummary{IndexesUsed: []*structpb.Struct{idx}},
			ExecutionStats: &pb.ExecutionStats{
				ResultsReturned:   3,
				ExecutionDuration: durationpb.New(12 * time.Millisecond),
				ReadOperations:    4,
				DebugStats:        dbg,
			},
		})
		want := &harnesspb.ExplainMetricsView{
			PlanSummary: &harnesspb.PlanSummaryView{IndexesUsed: []*structpb.Struct{idx}},
			ExecutionStats: &harnesspb.ExecutionStatsView{
				ResultsReturned:   3,
				ExecutionDuration: durationpb.New(12 * time.Millisecond),
				ReadOperations:    4,
				DebugStats:        dbg,
			},
		}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("explainMetricsFromPB() mismatch (-want +got):\n%s", diff)
		}
	})
}

func explainMetricsFromPB(em *pb.ExplainMetrics) *harnesspb.ExplainMetricsView {
	if em == nil {
		return nil
	}
	out := &harnesspb.ExplainMetricsView{}
	if em.PlanSummary != nil {
		out.PlanSummary = &harnesspb.PlanSummaryView{
			IndexesUsed: em.PlanSummary.IndexesUsed,
		}
	}
	if em.ExecutionStats != nil {
		out.ExecutionStats = &harnesspb.ExecutionStatsView{
			ResultsReturned:   em.ExecutionStats.ResultsReturned,
			ExecutionDuration: em.ExecutionStats.ExecutionDuration,
			ReadOperations:    em.ExecutionStats.ReadOperations,
			DebugStats:        em.ExecutionStats.DebugStats,
		}
	}
	return out
}
