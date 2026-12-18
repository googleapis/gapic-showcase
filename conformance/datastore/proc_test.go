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
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestHarnessProcessHelpers_Unstarted(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("nil_cmd", func(t *testing.T) {
		configureHarnessProcess(nil)
		interruptHarnessProcess(nil)
		killHarnessProcess(nil)
	})

	t.Run("unstarted_cmd", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestHarnessProcessHelper$")
		configureHarnessProcess(cmd)
		interruptHarnessProcess(cmd)
		killHarnessProcess(cmd)
	})
}

func TestHarnessProcessHelpers_Signal(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name   string
		signal func(*exec.Cmd)
	}{
		{name: "interrupt", signal: interruptHarnessProcess},
		{name: "kill", signal: killHarnessProcess},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestHarnessProcessHelper$")
			cmd.Env = append(os.Environ(), "DATASTORE_PROC_TEST_HELPER=1")
			configureHarnessProcess(cmd)

			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}

			line, err := bufio.NewReader(stdout).ReadString('\n')
			if err != nil {
				killHarnessProcess(cmd)
				_ = cmd.Wait()
				t.Fatalf("reading helper ready line: %v", err)
			}
			if line != "ready\n" {
				killHarnessProcess(cmd)
				_ = cmd.Wait()
				t.Fatalf("helper output = %q, want %q", line, "ready\n")
			}

			waitCh := make(chan error, 1)
			go func() {
				waitCh <- cmd.Wait()
			}()

			test.signal(cmd)

			timer := time.NewTimer(5 * time.Second)
			defer timer.Stop()
			select {
			case err := <-waitCh:
				if err == nil {
					t.Error("cmd.Wait() = nil after signal, want non-zero exit error")
				}
			case <-timer.C:
				killHarnessProcess(cmd)
				<-waitCh
				t.Errorf("%s did not terminate helper within 5s", test.name)
			}
		})
	}
}

func TestHarnessProcessHelper(t *testing.T) {
	if os.Getenv("DATASTORE_PROC_TEST_HELPER") != "1" {
		return
	}
	fmt.Println("ready")
	time.Sleep(30 * time.Second)
}
