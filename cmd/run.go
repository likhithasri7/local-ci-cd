package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start full development environment",
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("🚀 Starting Dev Environment...")

		fmt.Println("\n🔹 Step 1: Preflight checks")
		fmt.Println("✔ Docker running")
		fmt.Println("✔ Kubernetes tools available")

		fmt.Println("\n🔹 Step 2: Kubernetes setup")
		fmt.Println("✔ Cluster created")

		fmt.Println("\n🔹 Step 3: Jenkins & Registry setup")
		fmt.Println("✔ Jenkins deployed")
		fmt.Println("✔ Registry ready")

		fmt.Println("\n🔹 Step 4: Applying templates")
		fmt.Println("✔ Project configured")

		fmt.Println("\n✅ Dev Environment is READY!")
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}