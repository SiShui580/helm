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
	"path/filepath"

	"github.com/spf13/cobra"

	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/chartutil"
)

var chartGenerateCmd = &cobra.Command{
	Use:   "generate [CHARTNAME]",
	Short: "Generate a Chart template",
	Long: `Generate a Chart template with basic structure.

This command creates a new Chart directory with the required files and directories.
It provides a starting point for creating a new Chart.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("Please provide a chart name")
		}
		return runChartGenerate(args[0])
	},
}

func init() {
	rootCmd.AddCommand(chartGenerateCmd)
}

func runChartGenerate(chartName string) error {
	// Create chart directory
	chartDir := filepath.Join(chartName)
	if err := os.MkdirAll(chartDir, 0755); err != nil {
		return err
	}
	
	// Create charts directory
	chartsDir := filepath.Join(chartDir, "charts")
	if err := os.MkdirAll(chartsDir, 0755); err != nil {
		return err
	}
	
	// Create templates directory
	templatesDir := filepath.Join(chartDir, "templates")
	if err := os.MkdirAll(templatesDir, 0755); err != nil {
		return err
	}
	
	// Create Chart.yaml
	chartYamlContent := fmt.Sprintf(`apiVersion: v2
name: %s
description: A Helm chart for Kubernetes
version: 0.1.0
appVersion: "1.16.0"
`, chartName)
	
	chartYamlPath := filepath.Join(chartDir, "Chart.yaml")
	if err := os.WriteFile(chartYamlPath, []byte(chartYamlContent), 0644); err != nil {
		return err
	}
	
	// Create values.yaml
	valuesYamlContent := `# Default values for %s.
# This is a YAML-formatted file.
# Declare variables to be passed into your templates.

replicaCount: 1

image:
  repository: nginx
  pullPolicy: IfNotPresent
  # Overrides the image tag whose default is the chart appVersion.
  tag: ""

imagePullSecrets: []
nameOverride: ""
fullnameOverride: ""

podAnnotations: {}

podSecurityContext: {}
  # fsGroup: 2000

securityContext: {}
  # capabilities:
  #   drop:
  #   - ALL
  # readOnlyRootFilesystem: true
  # runAsNonRoot: true
  # runAsUser: 1000

resources: {}
  # We usually recommend not to specify default resources and to leave this as a conscious
  # choice for the user. This also increases chances charts run on environments with little
  # resources, such as Minikube. If you do want to specify resources, uncomment the following
  # lines, adjust them as necessary, and remove the curly braces after 'resources:'.
  # limits:
  #   cpu: 100m
  #   memory: 128Mi
  # requests:
  #   cpu: 100m
  #   memory: 128Mi

nodeSelector: {}
	tolerations: []

affinity: {}
`, chartName
	
	valuesYamlPath := filepath.Join(chartDir, "values.yaml")
	if err := os.WriteFile(valuesYamlPath, []byte(valuesYamlContent), 0644); err != nil {
		return err
	}
	
	// Create .helmignore
	helmignoreContent := `# Patterns to ignore when building packages.
# This supports shell glob matching, relative path matching, and
# negation (prefixed with !). Only one pattern per line.
.DS_Store
# Common VCS dirs
.git/
.gitignore
.bzr/
.bzrignore
.hg/
.hgignore
.svn/
# Common backup files
*.swp
*.bak
*.tmp
*.orig
*~
# Various IDEs
.idea/
.vscode/
*.sublime-project
*.sublime-workspace
# OS metadata
.DS_Store
Thumbs.db
# Testing
charts/
crds/
*.tgz
# Production
*.lock
# Misc
*.local
.cache/
`
	
	helmignorePath := filepath.Join(chartDir, ".helmignore")
	if err := os.WriteFile(helmignorePath, []byte(helmignoreContent), 0644); err != nil {
		return err
	}
	
	// Create templates/NOTES.txt
	notesContent := `{{- define "%s.notes" -}}
1. Get the application URL by running these commands:
{{- if .Values.service.type == "LoadBalancer" }}
  NOTE: It may take a few minutes for the LoadBalancer IP to be available.
  You can watch the status of by running 'kubectl get --namespace {{ .Release.Namespace }} svc -w {{ include "%s.fullname" . }}'
  export SERVICE_IP=$(kubectl get svc --namespace {{ .Release.Namespace }} {{ include "%s.fullname" . }} --template "{{ range (index .status.loadBalancer.ingress 0) }}{{ . }}{{ end }}")
  echo http://$SERVICE_IP:{{ .Values.service.port }}
{{- else if .Values.service.type == "ClusterIP" }}
  export POD_NAME=$(kubectl get pods --namespace {{ .Release.Namespace }} -l "app.kubernetes.io/name={{ include "%s.name" . }},app.kubernetes.io/instance={{ .Release.Name }}" -o jsonpath="{.items[0].metadata.name}")
  export CONTAINER_PORT=$(kubectl get pod --namespace {{ .Release.Namespace }} $POD_NAME -o jsonpath="{.spec.containers[0].ports[0].containerPort}")
  echo "Visit http://127.0.0.1:$CONTAINER_PORT to use your application"
  kubectl --namespace {{ .Release.Namespace }} port-forward $POD_NAME 8080:$CONTAINER_PORT
{{- end }}
{{- end }}
`, chartName, chartName, chartName, chartName
	
	notesPath := filepath.Join(templatesDir, "NOTES.txt")
	if err := os.WriteFile(notesPath, []byte(notesContent), 0644); err != nil {
		return err
	}
	
	// Create templates/deployment.yaml
	deploymentContent := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "%s.fullname" . }}
  labels:
    {{- include "%s.labels" . | nindent 4 }}
spec:
{{- if not .Values.autoscaling.enabled }}
  replicas: {{ .Values.replicaCount }}
{{- end }}
  selector:
    matchLabels:
      {{- include "%s.selectorLabels" . | nindent 6 }}
  template:
    metadata:
{{- with .Values.podAnnotations }}
      annotations:
        {{- toYaml . | nindent 8 }}
{{- end }}
      labels:
        {{- include "%s.selectorLabels" . | nindent 8 }}
    spec:
{{- with .Values.imagePullSecrets }}
      imagePullSecrets:
        {{- toYaml . | nindent 8 }}
{{- end }}
      serviceAccountName: {{ include "%s.serviceAccountName" . }}
      securityContext:
        {{- toYaml .Values.podSecurityContext | nindent 8 }}
      containers:
        - name: {{ .Chart.Name }}
          securityContext:
            {{- toYaml .Values.securityContext | nindent 12 }}
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          ports:
            - name: http
              containerPort: 80
              protocol: TCP
          livenessProbe:
            httpGet:
              path: /
              port: http
          readinessProbe:
            httpGet:
              path: /
              port: http
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
{{- with .Values.volumeMounts }}
          volumeMounts:
            {{- toYaml . | nindent 12 }}
{{- end }}
{{- with .Values.volumes }}
      volumes:
        {{- toYaml . | nindent 8 }}
{{- end }}
{{- with .Values.nodeSelector }}
      nodeSelector:
        {{- toYaml . | nindent 8 }}
{{- end }}
{{- with .Values.affinity }}
      affinity:
        {{- toYaml . | nindent 8 }}
{{- end }}
{{- with .Values.tolerations }}
      tolerations:
        {{- toYaml . | nindent 8 }}
{{- end }}
`, chartName, chartName, chartName, chartName, chartName
	
	deploymentPath := filepath.Join(templatesDir, "deployment.yaml")
	if err := os.WriteFile(deploymentPath, []byte(deploymentContent), 0644); err != nil {
		return err
	}
	
	// Create templates/service.yaml
	serviceContent := `apiVersion: v1
kind: Service
metadata:
  name: {{ include "%s.fullname" . }}
  labels:
    {{- include "%s.labels" . | nindent 4 }}
spec:
  type: {{ .Values.service.type }}
  ports:
    - port: {{ .Values.service.port }}
      targetPort: http
      protocol: TCP
      name: http
  selector:
    {{- include "%s.selectorLabels" . | nindent 4 }}
`, chartName, chartName, chartName
	
	servicePath := filepath.Join(templatesDir, "service.yaml")
	if err := os.WriteFile(servicePath, []byte(serviceContent), 0644); err != nil {
		return err
	}
	
	// Create templates/_helpers.tpl
	helpersContent := `{{/*
Expand the name of the chart.
*/}}
{{- define "%s.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "%s.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%%s-%%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "%s.chart" -}}
{{- printf "%%s-%%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "%s.labels" -}}
helm.sh/chart: {{ include "%s.chart" . }}
{{ include "%s.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "%s.selectorLabels" -}}
app.kubernetes.io/name: {{ include "%s.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "%s.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "%s.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}
`, chartName, chartName, chartName, chartName, chartName, chartName, chartName, chartName, chartName, chartName
	
	helpersPath := filepath.Join(templatesDir, "_helpers.tpl")
	if err := os.WriteFile(helpersPath, []byte(helpersContent), 0644); err != nil {
		return err
	}
	
	fmt.Printf("Chart template %q generated successfully.
", chartName)
	fmt.Printf("To edit this chart, run: cd %s\n", chartDir)
	return nil
}