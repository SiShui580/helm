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
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/cli/output"
)

const serverHelp = `
The server command starts a web server that provides API endpoints for Helm operations.

This command allows you to interact with Helm through HTTP requests, enabling integration
with other tools and front-end interfaces.
`

type serverOptions struct {
	port int
}

func newServerCmd(cfg *action.Configuration, out io.Writer) *cobra.Command {
	opts := &serverOptions{}

	cmd := &cobra.Command{
		Use:   "server",
		Short: "start a web server for Helm API",
		Long:  serverHelp,
		RunE: func(_ *cobra.Command, args []string) error {
			return runServer(cfg, opts, out)
		},
	}

	f := cmd.Flags()
	f.IntVarP(&opts.port, "port", "p", 8080, "port to listen on")

	return cmd
}

func runServer(cfg *action.Configuration, opts *serverOptions, out io.Writer) error {
	// Set up HTTP routes
	http.HandleFunc("/api/rollback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Method not allowed")
			return
		}

		// Parse request parameters
		releaseName := r.FormValue("release")
		versionStr := r.FormValue("version")
		if releaseName == "" || versionStr == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Missing required parameters: release and version")
			return
		}

		version, err := strconv.Atoi(versionStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Invalid version: %v", err)
			return
		}

		// Execute rollback
		client := action.NewRollback(cfg)
		client.Version = version
		if err := client.Run(releaseName); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Rollback failed: %v", err)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Rollback successful for release %s to version %d", releaseName, version)
	})

	// Chart test endpoint
	http.HandleFunc("/api/chart/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Method not allowed")
			return
		}

		// Parse request parameters
		chartPath := r.FormValue("chartPath")
		if chartPath == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Missing required parameter: chartPath")
			return
		}

		// Execute chart linting
		client := action.NewLint()
		result := client.Run([]string{chartPath}, nil)
		if len(result.Errors) > 0 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Chart linting failed: %v", result.Errors)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Chart linting successful. Found %d warnings/errors", len(result.Messages))
	})

	// Add more API endpoints here...

	// Start server
	addr := fmt.Sprintf(":%d", opts.port)
	fmt.Fprintf(out, "Starting Helm server on %s\n", addr)
	fmt.Fprintf(out, "API endpoints available at http://localhost%s/api/\n", addr)
	fmt.Fprintln(out, "Press Ctrl+C to stop the server")

	return http.ListenAndServe(addr, nil)
}