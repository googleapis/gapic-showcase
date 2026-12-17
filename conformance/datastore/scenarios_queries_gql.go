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
	"bytes"
	"context"
	"fmt"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func queryGqlScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryGqlWithBindingsAndContinuation",
			Category: "queries",
			SpecRef:  "Spec §9.2, §9.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				curIn := []byte("start-pos")
				ec1 := []byte("gql-ec1")
				k1 := KeyToPB(absStrKey("p1", "", "", "Task", "g1"))
				k2 := KeyToPB(absStrKey("p1", "", "", "Task", "g2"))
				compiled := &pb.Query{Kind: []*pb.KindExpression{{Name: "Task"}}}

				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							gq := req.(*pb.RunQueryRequest).GetGqlQuery()
							if gq == nil || gq.AllowLiterals || len(gq.PositionalBindings) != 1 ||
								!bytes.Equal(gq.PositionalBindings[0].GetCursor(), curIn) ||
								gq.NamedBindings["tag"].GetValue().GetStringValue() != "v1" {
								return fmt.Errorf("unexpected GqlQuery bindings: %+v", gq)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Query: compiled,
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k1}}},
								EndCursor:        ec1,
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							r := req.(*pb.RunQueryRequest)
							if r.GetGqlQuery() != nil || r.GetQuery() == nil || !bytes.Equal(r.GetQuery().StartCursor, ec1) {
								return fmt.Errorf("expected compiled Query with start_cursor=%q, got %+v", ec1, r)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k2}}},
								MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
							},
						},
					},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_GqlQuery{
						GqlQuery: &harnesspb.GqlQuerySpec{
							QueryString:        "SELECT * FROM Task WHERE tag = @tag OFFSET @1",
							AllowLiterals:      false,
							NamedBindings:      map[string]*harnesspb.GqlBindingSpec{"tag": {BindingType: &harnesspb.GqlBindingSpec_Value{Value: strVal("v1")}}},
							PositionalBindings: []*harnesspb.GqlBindingSpec{{BindingType: &harnesspb.GqlBindingSpec_Cursor{Cursor: curIn}}},
						},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery(GQL)"); err != nil {
					return err
				}
				if len(qr.Entities) != 2 {
					return fmt.Errorf("expected 2 entities from GQL query, got %d", len(qr.Entities))
				}
				return nil
			},
		},
		{
			Name:     "QueryGqlContinuationSwitchToStructured",
			Category: "queries",
			SpecRef:  "Spec §9.2, §9.3",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				sc1 := []byte("gql-skip-1")
				k1 := KeyToPB(absStrKey("p1", "", "", "Task", "gs1"))
				compiled := &pb.Query{
					Kind:   []*pb.KindExpression{{Name: "Task"}},
					Limit:  wrapperspb.Int32(2),
					Offset: 2,
				}
				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							gq := req.(*pb.RunQueryRequest).GetGqlQuery()
							if gq == nil || !gq.AllowLiterals {
								return fmt.Errorf("expected GqlQuery with allow_literals=true, got %+v", gq)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Query: compiled,
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								SkippedResults:   2,
								SkippedCursor:    sc1,
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							r := req.(*pb.RunQueryRequest)
							q := r.GetQuery()
							if r.GetGqlQuery() != nil || q == nil || q.Offset != 0 || q.GetLimit().GetValue() != 2 || !bytes.Equal(q.StartCursor, sc1) {
								return fmt.Errorf("expected structured continuation offset=0 limit=2 start=%q, got %+v", sc1, r)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: &pb.Entity{Key: k1}}},
								MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
							},
						},
					},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_GqlQuery{
						GqlQuery: &harnesspb.GqlQuerySpec{
							QueryString:   "SELECT * FROM Task LIMIT 2 OFFSET 2",
							AllowLiterals: true,
						},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery(GQL switch)"); err != nil {
					return err
				}
				if len(qr.Entities) != 1 {
					return fmt.Errorf("expected 1 entity after switch, got %d", len(qr.Entities))
				}
				return nil
			},
		},
	}
}
