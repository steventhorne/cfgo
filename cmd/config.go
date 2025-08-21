package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/steventhorne/cfgo/util"
)

var (
	apiToken string
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure cloudflare services",
	Long: `This command configures cloudflare services by saving your
cloudflare email and api token to your machine's keyring`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("config called")

		if len(apiToken) <= 0 {
			fmt.Println("empty api token")
		}

		util.SetCredentials(apiToken)
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	configCmd.Flags().StringVarP(&apiToken, "token", "t", "", "cloudflare api token")
	configCmd.MarkFlagRequired("token")
}
