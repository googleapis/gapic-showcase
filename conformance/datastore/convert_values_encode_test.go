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
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestEntityToPBConversions(t *testing.T) {
	if ValueToPB(nil) != nil || EntityToPB(nil) != nil {
		t.Fatal("nil inputs should yield nil")
	}

	ts := timestamppb.New(time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC))
	entity := &harnesspb.EntitySpec{
		Key: &harnesspb.KeySpec{
			Kind: harnesspb.KeyKind_KEY_KIND_RELATIVE,
			Path: []*harnesspb.PathElementSpec{{Kind: "Item", IdType: &harnesspb.PathElementSpec_Name{Name: "e1"}}},
		},
		Properties: map[string]*harnesspb.ValueSpec{
			"null":   {ValueType: &harnesspb.ValueSpec_IsNull{IsNull: true}},
			"bool":   {ValueType: &harnesspb.ValueSpec_BooleanValue{BooleanValue: true}},
			"int":    {ValueType: &harnesspb.ValueSpec_IntegerValue{IntegerValue: -9}},
			"double": {ValueType: &harnesspb.ValueSpec_DoubleValue{DoubleValue: 3.5}, ExcludeFromIndexes: true, Meaning: 7},
			"ts":     {ValueType: &harnesspb.ValueSpec_TimestampValue{TimestampValue: ts}},
			"str":    {ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "hello"}},
			"blob":   {ValueType: &harnesspb.ValueSpec_BlobValue{BlobValue: []byte{1, 2, 3}}},
			"geo":    {ValueType: &harnesspb.ValueSpec_GeoPointValue{GeoPointValue: &harnesspb.LatLngSpec{Latitude: 1.5, Longitude: -2.5}}},
			"vec":    {ValueType: &harnesspb.ValueSpec_VectorValue{VectorValue: &harnesspb.VectorSpec{Elements: []float64{1, 2.5}}}},
			"arr": {
				ExcludeFromIndexes: true,
				ValueType: &harnesspb.ValueSpec_ArrayValue{ArrayValue: &harnesspb.ArraySpec{
					Values: []*harnesspb.ValueSpec{{ValueType: &harnesspb.ValueSpec_StringValue{StringValue: "a"}}},
				}},
			},
			"opaque": {ValueType: &harnesspb.ValueSpec_OpaqueUnknown{OpaqueUnknown: &harnesspb.OpaqueWireValue{}}},
		},
	}

	wire := EntityToPB(entity)
	if wire.Properties["arr"].ExcludeFromIndexes {
		t.Fatal("wire array value should keep container exclude_from_indexes=false")
	}
	if !wire.Properties["arr"].GetArrayValue().Values[0].ExcludeFromIndexes {
		t.Fatal("wire array element should have exclude_from_indexes=true")
	}
	if wire.Properties["opaque"].ValueType != nil {
		t.Fatalf("opaque value should convert to nil wire ValueType, got %v", wire.Properties["opaque"].ValueType)
	}
	if wire.Properties["vec"].GetEntityValue().Properties["__type__"].GetStringValue() != "__vector__" {
		t.Fatal("vector value should encode as __vector__ entity")
	}
}
