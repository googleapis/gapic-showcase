// Code generated. DO NOT EDIT.

package main

import (
	"github.com/spf13/cobra"

	"fmt"

	genprotopb "github.com/googleapis/gapic-showcase/server/genproto"

	"github.com/golang/protobuf/jsonpb"

	"os"
)

var EchoRoutingTemplatesInput genprotopb.EchoRoutingTemplatesRequest

var EchoRoutingTemplatesFromFile string

func init() {
	EchoServiceCmd.AddCommand(EchoRoutingTemplatesCmd)

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesInput.Content, "content", "", "Optional. The content to be echoed by the server.")

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesInput.TrailingSlashHeader, "trailing_slash_header", "", "Optional. Field matched against...")

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesInput.ShorthandHeader, "shorthand_header", "", "Optional. Field matched against...")

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesInput.ColonVerbHeader, "colon_verb_header", "", "Optional. Field matched against...")

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesInput.DotLiteralHeader, "dot_literal_header", "", "Optional. Field matched against...")

	EchoRoutingTemplatesCmd.Flags().StringVar(&EchoRoutingTemplatesFromFile, "from_file", "", "Absolute path to JSON file containing request payload")

}

var EchoRoutingTemplatesCmd = &cobra.Command{
	Use:   "echo-routing-templates",
	Short: "This method showcases AIP-4222 `path_template`...",
	Long:  "This method showcases AIP-4222 `path_template` syntax edge cases in  explicit `google.api.routing` annotations: trailing `/` delimiters,  shorthand...",
	PreRun: func(cmd *cobra.Command, args []string) {

		if EchoRoutingTemplatesFromFile == "" {

		}

	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {

		in := os.Stdin
		if EchoRoutingTemplatesFromFile != "" {
			in, err = os.Open(EchoRoutingTemplatesFromFile)
			if err != nil {
				return err
			}
			defer in.Close()

			err = jsonpb.Unmarshal(in, &EchoRoutingTemplatesInput)
			if err != nil {
				return err
			}

		}

		if Verbose {
			printVerboseInput("Echo", "EchoRoutingTemplates", &EchoRoutingTemplatesInput)
		}
		resp, err := EchoClient.EchoRoutingTemplates(ctx, &EchoRoutingTemplatesInput)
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
