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
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestGqlQueryToPB_Nil(t *testing.T) {
	if got := gqlQueryToPB(nil); got != nil {
		t.Errorf("gqlQueryToPB(nil) = %v, want nil", got)
	}
}

func TestGqlQueryToPB_Empty(t *testing.T) {
	want := &pb.GqlQuery{NamedBindings: map[string]*pb.GqlQueryParameter{}}
	got := gqlQueryToPB(&harnesspb.GqlQuerySpec{})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGqlQueryToPB_Bindings(t *testing.T) {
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
	got := gqlQueryToPB(&harnesspb.GqlQuerySpec{
		QueryString:   "SELECT * FROM Task WHERE done = @done OFFSET @1",
		AllowLiterals: true,
		NamedBindings: map[string]*harnesspb.GqlBindingSpec{
			"done": {BindingType: &harnesspb.GqlBindingSpec_Value{Value: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}}}},
		},
		PositionalBindings: []*harnesspb.GqlBindingSpec{
			{BindingType: &harnesspb.GqlBindingSpec_Cursor{Cursor: []byte("cur-1")}},
		},
	})
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGqlBindingToPB(t *testing.T) {
	for _, test := range []struct {
		name string
		in   *harnesspb.GqlBindingSpec
		want *pb.GqlQueryParameter
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: &harnesspb.GqlBindingSpec{}, want: &pb.GqlQueryParameter{}},
		{
			name: "value",
			in:   &harnesspb.GqlBindingSpec{BindingType: &harnesspb.GqlBindingSpec_Value{Value: &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "ok"}}}},
			want: &pb.GqlQueryParameter{ParameterType: &pb.GqlQueryParameter_Value{Value: &pb.Value{ValueType: &pb.Value_StringValue{StringValue: "ok"}}}},
		},
		{
			name: "cursor",
			in:   &harnesspb.GqlBindingSpec{BindingType: &harnesspb.GqlBindingSpec_Cursor{Cursor: []byte("cur-1")}},
			want: &pb.GqlQueryParameter{ParameterType: &pb.GqlQueryParameter_Cursor{Cursor: []byte("cur-1")}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := gqlBindingToPB(test.in)
			if diff := cmp.Diff(test.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func gqlQueryToPB(g *harnesspb.GqlQuerySpec) *pb.GqlQuery {
	if g == nil {
		return nil
	}
	out := &pb.GqlQuery{
		QueryString:   g.QueryString,
		AllowLiterals: g.AllowLiterals,
		NamedBindings: make(map[string]*pb.GqlQueryParameter, len(g.NamedBindings)),
	}
	for k, b := range g.NamedBindings {
		out.NamedBindings[k] = gqlBindingToPB(b)
	}
	for _, b := range g.PositionalBindings {
		out.PositionalBindings = append(out.PositionalBindings, gqlBindingToPB(b))
	}
	return out
}

func gqlBindingToPB(b *harnesspb.GqlBindingSpec) *pb.GqlQueryParameter {
	if b == nil {
		return nil
	}
	out := &pb.GqlQueryParameter{}
	switch bt := b.BindingType.(type) {
	case *harnesspb.GqlBindingSpec_Value:
		out.ParameterType = &pb.GqlQueryParameter_Value{Value: valueToPB(bt.Value)}
	case *harnesspb.GqlBindingSpec_Cursor:
		out.ParameterType = &pb.GqlQueryParameter_Cursor{Cursor: bytes.Clone(bt.Cursor)}
	}
	return out
}
