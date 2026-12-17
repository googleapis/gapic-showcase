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

func valueLenientScenarios() []Scenario {
	return []Scenario{
		{
			Name:     "ValueLegacyMeaningPreservedAndClearedOnReplace",
			Category: "values",
			SpecRef:  "Spec §5.3, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Legacy", "m1")
				wireK := KeyToPB(absStrKey("p1", "", "", "Legacy", "m1"))
				stored := &pb.Entity{
					Key: wireK,
					Properties: map[string]*pb.Value{
						"prop_keep":    {Meaning: 9, ValueType: &pb.Value_StringValue{StringValue: "keep"}},
						"prop_replace": {Meaning: 9, ValueType: &pb.Value_StringValue{StringValue: "old"}},
					},
				}

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}},
					Expectation{
						Method: "Commit",
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							if keep := up.Properties["prop_keep"]; keep == nil || keep.Meaning != 9 {
								return fmt.Errorf("prop_keep lost legacy meaning=9: %+v", keep)
							}
							if rep := up.Properties["prop_replace"]; rep == nil || rep.Meaning != 0 || rep.GetStringValue() != "new" {
								return fmt.Errorf("prop_replace should have cleared meaning and updated value: %+v", rep)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
				)

				rm, err := env.Harness.RoundTripModify(ctx, &harnesspb.RoundTripModifyHarnessRequest{
					ClientId:          cid,
					Key:               k,
					TouchProperties:   []string{"prop_keep"},
					ReplaceProperties: map[string]*harnesspb.ValueSpec{"prop_replace": strVal("new")},
				})
				if err != nil {
					return err
				}
				return CheckNoError(rm.Error, "RoundTripModify")
			},
		},
		{
			Name:     "ValueUnknownWireTypePreservedOrExplicitError",
			Category: "values",
			SpecRef:  "Spec §2.5, §5.2, §12.1",
			Run: func(ctx context.Context, env *ScenarioEnv) error {
				cid, cleanup, err := env.NewClient(ctx, "p1", "", "")
				if err != nil {
					return err
				}
				defer cleanup()

				k := strKey("Doc", "unk")
				wireK := KeyToPB(absStrKey("p1", "", "", "Doc", "unk"))
				stored := &pb.Entity{
					Key: wireK,
					Properties: map[string]*pb.Value{
						"x":       {ValueType: &pb.Value_IntegerValue{IntegerValue: 5}},
						"mystery": {ValueType: nil},
					},
				}

				env.Server.Expect(
					Expectation{Method: "Lookup", Resp: &pb.LookupResponse{Found: []*pb.EntityResult{{Entity: stored}}}},
					Expectation{
						Method:   "Commit",
						Optional: true,
						Validate: func(req proto.Message, _ metadata.MD, _ harnesspb.Transport) error {
							up := req.(*pb.CommitRequest).Mutations[0].GetUpsert()
							mys := up.Properties["mystery"]
							if mys == nil {
								return fmt.Errorf("unknown wire property 'mystery' dropped on write-back")
							}
							if mys.ValueType != nil {
								return fmt.Errorf("unknown wire property 'mystery' coerced to %T on write-back", mys.ValueType)
							}
							return nil
						},
						Resp: &pb.CommitResponse{MutationResults: []*pb.MutationResult{{Key: wireK}}},
					},
				)

				rm, err := env.Harness.RoundTripModify(ctx, &harnesspb.RoundTripModifyHarnessRequest{
					ClientId: cid, Key: k, ReplaceProperties: map[string]*harnesspb.ValueSpec{"x": intVal(6)},
				})
				if err != nil {
					return err
				}
				if rm.Error != nil {
					return AssertClientError(rm.Error, harnesspb.ErrorKind_ERROR_KIND_CLIENT_DECODING)
				}
				return nil
			},
		},
	}
}
