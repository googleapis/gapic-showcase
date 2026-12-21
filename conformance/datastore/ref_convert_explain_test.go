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

func TestExplainMetricsFromPB_Nil(t *testing.T) {
	if got := explainMetricsFromPB(nil); got != nil {
		t.Errorf("explainMetricsFromPB(nil) = %v, want nil", got)
	}
}

func TestExplainMetricsFromPB_Empty(t *testing.T) {
	got := explainMetricsFromPB(&pb.ExplainMetrics{})
	if diff := cmp.Diff(&harnesspb.ExplainMetricsView{}, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestExplainMetricsFromPB_Populated(t *testing.T) {
	idx := &structpb.Struct{Fields: map[string]*structpb.Value{"query_scope": structpb.NewStringValue("Collection group")}}
	dbg := &structpb.Struct{Fields: map[string]*structpb.Value{"documents_scanned": structpb.NewNumberValue(5)}}
	want := &harnesspb.ExplainMetricsView{
		PlanSummary: &harnesspb.PlanSummaryView{IndexesUsed: []*structpb.Struct{idx}},
		ExecutionStats: &harnesspb.ExecutionStatsView{
			ResultsReturned:   3,
			ExecutionDuration: durationpb.New(12 * time.Millisecond),
			ReadOperations:    4,
			DebugStats:        dbg,
		},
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
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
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
