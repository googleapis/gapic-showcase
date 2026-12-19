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

//go:build !windows

package datastore

import (
	"os/exec"
	"syscall"
)

// configureHarnessProcess places the harness in its own process group so
// teardown signals reach any grandchild processes spawned by wrapper scripts.
func configureHarnessProcess(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// interruptHarnessProcess sends SIGINT to the harness process group for graceful shutdown.
func interruptHarnessProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return
	}
	// Negative PID targets the entire process group created by Setpgid: true.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
}

// killHarnessProcess forcefully terminates the harness process group and process.
func killHarnessProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return
	}
	// Signal the process group first so child processes cannot keep stdio pipes open.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}
