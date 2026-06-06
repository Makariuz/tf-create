package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var providerCmd = &cobra.Command{
	Use:   "provider [namespace/provider]",
	Short: "Scaffold a provider.tf file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		providerName := args[0]
		scaffoldProvider(providerName)
	},
}

func scaffoldProvider(providerName string) {

	latestVersion := getLatestVersion(providerName)
	providerShortName := providerName[strings.LastIndex(providerName, "/")+1:]

	scaffoldedContent := fmt.Sprintf(`
terraform {
  required_providers {
    %s = {
      source  = "%s"
      version = "%s"
    }
  }
}
  provider "%s" {
    # Configuration options
  }
	`, providerShortName, providerName, latestVersion, providerShortName)

	provider := []byte(scaffoldedContent)
	err := os.WriteFile("provider.tf", provider, 0677)
	if err != nil {
		log.Fatalf("failed to write to file: %v", err)
	}
	log.Println("File written successfully")

}
