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

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	ds "github.com/googleapis/gapic-showcase/conformance/datastore"
	"github.com/spf13/cobra"
)

func newRootCmd(out io.Writer) *cobra.Command {
	var (
		harnessAddr string
		transports  string
		runPattern  string
		skipPattern string
		strict      bool
		timeout     time.Duration
		verbose     bool
		asJSON      bool
	)

	cmd := &cobra.Command{
		Use:           "datastore-conformance [flags] [-- <command> [args...]]",
		Short:         "Run Cloud Datastore client library conformance tests",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			parsedTransports, err := ds.ParseTransports(transports)
			if err != nil {
				return err
			}
			var harnessCmd string
			var harnessArgs []string
			if len(args) > 0 {
				harnessCmd = args[0]
				harnessArgs = args[1:]
			}
			report, err := ds.RunSuite(cmd.Context(), ds.SuiteConfig{
				HarnessAddr: harnessAddr,
				HarnessCmd:  harnessCmd,
				HarnessArgs: harnessArgs,
				Transports:  parsedTransports,
				RunPattern:  runPattern,
				SkipPattern: skipPattern,
				Strict:      strict,
				Timeout:     timeout,
				Verbose:     verbose,
			})
			if err != nil {
				return err
			}
			if err := ds.FormatReport(out, report, asJSON); err != nil {
				return err
			}
			if report.Failed > 0 {
				return fmt.Errorf("%d conformance scenario(s) failed", report.Failed)
			}
			return nil
		},
	}

	cmd.SetOut(out)
	cmd.Flags().StringVar(&harnessAddr, "harness-addr", "", "Address (host:port) of a pre-started DatastoreHarness gRPC server")
	cmd.Flags().StringVar(&transports, "transports", "grpc", "Comma-separated transports to execute (grpc, rest)")
	cmd.Flags().StringVar(&runPattern, "run", "", "Regular expression matching scenario names to include")
	cmd.Flags().StringVar(&skipPattern, "skip", "", "Regular expression matching scenario names to exclude")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat ERROR_KIND_FEATURE_NOT_IMPLEMENTED responses as FAIL instead of SKIP")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "Per-scenario execution timeout")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Emit per-scenario observed wire RPC traces and captured harness stderr on failure")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit structured JSON report instead of human-readable text")
	return cmd
}

func runCLI(ctx context.Context, args []string, out io.Writer) error {
	cmd := newRootCmd(out)
	cmd.SetArgs(args)
	return cmd.ExecuteContext(ctx)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runCLI(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
