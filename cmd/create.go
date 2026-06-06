package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new Terraform configuration",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		providerName := args[0] // "hetznercloud/hcloud" lands here
		// Creation logic here
		fmt.Println("Creating new Terraform configuration...")
		scaffoldProvider(providerName)
		scaffoldVariables(providerName)
		scaffoldOutputs(providerName)
		scaffoldTerraformSecrets(providerName)

	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
