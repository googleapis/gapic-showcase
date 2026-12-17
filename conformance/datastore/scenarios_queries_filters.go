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
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func queryFilterScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryPropertyFiltersAllOps",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				arrVal := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_ArrayValue{
					ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{strVal("a"), strVal("b")}},
				}}
				cases := []struct {
					harnessOp harnesspb.PropertyFilterOp
					wireOp    pb.PropertyFilter_Operator
					val       *harnesspb.ValueSpec
				}{
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN, pb.PropertyFilter_LESS_THAN, intVal(1)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN_OR_EQUAL, pb.PropertyFilter_LESS_THAN_OR_EQUAL, intVal(2)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN, pb.PropertyFilter_GREATER_THAN, intVal(3)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN_OR_EQUAL, pb.PropertyFilter_GREATER_THAN_OR_EQUAL, intVal(4)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL, pb.PropertyFilter_EQUAL, intVal(5)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_EQUAL, pb.PropertyFilter_NOT_EQUAL, intVal(6)},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_IN, pb.PropertyFilter_IN, arrVal},
					{harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_NOT_IN, pb.PropertyFilter_NOT_IN, arrVal},
				}

				for _, tc := range cases {
					wantOp := tc.wireOp
					env.Server.Expect(Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							pf := req.(*pb.RunQueryRequest).GetQuery().GetFilter().GetPropertyFilter()
							if pf == nil || pf.Property.GetName() != "score" || pf.Op != wantOp {
								return fmt.Errorf("expected PropertyFilter op %v, got %+v", wantOp, req.(*pb.RunQueryRequest).GetQuery().GetFilter())
							}
							return nil
						},
						Resp: noMoreResultsResp(),
					})

					qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
						ClientId: cid,
						QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
							StructuredQuery: &harnesspb.StructuredQuerySpec{
								Kind:   "Task",
								Filter: propFilter("score", tc.harnessOp, tc.val),
							},
						},
					})
					if err != nil {
						return err
					}
					if err := CheckNoError(qr.Error, fmt.Sprintf("RunQuery(%v)", tc.harnessOp)); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			Name:     "QueryNestedCompositeAndOrFilters",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				filter := andFilter(
					orFilter(
						propFilter("tag", harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL, strVal("a")),
						propFilter("tag", harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_EQUAL, strVal("b")),
					),
					andFilter(
						propFilter("n", harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_GREATER_THAN, intVal(0)),
						propFilter("n", harnesspb.PropertyFilterOp_PROPERTY_FILTER_OP_LESS_THAN, intVal(10)),
					),
				)

				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						top := req.(*pb.RunQueryRequest).GetQuery().GetFilter().GetCompositeFilter()
						if top == nil || top.Op != pb.CompositeFilter_AND || len(top.Filters) != 2 {
							return fmt.Errorf("expected top AND with 2 children, got %+v", top)
						}
						c0 := top.Filters[0].GetCompositeFilter()
						c1 := top.Filters[1].GetCompositeFilter()
						if c0 == nil || c0.Op != pb.CompositeFilter_OR || len(c0.Filters) != 2 ||
							c1 == nil || c1.Op != pb.CompositeFilter_AND || len(c1.Filters) != 2 {
							return fmt.Errorf("expected nested OR and AND children, got %+v", top)
						}
						return nil
					},
					Resp: noMoreResultsResp(),
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Filter: filter},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr.Error, "RunQuery")
			},
		},
	}
}
