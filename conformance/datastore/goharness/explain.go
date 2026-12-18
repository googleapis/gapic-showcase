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
	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func explainMetricsToView(em *ds.ExplainMetrics) *harnesspb.ExplainMetricsView {
	if em == nil {
		return nil
	}
	out := &harnesspb.ExplainMetricsView{}
	if em.PlanSummary != nil {
		indexes := make([]*structpb.Struct, 0, len(em.PlanSummary.IndexesUsed))
		for _, m := range em.PlanSummary.IndexesUsed {
			if m == nil {
				continue
			}
			if st, err := structpb.NewStruct(*m); err == nil {
				indexes = append(indexes, st)
			}
		}
		out.PlanSummary = &harnesspb.PlanSummaryView{IndexesUsed: indexes}
	}
	if em.ExecutionStats != nil {
		es := &harnesspb.ExecutionStatsView{
			ResultsReturned: em.ExecutionStats.ResultsReturned,
			ReadOperations:  em.ExecutionStats.ReadOperations,
		}
		if em.ExecutionStats.ExecutionDuration != nil {
			es.ExecutionDuration = durationpb.New(*em.ExecutionStats.ExecutionDuration)
		}
		if em.ExecutionStats.DebugStats != nil {
			if st, err := structpb.NewStruct(*em.ExecutionStats.DebugStats); err == nil {
				es.DebugStats = st
			}
		}
		out.ExecutionStats = es
	}
	return out
}
