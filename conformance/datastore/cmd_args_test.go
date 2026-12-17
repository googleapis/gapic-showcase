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
	"os/exec"
	"slices"
	"testing"
)

func TestSplitCommandArgsAndProcessHelpers(t *testing.T) {
	got := splitCommandArgs(`go run ./harness --flag "two words" --single='a\b'`)
	want := []string{"go", "run", "./harness", "--flag", "two words", `--single=a\b`}
	if !slices.Equal(got, want) {
		t.Fatalf("splitCommandArgs mismatch:\ngot:  %q\nwant: %q", got, want)
	}

	cmd := exec.Command("true")
	configureHarnessProcess(cmd)
	interruptHarnessProcess(cmd)
	killHarnessProcess(cmd)
}
