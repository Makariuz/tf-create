package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
    "os"
)

var rootCmd = &cobra.Command{
    Use:   "tf-create",
    Short: "tf-create is a cli tool for creating Terraform provider configurations",
    Long:  "tf-create is a cli tool for creating Terraform provider configurations. It bootstraps a Terraform provider configuration.",
    Run: func(cmd *cobra.Command, args []string) {

    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintf(os.Stderr, "Oops. An error while executing tf-create '%s'\n", err)
        os.Exit(1)
    }
}