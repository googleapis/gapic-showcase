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
	"math"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func valuePassThroughScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "ValueDirectlyNestedArrayPassThrough",
			Category: "values",
			SpecRef:  "Spec §2.5, §5.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "nested-arr")
				nested := &harnesspb.EntitySpec{
					Key: k,
					Properties: map[string]*harnesspb.ValueSpec{
						"matrix": {ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
							Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
								Values: []*harnesspb.ValueSpec{intVal(1)},
							}}}},
						}}},
					},
				}

				env.Server.Expect(Expectation{
					Method: "Commit",
					Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
						arr := req.(*pb.CommitRequest).Mutations[0].GetUpsert().Properties["matrix"].GetArrayValue()
						if arr == nil || len(arr.Values) != 1 || arr.Values[0].GetArrayValue() == nil {
							return fmt.Errorf("expected nested ArrayValue forwarded on wire, got %+v", arr)
						}
						return nil
					},
					Err: status.Error(codes.InvalidArgument, "nested arrays not allowed"),
				})

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: nested})
				if err != nil {
					return err
				}
				return AssertClientError(pr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT)
			},
		},
		{
			Name:     "ValueOutOfRangeGeoPointPassThrough",
			Category: "values",
			SpecRef:  "Spec §2.5, §5.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "geo-bad")
				badGeo := &harnesspb.EntitySpec{
					Key:        k,
					Properties: map[string]*harnesspb.ValueSpec{"loc": {ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 95.0, Longitude: 200.0}}}},
				}
				wireEnt := &pb.Entity{
					Key: KeyToPB(absStrKey("p1", "", "", "Doc", "geo-bad")),
					Properties: map[string]*pb.Value{
						"loc": {ValueType: &pb.Value_GeoPointValue{GeoPointValue: &latlng.LatLng{Latitude: 95.0, Longitude: 200.0}}},
						"nan": {ValueType: &pb.Value_GeoPointValue{GeoPointValue: &latlng.LatLng{Latitude: math.NaN(), Longitude: 0}}},
					},
				}

				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							gp := req.(*pb.CommitRequest).Mutations[0].GetUpsert().Properties["loc"].GetGeoPointValue()
							if gp == nil || gp.Latitude != 95.0 || gp.Longitude != 200.0 {
								return fmt.Errorf("expected out-of-range geopoint forwarded, got %+v", gp)
							}
							return nil
						},
						Err: status.Error(codes.InvalidArgument, "lat/lng out of range"),
					},
					Expectation{
						Method: "Lookup",
						Resp:   &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: wireEnt}}},
					},
				)

				pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: badGeo})
				if err != nil {
					return err
				}
				if err := AssertClientError(pr.Error, harnesspb.ErrorKind_ERROR_KIND_SERVICE, harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				gotLoc := gr.Result.GetEntity().GetProperties()["loc"].GetGeoPointValue()
				gotNaN := gr.Result.GetEntity().GetProperties()["nan"].GetGeoPointValue()
				if gotLoc == nil || gotLoc.Latitude != 95.0 || gotLoc.Longitude != 200.0 || gotNaN == nil || !math.IsNaN(gotNaN.Latitude) {
					return fmt.Errorf("unexpected decoded geopoints: loc=%+v nan=%+v", gotLoc, gotNaN)
				}
				return nil
			},
		},
	}
}
