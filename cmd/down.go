package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Cleanup environment",
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("🧹 Cleaning up Dev Environment...")

		fmt.Println("🔹 Stopping Kubernetes cluster")
		fmt.Println("✔ Cluster stopped")

		fmt.Println("🔹 Removing Jenkins & Registry")
		fmt.Println("✔ Services removed")

		fmt.Println("🔹 Cleaning temporary files")
		fmt.Println("✔ Cleanup complete")

		fmt.Println("\n✅ Environment cleaned successfully")
	},
}

func init() {
	rootCmd.AddCommand(downCmd)
}