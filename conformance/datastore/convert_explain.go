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
	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// ExplainMetricsFromPB converts a wire ExplainMetrics into harnesspb.ExplainMetricsView.
func ExplainMetricsFromPB(em *pb.ExplainMetrics) *harnesspb.ExplainMetricsView {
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

// ExplainMetricsToPB converts harnesspb.ExplainMetricsView into a wire ExplainMetrics.
func ExplainMetricsToPB(em *harnesspb.ExplainMetricsView) *pb.ExplainMetrics {
	if em == nil {
		return nil
	}
	out := &pb.ExplainMetrics{}
	if em.PlanSummary != nil {
		out.PlanSummary = &pb.PlanSummary{IndexesUsed: em.PlanSummary.IndexesUsed}
	}
	if em.ExecutionStats != nil {
		out.ExecutionStats = &pb.ExecutionStats{
			ResultsReturned:   em.ExecutionStats.ResultsReturned,
			ExecutionDuration: em.ExecutionStats.ExecutionDuration,
			ReadOperations:    em.ExecutionStats.ReadOperations,
			DebugStats:        em.ExecutionStats.DebugStats,
		}
	}
	return out
}
