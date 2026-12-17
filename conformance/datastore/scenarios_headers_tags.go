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
	"slices"
	"strings"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func headerRequestTagsScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "HeaderRequestTagsPassThrough",
			Category: "headers",
			SpecRef:  "Spec §3.2, §2.5",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				tags := make([]string, 0, 52)
				tags = append(tags, strings.Repeat("a", 520)) // > 510 chars
				for i := 0; i < 51; i++ {
					tags = append(tags, fmt.Sprintf("tag-%02d", i))
				}
				ro := &harnesspb.RequestOptionsSpec{RequestTags: tags}
				checkTags := func(got *pb.RequestOptions) error {
					if !slices.Equal(got.GetRequestTags(), tags) {
						return fmt.Errorf("request_tags mismatch: got len=%d, want len=%d", len(got.GetRequestTags()), len(tags))
					}
					return nil
				}

				k := strKey("Task", "t1")
				wireK := KeyToPB(absStrKey("p1", "", "", "Task", "t1"))
				env.Server.Expect(
					Expectation{
						Method: "Lookup",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTags(req.(*pb.LookupRequest).RequestOptions)
						},
						Resp: &pb.LookupResponse{Missing: []*pb.EntityResult{{Entity: &pb.Entity{Key: wireK}}}},
					},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTags(req.(*pb.CommitRequest).RequestOptions)
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
					Expectation{
						Method: "RunQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTags(req.(*pb.RunQueryRequest).RequestOptions)
						},
						Resp: noMoreResultsResp(),
					},
					Expectation{
						Method: "RunAggregationQuery",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							return checkTags(req.(*pb.RunAggregationQueryRequest).RequestOptions)
						},
						Resp: &pb.RunAggregationQueryResponse{Batch: &pb.AggregationResultBatch{}},
					},
				)

				if gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k, RequestOptions: ro}); err != nil {
					return err
				} else if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: &harnesspb.EntitySpec{Key: k}, RequestOptions: ro}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				if qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid, RequestOptions: ro,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
				}); err != nil {
					return err
				} else if err := CheckNoError(qr.Error, "RunQuery"); err != nil {
					return err
				}
				aqr, err := env.Harness.RunAggregationQuery(ctx, &harnesspb.RunAggregationQueryHarnessRequest{
					ClientId: cid, RequestOptions: ro,
					BaseQuery:    &harnesspb.RunAggregationQueryHarnessRequest_StructuredQuery{StructuredQuery: &harnesspb.StructuredQuerySpec{Kind: "Task"}},
					Aggregations: []*harnesspb.AggregationSpec{{Op: harnesspb.AggregationOp_AGGREGATION_OP_COUNT, Alias: "c"}},
				})
				if err != nil {
					return err
				}
				return CheckNoError(aqr.Error, "RunAggregationQuery")
			},
		},
	}
}
