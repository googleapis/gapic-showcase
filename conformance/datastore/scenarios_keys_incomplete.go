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
	"context"
	"fmt"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func keyIncompleteErrorScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "KeyRejectIncompleteOnLookupUpdateDelete",
			Category: "keys",
			SpecRef:  "Spec §4.2, §7.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				inc := incompleteKey("Task")
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: inc})
				if err != nil {
					return err
				}
				if err := AssertClientError(gr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION); err != nil {
					return err
				}
				ur, err := env.Harness.Update(ctx, &harnesspb.UpdateHarnessRequest{
					ClientId: cid, Entity: &harnesspb.EntitySpec{Key: inc},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(ur.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION); err != nil {
					return err
				}
				dr, err := env.Harness.Delete(ctx, &harnesspb.DeleteHarnessRequest{ClientId: cid, Keys: []*harnesspb.KeySpec{inc}})
				if err != nil {
					return err
				}
				if err := AssertClientError(dr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION); err != nil {
					return err
				}
				if calls := env.Server.Calls(); len(calls) != 0 {
					return fmt.Errorf("expected 0 RPCs for invalid incomplete keys, got %d", len(calls))
				}
				return nil
			},
		},
		{
			Name:     "KeyRejectIncompleteAncestor",
			Category: "keys",
			SpecRef:  "Spec §4.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				badAncestor := &harnesspb.KeySpec{
					Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
					Path: []*harnesspb.PathElementSpec{
						{Kind: "Parent"},
						{Kind: "Child", IdType: &harnesspb.PathElementSpec_Id{Id: 7}},
					},
				}
				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{
					ClientId: cid, Entity: &harnesspb.EntitySpec{Key: badAncestor},
				})
				if err != nil {
					return err
				}
				if err := AssertClientError(pr.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION); err != nil {
					return err
				}
				if calls := env.Server.Calls(); len(calls) != 0 {
					return fmt.Errorf("expected 0 RPCs for incomplete ancestor, got %d", len(calls))
				}
				return nil
			},
		},
	}
}
