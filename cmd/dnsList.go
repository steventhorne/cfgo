package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/steventhorne/cfgo/cloudflare"
)

// dnsListCmd represents the dns list command
var dnsListCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		output, err := cloudflare.GetDNSRecords()
		if err != nil {
			fmt.Printf("failed to get dns records: %v\n", err)
		}

		outputFlag, err := cmd.Flags().GetString("output")
		if err != nil || outputFlag == "" {
			fmt.Println(output)
		}

		os.WriteFile(outputFlag, []byte(output), 0644)
	},
}

func init() {
	dnsCmd.AddCommand(dnsListCmd)

	dnsListCmd.Flags().StringP("output", "o", "", "if defined, saves the output to a file")
}
