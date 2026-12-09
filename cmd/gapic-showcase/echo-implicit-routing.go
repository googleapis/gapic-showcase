// Code generated. DO NOT EDIT.

package main

import (
	"github.com/spf13/cobra"

	"fmt"

	genprotopb "github.com/googleapis/gapic-showcase/server/genproto"

	"github.com/golang/protobuf/jsonpb"

	"os"
)

var EchoImplicitRoutingInput genprotopb.EchoImplicitRoutingRequest

var EchoImplicitRoutingFromFile string

func init() {
	EchoServiceCmd.AddCommand(EchoImplicitRoutingCmd)

	EchoImplicitRoutingCmd.Flags().StringVar(&EchoImplicitRoutingInput.Content, "content", "", "Optional. The content to be echoed by the server.")

	EchoImplicitRoutingCmd.Flags().StringVar(&EchoImplicitRoutingInput.Parent, "parent", "", "Optional. A parent resource name bound only in...")

	EchoImplicitRoutingCmd.Flags().StringVar(&EchoImplicitRoutingInput.DestinationParent, "destination_parent", "", "Optional. A destination parent resource name...")

	EchoImplicitRoutingCmd.Flags().StringVar(&EchoImplicitRoutingFromFile, "from_file", "", "Absolute path to JSON file containing request payload")

}

var EchoImplicitRoutingCmd = &cobra.Command{
	Use:   "echo-implicit-routing",
	Short: "This method showcases AIP-4222 implicit routing...",
	Long:  "This method showcases AIP-4222 implicit routing headers when  `google.api.http` defines `additional_bindings` introducing path variables  not present...",
	PreRun: func(cmd *cobra.Command, args []string) {

		if EchoImplicitRoutingFromFile == "" {

		}

	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {

		in := os.Stdin
		if EchoImplicitRoutingFromFile != "" {
			in, err = os.Open(EchoImplicitRoutingFromFile)
			if err != nil {
				return err
			}
			defer in.Close()

			err = jsonpb.Unmarshal(in, &EchoImplicitRoutingInput)
			if err != nil {
				return err
			}

		}

		if Verbose {
			printVerboseInput("Echo", "EchoImplicitRouting", &EchoImplicitRoutingInput)
		}
		resp, err := EchoClient.EchoImplicitRouting(ctx, &EchoImplicitRoutingInput)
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
