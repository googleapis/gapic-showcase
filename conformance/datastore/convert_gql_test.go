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
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestGqlQueryToPB(t *testing.T) {
	if GqlQueryToPB(nil) != nil || gqlBindingToPB(nil) != nil {
		t.Fatal("nil GQL input should return nil")
	}

	got := GqlQueryToPB(&harnesspb.GqlQuerySpec{
		QueryString:   "SELECT * FROM Task WHERE done = @done OFFSET @1",
		AllowLiterals: true,
		NamedBindings: map[string]*harnesspb.GqlBindingSpec{
			"done": {BindingType: &harnesspb.GqlBindingSpec_Value{Value: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}}}},
		},
		PositionalBindings: []*harnesspb.GqlBindingSpec{
			{BindingType: &harnesspb.GqlBindingSpec_Cursor{Cursor: []byte("cur-1")}},
		},
	})

	want := &pb.GqlQuery{
		QueryString:   "SELECT * FROM Task WHERE done = @done OFFSET @1",
		AllowLiterals: true,
		NamedBindings: map[string]*pb.GqlQueryParameter{
			"done": {ParameterType: &pb.GqlQueryParameter_Value{Value: &pb.Value{ValueType: &pb.Value_BooleanValue{BooleanValue: true}}}},
		},
		PositionalBindings: []*pb.GqlQueryParameter{
			{ParameterType: &pb.GqlQueryParameter_Cursor{Cursor: []byte("cur-1")}},
		},
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Fatalf("GqlQueryToPB mismatch (-want +got):\n%s", diff)
	}
}
