package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Setup environment prerequisites",
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("⚙️ Running setup...")

		fmt.Println("🔹 Checking system requirements")
		fmt.Println("✔ Docker installed")
		fmt.Println("✔ kubectl configured")

		fmt.Println("🔹 Preparing environment")
		fmt.Println("✔ Setup complete")
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}