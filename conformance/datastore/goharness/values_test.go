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
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

func TestDynamicEntityAndValues(t *testing.T) {
	entry := &clientEntry{projectID: "p1"}
	spec := &harnesspb.EntitySpec{
		Key: &harnesspb.KeySpec{Path: []*harnesspb.PathElementSpec{{Kind: "K", IdType: &harnesspb.PathElementSpec_Id{Id: 1}}}},
		Properties: map[string]*harnesspb.ValueSpec{
			"s": {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hi"}, ExcludeFromIndexes: true},
			"v": {ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1}}}},
		},
	}
	if _, _, err := entityToDynamic(entry, spec, ""); !errors.Is(err, errFeatureNotImplemented) {
		t.Fatalf("expected errFeatureNotImplemented for VectorValue, got %v", err)
	}
	delete(spec.Properties, "v")
	k, dyn, err := entityToDynamic(entry, spec, "")
	if err != nil {
		t.Fatalf("entityToDynamic failed: %v", err)
	}
	_ = dyn.LoadKey(k)
	props, _ := dyn.Save()
	_ = dyn.Load(props)

	back := dynamicToEntitySpec(dyn)
	if back.Properties["s"].GetStringValue() != "hi" || !back.Properties["s"].ExcludeFromIndexes {
		t.Fatalf("dynamicToEntitySpec mismatch: %+v", back)
	}
	if aggPBValueToSpec(&pb.Value{ValueType: &pb.Value_IntegerValue{IntegerValue: 9}}).GetIntegerValue() != 9 {
		t.Fatal("aggPBValueToSpec integer mismatch")
	}
}
