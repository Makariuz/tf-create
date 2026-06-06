package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var outputsCmd = &cobra.Command{
	Use:   "outputs",
	Short: "Scaffold a outputs.tf file",
	Run: func(cmd *cobra.Command, args []string) {
		// Outputs scaffolding logic here
		fmt.Println("Scaffolding outputs.tf file...")
	},
}

func scaffoldOutputs(providerName string) {

	scaffoldedContent := fmt.Sprintf(`
output "example_output" {
  description = "An example output for the %s provider"
  value       = var.example_variable
}
	`, providerName)

	outputs := []byte(scaffoldedContent)
	err := os.WriteFile("outputs.tf", outputs, 0677)
	if err != nil {
		log.Fatalf("failed to write to file: %v", err)
	}
	log.Println("File written successfully")

}
