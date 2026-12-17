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
	"fmt"
	"math"
	"slices"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/protobuf/proto"
)

// AssertValueSpecEqual compares two ValueSpecs, including IEEE 754 NaN/-0.0, nested entities, and opaque types.
func AssertValueSpecEqual(got, want *harnesspb.ValueSpec) error {
	if got == nil && want == nil {
		return nil
	}
	if got == nil || want == nil {
		return fmt.Errorf("value mismatch: got=%v want=%v", got, want)
	}
	if got.ExcludeFromIndexes != want.ExcludeFromIndexes {
		return fmt.Errorf("exclude_from_indexes mismatch: got %v, want %v (value=%v)", got.ExcludeFromIndexes, want.ExcludeFromIndexes, want)
	}
	switch wv := want.ValueType.(type) {
	case *harnesspb.ValueSpec_IsNull:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_IsNull)
		if !ok || gv.IsNull != wv.IsNull {
			return fmt.Errorf("expected null=%v, got %v", wv.IsNull, got)
		}
	case *harnesspb.ValueSpec_BooleanValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_BooleanValue)
		if !ok || gv.BooleanValue != wv.BooleanValue {
			return fmt.Errorf("expected bool %v, got %v", wv.BooleanValue, got)
		}
	case *harnesspb.ValueSpec_IntegerValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_IntegerValue)
		if !ok || gv.IntegerValue != wv.IntegerValue {
			return fmt.Errorf("expected int64 %d, got %v", wv.IntegerValue, got)
		}
	case *harnesspb.ValueSpec_DoubleValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_DoubleValue)
		if !ok {
			return fmt.Errorf("expected double %v, got %v", wv.DoubleValue, got)
		}
		if math.IsNaN(wv.DoubleValue) {
			if !math.IsNaN(gv.DoubleValue) {
				return fmt.Errorf("expected NaN double, got %v", gv.DoubleValue)
			}
		} else if math.Float64bits(gv.DoubleValue) != math.Float64bits(wv.DoubleValue) {
			return fmt.Errorf("expected double %v (bits=%x), got %v (bits=%x)",
				wv.DoubleValue, math.Float64bits(wv.DoubleValue),
				gv.DoubleValue, math.Float64bits(gv.DoubleValue))
		}
	case *harnesspb.ValueSpec_TimestampValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_TimestampValue)
		if !ok || !gv.TimestampValue.AsTime().Equal(wv.TimestampValue.AsTime()) {
			return fmt.Errorf("expected timestamp %v, got %v", wv.TimestampValue.AsTime(), got)
		}
	case *harnesspb.ValueSpec_KeyValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_KeyValue)
		if !ok {
			return fmt.Errorf("expected key value, got %v", got)
		}
		return AssertHarnessKeyEqual(gv.KeyValue, wv.KeyValue)
	case *harnesspb.ValueSpec_StringValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_StringValue)
		if !ok || gv.StringValue != wv.StringValue {
			return fmt.Errorf("expected string %q, got %v", wv.StringValue, got)
		}
	case *harnesspb.ValueSpec_BlobValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_BlobValue)
		if !ok || !bytes.Equal(gv.BlobValue, wv.BlobValue) {
			return fmt.Errorf("expected bytes %x, got %v", wv.BlobValue, got)
		}
	case *harnesspb.ValueSpec_GeoPointValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_GeoPointValue)
		if !ok || gv.GeoPointValue == nil ||
			gv.GeoPointValue.Latitude != wv.GeoPointValue.Latitude ||
			gv.GeoPointValue.Longitude != wv.GeoPointValue.Longitude {
			return fmt.Errorf("expected geopoint %v, got %v", wv.GeoPointValue, got)
		}
	case *harnesspb.ValueSpec_EntityValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_EntityValue)
		if !ok {
			return fmt.Errorf("expected entity value, got %v", got)
		}
		return AssertEntitySpecEqual(gv.EntityValue, wv.EntityValue)
	case *harnesspb.ValueSpec_ArrayValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_ArrayValue)
		if !ok || len(gv.ArrayValue.GetValues()) != len(wv.ArrayValue.GetValues()) {
			return fmt.Errorf("expected array %v, got %v", wv.ArrayValue, got)
		}
		for i := range wv.ArrayValue.Values {
			if err := AssertValueSpecEqual(gv.ArrayValue.Values[i], wv.ArrayValue.Values[i]); err != nil {
				return fmt.Errorf("array[%d]: %w", i, err)
			}
		}
	case *harnesspb.ValueSpec_VectorValue:
		gv, ok := got.ValueType.(*harnesspb.ValueSpec_VectorValue)
		if !ok || !slices.Equal(gv.VectorValue.GetElements(), wv.VectorValue.GetElements()) {
			return fmt.Errorf("expected vector %v, got %v", wv.VectorValue, got)
		}
	case *harnesspb.ValueSpec_OpaqueUnknown:
		if _, ok := got.ValueType.(*harnesspb.ValueSpec_OpaqueUnknown); !ok {
			return fmt.Errorf("expected opaque unknown value, got %v", got)
		}
	default:
		if !proto.Equal(got, want) {
			return fmt.Errorf("value mismatch: got %v, want %v", got, want)
		}
	}
	return nil
}

// AssertEntitySpecEqual checks key and properties equality between two EntitySpecs.
func AssertEntitySpecEqual(got, want *harnesspb.EntitySpec) error {
	if got == nil && want == nil {
		return nil
	}
	if got == nil || want == nil {
		return fmt.Errorf("entity mismatch: got=%v want=%v", got, want)
	}
	if err := AssertHarnessKeyEqual(got.Key, want.Key); err != nil {
		return err
	}
	if len(got.Properties) != len(want.Properties) {
		return fmt.Errorf("entity properties count mismatch: got %d (%v), want %d (%v)",
			len(got.Properties), got.Properties, len(want.Properties), want.Properties)
	}
	for k, wv := range want.Properties {
		gv, ok := got.Properties[k]
		if !ok {
			return fmt.Errorf("entity missing property %q", k)
		}
		if err := AssertValueSpecEqual(gv, wv); err != nil {
			return fmt.Errorf("property %q: %w", k, err)
		}
	}
	return nil
}

// AssertNoMeaning18 ensures no wire pb.Value anywhere in an entity has meaning == 18.
func AssertNoMeaning18(e *pb.Entity) error {
	if e == nil {
		return nil
	}
	for k, v := range e.Properties {
		if err := assertValueNoMeaning18(v, k); err != nil {
			return err
		}
	}
	return nil
}

func assertValueNoMeaning18(v *pb.Value, path string) error {
	if v == nil {
		return nil
	}
	if v.Meaning == 18 {
		return fmt.Errorf("property %q leaked meaning=18 on write-back", path)
	}
	if ev := v.GetEntityValue(); ev != nil {
		for k, child := range ev.Properties {
			if err := assertValueNoMeaning18(child, path+"."+k); err != nil {
				return err
			}
		}
	}
	if av := v.GetArrayValue(); av != nil {
		for i, child := range av.Values {
			if err := assertValueNoMeaning18(child, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}
