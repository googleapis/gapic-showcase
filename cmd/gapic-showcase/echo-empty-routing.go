// Code generated. DO NOT EDIT.

package main

import (
	"github.com/spf13/cobra"

	"fmt"

	genprotopb "github.com/googleapis/gapic-showcase/server/genproto"

	"github.com/golang/protobuf/jsonpb"

	"os"
)

var EchoEmptyRoutingInput genprotopb.EchoEmptyRoutingRequest

var EchoEmptyRoutingFromFile string

func init() {
	EchoServiceCmd.AddCommand(EchoEmptyRoutingCmd)

	EchoEmptyRoutingCmd.Flags().StringVar(&EchoEmptyRoutingInput.Content, "content", "", "Optional. The content to be echoed by the server.")

	EchoEmptyRoutingCmd.Flags().StringVar(&EchoEmptyRoutingInput.Parent, "parent", "", "Optional. A parent resource name bound in...")

	EchoEmptyRoutingCmd.Flags().StringVar(&EchoEmptyRoutingFromFile, "from_file", "", "Absolute path to JSON file containing request payload")

}

var EchoEmptyRoutingCmd = &cobra.Command{
	Use:   "echo-empty-routing",
	Short: "This method showcases AIP-4222 explicit routing...",
	Long:  "This method showcases AIP-4222 explicit routing precedence when an empty  `google.api.routing` annotation is present alongside a `google.api.http` ...",
	PreRun: func(cmd *cobra.Command, args []string) {

		if EchoEmptyRoutingFromFile == "" {

		}

	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {

		in := os.Stdin
		if EchoEmptyRoutingFromFile != "" {
			in, err = os.Open(EchoEmptyRoutingFromFile)
			if err != nil {
				return err
			}
			defer in.Close()

			err = jsonpb.Unmarshal(in, &EchoEmptyRoutingInput)
			if err != nil {
				return err
			}

		}

		if Verbose {
			printVerboseInput("Echo", "EchoEmptyRouting", &EchoEmptyRoutingInput)
		}
		resp, err := EchoClient.EchoEmptyRouting(ctx, &EchoEmptyRoutingInput)
		if err != nil {
			return err
		}

		if Verbose {
			fmt.Print("Output: ")
		}
		printMessage(resp)

		return err
	},
}
