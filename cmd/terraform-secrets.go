package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var terraformSecretsCmd = &cobra.Command{
	Use:   "terraform-secrets",
	Short: "Scaffold a terraform.secrets file",
	Run: func(cmd *cobra.Command, args []string) {
		// Terraform secrets scaffolding logic here
		fmt.Println("Scaffolding terraform.secrets file...")
	},
}

func scaffoldTerraformSecrets(providerName string) {

	parts := strings.Split(providerName, "/")

	scaffoldedContent := fmt.Sprintf(`API_KEY_%s = "<API_KEY>"`, parts[1])

	terraformSecrets := []byte(scaffoldedContent)
	err := os.WriteFile("terraform.tfvars", terraformSecrets, 0677)
	if err != nil {
		log.Fatalf("failed to write to file: %v", err)
	}
	log.Println("File written successfully")

}
