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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func queryKindScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryAncestorAndKindless",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				anc := strKey("Parent", "root")
				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if len(q.Kind) != 1 || q.Kind[0].Name != "Child" {
								return fmt.Errorf("expected Kind Child, got %+v", q.Kind)
							}
							pf := q.GetFilter().GetPropertyFilter()
							if pf == nil || pf.Op != pb.PropertyFilter_HAS_ANCESTOR || pf.Property.GetName() != "__key__" {
								return fmt.Errorf("expected __key__ HAS_ANCESTOR filter, got %+v", q.GetFilter())
							}
							return AssertWireKeyMatches(pf.Value.GetKeyValue(), anc, "p1", "")
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if len(q.Kind) != 0 {
								return fmt.Errorf("expected kindless query, got %+v", q.Kind)
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					},
				)

				qr1, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Child", AncestorKey: anc},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr1.Error, "RunQuery(ancestor)"); err != nil {
					return err
				}

				qr2, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{AncestorKey: anc},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr2.Error, "RunQuery(kindless)")
			},
		},
		{
			Name:     "QueryMultiKindListPassThrough",
			Category: "queries",
			SpecRef:  "Spec §2.5, §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						ks := req.(*pb.RunQueryRequest).GetQuery().GetKind()
						if len(ks) != 2 || ks[0].Name != "Task" || ks[1].Name != "Reminder" {
							return fmt.Errorf("expected kinds [Task, Reminder], got %+v", ks)
						}
						return nil
					},
					Err: status.Error(codes.InvalidArgument, "multiple kinds not supported"),
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kinds: []string{"Task", "Reminder"}},
					},
				})
				if err != nil {
					return err
				}
				return AssertClientError(qr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT)
			},
		},
	}
}
