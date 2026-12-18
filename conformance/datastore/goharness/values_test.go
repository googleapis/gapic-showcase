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

package goharness

import (
	"errors"
	"testing"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestDynamicEntityAndValues(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}

	t.Run("unsupported_vector_value", func(t *testing.T) {
		spec := &harnesspb.EntitySpec{
			Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}},
			Properties: map[string]*harnesspb.ValueSpec{
				"v": {ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1}}}},
			},
		}
		if _, _, err := entityToDynamic(entry, spec, ""); !errors.Is(err, errFeatureNotImplemented) {
			t.Errorf("entityToDynamic(vector) err = %v, want %v", err, errFeatureNotImplemented)
		}
	})

	t.Run("entity_round_trip", func(t *testing.T) {
		spec := &harnesspb.EntitySpec{
			Key: &harnesspb.KeySpec{
				Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
				Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}},
			},
			Properties: map[string]*harnesspb.ValueSpec{
				"s": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hi"}, ExcludeFromIndexes: true},
			},
		}
		k, dyn, err := entityToDynamic(entry, spec, "")
		if err != nil {
			t.Fatal(err)
		}
		if err := dyn.LoadKey(k); err != nil {
			t.Errorf("LoadKey() error = %v", err)
		}
		props, err := dyn.Save()
		if err != nil {
			t.Fatal(err)
		}
		if err := dyn.Load(props); err != nil {
			t.Errorf("Load() error = %v", err)
		}
		if diff := cmp.Diff(spec, dynamicToEntitySpec(dyn), protocmp.Transform()); diff != "" {
			t.Errorf("dynamicToEntitySpec() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("agg_pb_value_to_spec", func(t *testing.T) {
		want := &harnesspb.ValueSpec{ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: 9}}
		got := aggPBValueToSpec(&pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 9}})
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("aggPBValueToSpec() mismatch (-want +got):\n%s", diff)
		}
	})
}
