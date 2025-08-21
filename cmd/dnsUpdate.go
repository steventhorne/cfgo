package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/steventhorne/cfgo/cloudflare"
)

// dnsUpdateCmd represents the dns update command
var dnsUpdateCmd = &cobra.Command{
	Use:   "update [input file]",
	Short: "A brief description of your command",
	Args:  cobra.ExactArgs(1),
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		b, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Printf("failed to update dns records: %v", err)
		}

		dyndns, err := cmd.Flags().GetBool("dyndns")
		if err != nil {
			fmt.Printf("failed to update dns records: %v", err)
		}
		cloudflare.UpdateDNSRecord(b, dyndns)
	},
}

func init() {
	dnsCmd.AddCommand(dnsUpdateCmd)

	dnsUpdateCmd.Flags().Bool("dyndns", false, "if true, updates records to point to this IP address")
}
