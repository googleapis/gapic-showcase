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
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func valueCoreScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "ValueAllCoreTypesRoundTrip",
			Category: "values",
			SpecRef:  "Spec §5.1, §5.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Types", "all")
				ts := timestamppb.New(time.Date(2026, 3, 15, 10, 20, 30, 123456000, time.UTC))
				negZero := math.Copysign(0, -1)
				props := map[string]*harnesspb.ValueSpec{
					"n":         nullVal(),
					"b":         boolVal(true),
					"i":         intVal(-9001),
					"d_negzero": dblVal(negZero),
					"d_nan":     dblVal(math.NaN()),
					"d_inf":     dblVal(math.Inf(1)),
					"d_ninf":    dblVal(math.Inf(-1)),
					"ts":        {ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
					"k":         keyVal(strKey("Ref", "r1")),
					"s":         strVal("hello 🌍"),
					"blob":      {ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: []byte{0xde, 0xad, 0xbe, 0xef}}},
					"geo":       {ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 37.42, Longitude: -122.08}}},
					"ent_keyed": {ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{Key: strKey("Sub", "s1"), Properties: map[string]*harnesspb.ValueSpec{"v": intVal(1)}}}},
					"ent_inc":   {ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{Key: incompleteKey("SubInc"), Properties: map[string]*harnesspb.ValueSpec{"v": intVal(2)}}}},
					"ent_nil":   {ValueType: &harnesspb.ValueSpec_EntityValue{EntityValue: &harnesspb.EntitySpec{Properties: map[string]*harnesspb.ValueSpec{"v": intVal(3)}}}},
					"arr":       {ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{Values: []*harnesspb.ValueSpec{intVal(1), strVal("two")}}}},
				}
				ent := &harnesspb.EntitySpec{Key: k, Properties: props}

				var stored *pb.Entity
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Handle: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							stored = proto.Clone(req.(*pb.CommitRequest).Mutations[0].GetUpsert()).(*pb.Entity)
							return &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: stored.Key}}}, nil
						},
					},
					Expectation{
						Method: "Lookup",
						Handle: func(_ proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							return &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}, nil
						},
					},
				)

				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: ent}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				want := proto.Clone(ent).(*harnesspb.EntitySpec)
				if env.Transport == harnesspb.Transport_TRANSPORT_HTTP_JSON {
					want.Properties["d_negzero"] = dblVal(0)
					if dv, ok := gr.Result.GetEntity().GetProperties()["d_negzero"]; ok && dv.GetDoubleValue() == 0 {
						dv.ValueType = &harnesspb.ValueSpec_DoubleValue{DoubleValue: 0}
					}
				}
				return AssertEntitySpecEqual(gr.Result.GetEntity(), want)
			},
		},
		{
			Name:     "ValueVectorEmbeddingRoundTrip",
			Category: "values",
			SpecRef:  "Spec §5.2",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "vec1")
				ent := &harnesspb.EntitySpec{
					Key:        k,
					Properties: map[string]*harnesspb.ValueSpec{"emb": {ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{0.25, -0.5, 1.5}}}}},
				}
				var stored *pb.Entity
				env.Server.Expect(
					Expectation{
						Method: "Commit",
						Handle: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							stored = proto.Clone(req.(*pb.CommitRequest).Mutations[0].GetUpsert()).(*pb.Entity)
							ev := stored.Properties["emb"].GetEntityValue()
							if ev == nil || ev.Properties["__type__"].GetStringValue() != "__vector__" {
								return nil, fmt.Errorf("expected __vector__ entity on wire, got %+v", stored.Properties["emb"])
							}
							return &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: stored.Key}}}, nil
						},
					},
					Expectation{
						Method: "Lookup",
						Handle: func(_ proto.Message, _ metadata.MD, _ harnesspb.Transport) (proto.Message, error) {
							return &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}, nil
						},
					},
				)

				if pr, err := env.Harness.Put(ctx, &harnesspb.PutHarnessRequest{ClientId: cid, Entity: ent}); err != nil {
					return err
				} else if err := CheckNoError(pr.Error, "Put"); err != nil {
					return err
				}
				gr, err := env.Harness.Get(ctx, &harnesspb.GetHarnessRequest{ClientId: cid, Key: k})
				if err != nil {
					return err
				}
				if err := CheckNoError(gr.Error, "Get"); err != nil {
					return err
				}
				return AssertEntitySpecEqual(gr.Result.GetEntity(), ent)
			},
		},
	}
}
