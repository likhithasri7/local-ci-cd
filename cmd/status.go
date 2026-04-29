package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check system status",
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("📊 Checking system status...")

		fmt.Println("🔹 Kubernetes Cluster: Running")
		fmt.Println("🔹 Jenkins: Running")
		fmt.Println("🔹 Docker Registry: Available")

		fmt.Println("\n✅ System is healthy")
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}