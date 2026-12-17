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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestScenarioBuilderHelpers(t *testing.T) {
	if strKey("T", "n").Path[0].GetName() != "n" || intKey("T", 5).Path[0].GetId() != 5 {
		t.Fatal("strKey/intKey mismatch")
	}
	if incompleteKey("T").Kind != harnesspb.KeyKind_KEY_KIND_INCOMPLETE {
		t.Fatal("incompleteKey mismatch")
	}
	if nsStrKey("ns", "T", "n").PartitionId.NamespaceId != "ns" {
		t.Fatal("nsStrKey mismatch")
	}
	if absStrKey("p", "db", "ns", "T", "n").PartitionId.DatabaseId != "db" || absIntKey("p", "", "", "T", 9).Path[0].GetId() != 9 {
		t.Fatal("abs key helper mismatch")
	}
	if strVal("a").GetStringValue() != "a" || intVal(2).GetIntegerValue() != 2 || !boolVal(true).GetBooleanValue() || dblVal(1.5).GetDoubleValue() != 1.5 || !nullVal().GetIsNull() || keyVal(strKey("T", "k")).GetKeyValue() == nil {
		t.Fatal("value helper mismatch")
	}
	f := andFilter(orFilter(propFilter("a", harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL, intVal(1))))
	if len(f.GetCompositeFilter().Filters) != 1 {
		t.Fatal("filter helper mismatch")
	}
	if resp := noMoreResultsResp(&pb.Entity{}); resp.Batch.MoreResults != pb.QueryResultBatch_NO_MORE_RESULTS {
		t.Fatal("noMoreResultsResp mismatch")
	}
	if *int32Ptr(7) != 7 || *int64Ptr(9) != 9 {
		t.Fatal("ptr helper mismatch")
	}
	if em := samplePlanMetrics(false); em.GetPlanSummary() == nil || em.GetExecutionStats() != nil {
		t.Fatal("samplePlanMetrics(false) mismatch")
	}
	if em := samplePlanMetrics(true); em.GetPlanSummary() == nil || em.GetExecutionStats().GetResultsReturned() != 2 {
		t.Fatal("samplePlanMetrics(true) mismatch")
	}
}
