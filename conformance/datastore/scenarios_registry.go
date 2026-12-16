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

// AllScenarios returns all registered conformance scenarios in deterministic order.
func AllScenarios() []Scenario {
	var all []Scenario
	all = append(all, headerRoutingScenarios()...)
	all = append(all, headerNamespaceScenarios()...)
	all = append(all, headerRequestTagsScenarios()...)
	all = append(all, headerKeyIndependenceScenarios()...)
	all = append(all, keyPathScenarios()...)
	all = append(all, keyAllocScenarios()...)
	all = append(all, keyIncompleteErrorScenarios()...)
	all = append(all, keyResolutionScenarios()...)
	all = append(all, keyDecodedPartitionScenarios()...)
	all = append(all, keyForeignScenarios()...)
	all = append(all, valueCoreScenarios()...)
	all = append(all, valueIndexingScenarios()...)
	all = append(all, valuePassThroughScenarios()...)
	all = append(all, valueLenientScenarios()...)
	all = append(all, lookupSingleScenarios()...)
	all = append(all, lookupFullFidelityScenarios()...)
	all = append(all, lookupBatchScenarios()...)
	all = append(all, lookupDeferredScenarios()...)
	all = append(all, lookupOptionScenarios()...)
	all = append(all, mutationBasicScenarios()...)
	all = append(all, mutationBatchScenarios()...)
	all = append(all, mutationTransformScenarios()...)
	all = append(all, mutationResultScenarios()...)
	all = append(all, mutationConflictScenarios()...)
	all = append(all, mutationPassThroughScenarios()...)
	all = append(all, queryFilterScenarios()...)
	all = append(all, queryKindScenarios()...)
	all = append(all, queryProjectionScenarios()...)
	all = append(all, queryOrderingScenarios()...)
	all = append(all, queryPaginationScenarios()...)
	all = append(all, queryMetadataScenarios()...)
	all = append(all, queryRecoveryScenarios()...)
	all = append(all, queryVectorScenarios()...)
	all = append(all, queryGqlScenarios()...)
	all = append(all, queryAggregationScenarios()...)
	all = append(all, queryAggregationMultiRowScenarios()...)
	all = append(all, queryExplainScenarios()...)
	all = append(all, queryExplainErrorScenarios()...)
	all = append(all, retryRpcScenarios()...)
	all = append(all, retryLayeredScenarios()...)
	all = append(all, txLazyScenarios()...)
	all = append(all, txTokenScenarios()...)
	all = append(all, txRollbackScenarios()...)
	all = append(all, txRetryScenarios()...)
	all = append(all, txReadOnlyScenarios()...)
	all = append(all, txReadOnlyLazyScenarios()...)
	return all
}
