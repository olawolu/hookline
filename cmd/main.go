package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-resty/resty/v2"
	"github.com/spf13/cobra"
)

var (
	specPath  string
	credsPath string
	baseUrl   string
	verbose   bool
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "hookline",
		Short: "Hookline is a lightweight API testing tool powered by OpenAPI specs.",
		Long:  `A tactical CLI tool to automate API testing by feeding it an OpenAPI specification and a credentials file.`,
		Run:   runHookline,
	}

	rootCmd.Flags().StringVarP(&specPath, "spec", "s", "", "Path to the OpenAPI specification (YAML or JSON)")
	rootCmd.Flags().StringVarP(&credsPath, "creds", "c", "", "Path to the credentials JSON file")
	rootCmd.Flags().StringVarP(&baseUrl, "url", "u", "", "Override the base URL defined in the spec")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show response body on failure")

	rootCmd.MarkFlagRequired("spec")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func runHookline(cmd *cobra.Command, args []string) {
	// 1. Load Spec
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(specPath)
	if err != nil {
		log.Fatalf("Error loading spec: %v", err)
	}

	// 2. Load Credentials (optional)
	var creds map[string]string
	if credsPath != "" {
		credsFile, err := os.ReadFile(credsPath)
		if err != nil {
			log.Fatalf("Error reading credentials: %v", err)
		}
		if err := json.Unmarshal(credsFile, &creds); err != nil {
			log.Fatalf("Error parsing credentials JSON: %v", err)
		}
	}

	// 3. Determine Base URL
	finalUrl := baseUrl
	if finalUrl == "" && len(doc.Servers) > 0 {
		finalUrl = doc.Servers[0].URL
	}
	if finalUrl == "" {
		finalUrl = "http://localhost:8080" // Default fallback
	}

	fmt.Printf("🪝 Hookline starting... \n")
	fmt.Printf("📍 Target: %s\n", finalUrl)
	fmt.Printf("📄 Spec:   %s\n\n", specPath)

	client := resty.New().SetBaseURL(finalUrl)

	// 4. Iterate Paths
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			fmt.Printf("Testing %-7s %s...", method, path)

			req := client.R()

			// Apply Auth if required
			applyAuth(req, operation.Security, doc.Components.SecuritySchemes, creds)

			// Simple Request Body handling (MVP: just send an empty object or some basic data)
			if operation.RequestBody != nil {
				req.SetHeader("Content-Type", "application/json")
				req.SetBody(map[string]interface{}{}) // MVP: Empty object
			}

			resp, err := req.Execute(method, path)
			if err != nil {
				fmt.Printf(" ❌ Error: %v\n", err)
				continue
			}

			if resp.IsSuccess() {
				fmt.Printf(" ✅ [%d]\n", resp.StatusCode())
			} else {
				fmt.Printf(" ⚠️  [%d]\n", resp.StatusCode())
				if verbose {
					fmt.Printf("Response: %s\n", resp.String())
				}
			}
		}
	}
}

func applyAuth(req *resty.Request, security *openapi3.SecurityRequirements, schemes openapi3.SecuritySchemes, creds map[string]string) {
	if security == nil || creds == nil {
		return
	}

	for _, requirement := range *security {
		for name := range requirement {
			schemeRef, ok := schemes[name]
			if !ok {
				continue
			}
			scheme := schemeRef.Value
			val, ok := creds[name]
			if !ok {
				continue
			}

			switch scheme.Type {
			case "apiKey":
				if scheme.In == "header" {
					req.SetHeader(scheme.Name, val)
				} else if scheme.In == "query" {
					req.SetQueryParam(scheme.Name, val)
				}
			case "http":
				if scheme.Scheme == "bearer" {
					req.SetAuthToken(val)
				} else if scheme.Scheme == "basic" {
					// Expecting val to be "user:pass"
					req.SetHeader("Authorization", "Basic "+val)
				}
			}
		}
	}
}
