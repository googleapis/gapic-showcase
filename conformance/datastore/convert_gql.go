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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// GqlQueryToPB converts a harness GqlQuerySpec into a wire datastorepb.GqlQuery.
func GqlQueryToPB(g *harnesspb.GqlQuerySpec) *pb.GqlQuery {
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
		out.ParameterType = &pb.GqlQueryParameter_Value{Value: ValueToPB(bt.Value)}
	case *harnesspb.GqlBindingSpec_Cursor:
		out.ParameterType = &pb.GqlQueryParameter_Cursor{Cursor: bytes.Clone(bt.Cursor)}
	}
	return out
}
