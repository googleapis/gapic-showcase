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

func queryVectorScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "QueryFindNearestVectorSearch",
			Category: "queries",
			SpecRef:  "Spec §9.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				thresh := 0.75
				env.Server.Expect(Expectation{
					Method: "RunQuery",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						fn := req.(*pb.RunQueryRequest).GetQuery().GetFindNearest()
						if fn == nil || fn.VectorProperty.GetName() != "embedding" ||
							fn.DistanceMeasure != pb.FindNearest_COSINE ||
							fn.GetLimit().GetValue() != 5 ||
							fn.DistanceResultProperty != "dist" ||
							fn.GetDistanceThreshold().GetValue() != thresh {
							return fmt.Errorf("unexpected FindNearest: %+v", fn)
						}
						ent := fn.GetQueryVector().GetEntityValue()
						if ent == nil || ent.Properties["__type__"].GetStringValue() != "__vector__" {
							return fmt.Errorf("expected __vector__ query vector, got %+v", fn.GetQueryVector())
						}
						return nil
					},
					Resp: noMoreResultsResp(),
				})

				qr, err := env.Harness.RunQuery(ctx, &harnesspb.RunQueryHarnessRequest{
					ClientId: cid,
					QuerySpec: &harnesspb.RunQueryHarnessRequest_StructuredQuery{
						StructuredQuery: &harnesspb.StructuredQuerySpec{
							Kind: "Doc",
							FindNearest: &harnesspb.FindNearestSpec{
								VectorProperty:         "embedding",
								QueryVector:            &harnesspb.VectorSpec{Elements: []float64{0.1, 0.2, 0.3}},
								DistanceMeasure:        harnesspb.DistanceMeasureSpec_DISTANCE_MEASURE_COSINE,
								Limit:                  int32Ptr(5),
								DistanceResultProperty: "dist",
								DistanceThreshold:      &thresh,
							},
						},
					},
				})
				if err != nil {
					return err
				}
				return CheckNoError(qr.Error, "RunQuery(FindNearest)")
			},
		},
	}
}
