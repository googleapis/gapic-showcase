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
	"errors"
	"fmt"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func validateTransactionStepsSupport(entry *clientEntry, steps []*harnesspb.TransactionStep) error {
	for _, step := range steps {
		switch st := step.Step.(type) {
		case *harnesspb.TransactionStep_Get:
			if ce := checkLookupUnsupported("Transaction.Get", st.Get.PropertyMask, st.Get.NamespaceId, nil); ce != nil {
				return fmt.Errorf("%w: %s", errFeatureNotImplemented, ce.Message)
			}
		case *harnesspb.TransactionStep_GetMulti:
			if ce := checkLookupUnsupported("Transaction.GetMulti", st.GetMulti.PropertyMask, st.GetMulti.NamespaceId, nil); ce != nil {
				return fmt.Errorf("%w: %s", errFeatureNotImplemented, ce.Message)
			}
		case *harnesspb.TransactionStep_RunQuery:
			sq := st.RunQuery.GetStructuredQuery()
			if st.RunQuery.PropertyMask != nil || st.RunQuery.GetGqlQuery() != nil || sq.GetFindNearest() != nil || len(sq.GetKinds()) > 1 {
				return fmt.Errorf("%w: unsupported RunQuery option in transaction", errFeatureNotImplemented)
			}
		case *harnesspb.TransactionStep_RunAggregationQuery:
			if st.RunAggregationQuery.GetGqlQuery() != nil || len(st.RunAggregationQuery.GetStructuredQuery().GetKinds()) > 1 {
				return fmt.Errorf("%w: unsupported aggregation query option in transaction", errFeatureNotImplemented)
			}
			for _, a := range st.RunAggregationQuery.Aggregations {
				if a.UpTo != nil {
					return fmt.Errorf("%w: Count UpTo not supported in Go client", errFeatureNotImplemented)
				}
			}
		case *harnesspb.TransactionStep_Mutate:
			if _, err := mutationsFromSpec(entry, st.Mutate.Mutations); errors.Is(err, errFeatureNotImplemented) {
				return err
			}
		}
	}
	return nil
}

func applyTxMutations(entry *clientEntry, tx *ds.Transaction, step *harnesspb.TxMutateStep, pendingKeys map[string]*ds.PendingKey) (*ds.PendingKey, error) {
	var firstCaptured *ds.PendingKey
	recordToken := func(i int, pk *ds.PendingKey) {
		if pk == nil {
			return
		}
		if step.CaptureStaleAttemptToken && firstCaptured == nil {
			firstCaptured = pk
		}
		if i < len(step.PendingTokenIds) && step.PendingTokenIds[i] != "" {
			pendingKeys[step.PendingTokenIds[i]] = pk
		}
	}

	if !step.UseConvenienceMethods {
		muts, err := mutationsFromSpec(entry, step.Mutations)
		if err != nil {
			return nil, err
		}
		pks, err := tx.Mutate(muts...)
		if err != nil {
			return nil, err
		}
		for i, pk := range pks {
			recordToken(i, pk)
		}
		return firstCaptured, nil
	}

	for i, m := range step.Mutations {
		pk, err := applySingleConvenienceTxMutation(entry, tx, m)
		if err != nil {
			return nil, err
		}
		recordToken(i, pk)
	}
	return firstCaptured, nil
}

func applySingleConvenienceTxMutation(entry *clientEntry, tx *ds.Transaction, m *harnesspb.MutationSpec) (*ds.PendingKey, error) {
	if m.Op == harnesspb.MutationOp_MUTATION_OP_DELETE {
		dk := m.DeleteKey
		if dk == nil && m.Entity != nil {
			dk = m.Entity.Key
		}
		dsKey, err := keyFromSpec(entry, dk, "")
		if err != nil {
			return nil, err
		}
		return nil, tx.Delete(dsKey)
	}
	if m.Op == harnesspb.MutationOp_MUTATION_OP_UPSERT && m.PropertyMask == nil {
		k, d, err := entityToDynamic(entry, m.Entity, "")
		if err != nil {
			return nil, err
		}
		if len(m.Transforms) > 0 {
			trs, terr := transformsFromSpec(entry, m.Transforms)
			if terr != nil {
				return nil, terr
			}
			return tx.PutWithOptions(&ds.PutRequest{Key: k, Entity: d, Transforms: trs})
		}
		return tx.Put(k, d)
	}
	muts, err := mutationsFromSpec(entry, []*harnesspb.MutationSpec{m})
	if err != nil {
		return nil, err
	}
	pks, err := tx.Mutate(muts...)
	if err != nil || len(pks) == 0 {
		return nil, err
	}
	return pks[0], nil
}
