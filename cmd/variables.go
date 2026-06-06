package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var variablesCmd = &cobra.Command{
	Use:   "variables",
	Short: "Scaffold a variables.tf file",
	Run: func(cmd *cobra.Command, args []string) {
		// Variables scaffolding logic here
		fmt.Println("Scaffolding variables.tf file...")
	},
}

func scaffoldVariables(providerName string) {

	scaffoldedContent := fmt.Sprintf(`
variable "example_variable" {
  description = "An example variable for the %s provider"
  type        = string
  default     = "example_value"
}
	`, providerName)

	variables := []byte(scaffoldedContent)
	err := os.WriteFile("variables.tf", variables, 0677)
	if err != nil {
		log.Fatalf("failed to write to file: %v", err)
	}
	log.Println("File written successfully")

}
