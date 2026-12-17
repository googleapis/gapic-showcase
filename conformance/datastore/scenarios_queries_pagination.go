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
)

func queryPaginationScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryMultiBatchPaginationAndSkippedResults",
			Category: "queries",
			SpecRef:  "Spec §9.3, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k1 := absStrKey("p1", "", "", "Task", "q1")
				k2 := absStrKey("p1", "", "", "Task", "q2")
				e1 := &pb.Entity{Key: KeyToPB(k1), Properties: map[string]*pb.Value{"n": {ValueType: &pb.Value_IntegerValue{IntegerValue: 1}}}}
				e2 := &pb.Entity{Key: KeyToPB(k2), Properties: map[string]*pb.Value{"n": {ValueType: &pb.Value_IntegerValue{IntegerValue: 2}}}}
				sc1, ec2 := []byte("sc1"), []byte("ec2")

				env.Server.Expect(
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if q.GetLimit().GetValue() != 3 || q.Offset != 3 {
								return fmt.Errorf("batch 1 expected limit=3 offset=3, got limit=%d offset=%d", q.GetLimit().GetValue(), q.Offset)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								SkippedResults:   2,
								SkippedCursor:    sc1,
								EndCursor:        sc1,
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if q.GetLimit().GetValue() != 3 || q.Offset != 1 || !bytes.Equal(q.StartCursor, sc1) {
								return fmt.Errorf("batch 2 expected limit=3 offset=1 start=%q, got limit=%d offset=%d start=%q", sc1, q.GetLimit().GetValue(), q.Offset, q.StartCursor)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								SkippedResults:   1,
								EntityResults:    []*pb.EntityResult{{Entity: e1, Cursor: []byte("c1")}},
								EndCursor:        ec2,
								MoreResults:      pb.QueryResultBatch_NOT_FINISHED,
							},
						},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							q := req.(*pb.RunQueryRequest).GetQuery()
							if q.GetLimit().GetValue() != 2 || q.Offset != 0 || !bytes.Equal(q.StartCursor, ec2) {
								return fmt.Errorf("batch 3 expected limit=2 offset=0 start=%q, got limit=%d offset=%d start=%q", ec2, q.GetLimit().GetValue(), q.Offset, q.StartCursor)
							}
							return nil
						},
						Resp: &pb.RunQueryResponse{
							Batch: &pb.QueryResultBatch{
								EntityResultType: pb.EntityResult_FULL,
								EntityResults:    []*pb.EntityResult{{Entity: e2, Cursor: []byte("c2")}},
								MoreResults:      pb.QueryResultBatch_NO_MORE_RESULTS,
							},
						},
					},
				)

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task", Limit: int32Ptr(3), Offset: int32Ptr(3)},
					},
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				if len(qr.Entities) != 2 {
					return fmt.Errorf("expected 2 entities across batches, got %d", len(qr.Entities))
				}
				return AssertHarnessKeyEqual(qr.Entities[1].Key, k2)
			},
		},
		{
			Name:     "QueryMidBatchStopCursor",
			Category: "queries",
			SpecRef:  "Spec §9.3, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := func(name string) *pb.Key { return KeyToPB(absStrKey("p1", "", "", "Task", name)) }
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Resp: &pb.RunQueryResponse{
						Batch: &pb.QueryResultBatch{
							EntityResultType: pb.EntityResult_FULL,
							EntityResults: []*pb.EntityResult{
								{Entity: &pb.Entity{Key: k("m1")}, Cursor: []byte("c1")},
								{Entity: &pb.Entity{Key: k("m2")}, Cursor: []byte("c2")},
								{Entity: &pb.Entity{Key: k("m3")}, Cursor: []byte("c3")},
							},
							EndCursor:   []byte("batch_end"),
							MoreResults: pb.QueryResultBatch_NO_MORE_RESULTS,
						},
					},
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"},
					},
					StopAfterItems: 2,
				})
				if err != nil {
					return err
				}
				if err := CheckNoError(qr.Error, "RunQuery(StopAfterItems=2)"); err != nil {
					return err
				}
				if len(qr.Entities) != 2 || !bytes.Equal(qr.Cursor, []byte("c2")) {
					return fmt.Errorf("expected 2 entities with cursor %q, got len=%d cursor=%q", "c2", len(qr.Entities), qr.Cursor)
				}
				return nil
			},
		},
	}
}
