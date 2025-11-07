/*
Copyright The Helm Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/loader"
)

var dependencyConflictCmd = &cobra.Command{
	Use:   "conflict",
	Short: "Check for dependency conflicts",
	Long: `Check for dependency conflicts in a chart.

This command analyzes the chart's dependencies and their transitive dependencies
for version conflicts. It reports any conflicts found.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDependencyConflict(args)
	},
}

func init() {
	dependencyCmd.AddCommand(dependencyConflictCmd)
}

func runDependencyConflict(args []string) error {
	var chartPath string
	
	if len(args) > 0 {
		chartPath = args[0]
	} else {
		chartPath = "."
	}
	
	// Load the chart
	ch, err := loader.Load(chartPath)
	if err != nil {
		return err
	}
	
	// Check for conflicts
	conflicts, err := action.CheckDependencyConflicts(ch)
	if err != nil {
		return err
	}
	
	if len(conflicts) == 0 {
		fmt.Println("No dependency conflicts found.")
		return nil
	}
	
	fmt.Printf("Found %d dependency conflict(s):\n\n", len(conflicts))
	for _, conflict := range conflicts {
		fmt.Println(conflict)
		fmt.Println()
	}
	
	os.Exit(1)
	return nil
}