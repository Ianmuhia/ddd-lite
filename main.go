package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"
)

//go:embed templates/**/*.tmpl
var templates embed.FS

type Config struct {
	DomainName     string
	OutputDir      string
	WithTests      bool
	WithMessaging  bool
	WithRiver      bool
	WithCQRS       bool
	WithWorkflows  bool
	WithDecorators bool
}

type TemplateData struct {
	DomainTitle string // Capitalized for type names
	DomainLower string // Lowercase for package/file names
}

func main() {
	var cfg Config

	flag.StringVar(&cfg.DomainName, "domain", "", "Domain name (e.g., 'booking', 'User')")
	flag.StringVar(&cfg.OutputDir, "output", "./internal", "Output directory")
	flag.BoolVar(&cfg.WithTests, "with-tests", false, "Generate test files")
	flag.BoolVar(&cfg.WithMessaging, "with-messaging", false, "Generate messaging adapter (pub/sub)")
	flag.BoolVar(&cfg.WithRiver, "with-river", false, "Generate River job queue adapter")
	flag.BoolVar(&cfg.WithCQRS, "with-cqrs", false, "Generate CQRS components (commands, events, handlers)")
	flag.BoolVar(&cfg.WithWorkflows, "with-workflows", false, "Generate Temporal workflows")
	flag.BoolVar(&cfg.WithDecorators, "with-decorators", false, "Generate service decorators (permissions, audit, cache, metrics)")
	flag.Parse()

	if cfg.DomainName == "" {
		fmt.Println("Error: -domain flag is required")
		fmt.Println("\nUsage:")
		flag.PrintDefaults()
		fmt.Println("\nExample:")
		fmt.Println("  go run cmd/generate-domain/main.go -domain=booking")
		os.Exit(1)
	}

	data := TemplateData{
		DomainTitle: capitalize(cfg.DomainName),
		DomainLower: strings.ToLower(cfg.DomainName),
	}

	if err := generateDomain(cfg, data); err != nil {
		fmt.Printf("ERROR: Failed to generate domain: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSUCCESS: Generated domain '%s' in %s/%s\n",
		data.DomainLower,
		cfg.OutputDir,
		data.DomainLower,
	)
	fmt.Println("\nNext steps:")
	fmt.Printf("  1. Review generated files in %s/%s\n", cfg.OutputDir, data.DomainLower)
	fmt.Printf("  2. Customize domain entity in %s.go\n", data.DomainLower)
	fmt.Println("  3. Add domain-specific repository methods")
	fmt.Println("  4. Implement business logic in app/service.go")
	fmt.Println("  5. Wire up HTTP routes in your application")
	fmt.Println()
}

func generateDomain(cfg Config, data TemplateData) error {
	fmt.Printf("\nGenerating domain: %s\n", data.DomainTitle)
	fmt.Println(strings.Repeat("-", 50))

	// Create directory structure
	basePath := filepath.Join(cfg.OutputDir, data.DomainLower)
	dirs := []string{
		basePath, // Root domain directory
		filepath.Join(basePath, "app"),
		filepath.Join(basePath, "adapters"),
	}

	if cfg.WithCQRS {
		dirs = append(dirs, filepath.Join(basePath, "cqrs"))
	}

	fmt.Println("\nCreating directories...")
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
		fmt.Printf("  [DIR]  %s\n", dir)
	}

	// Generate files from templates
	files := map[string]string{
		"templates/domain/entity.go.tmpl":     filepath.Join(basePath, data.DomainLower+".go"),
		"templates/domain/repository.go.tmpl": filepath.Join(basePath, "repository.go"),
		"templates/domain/errors.go.tmpl":     filepath.Join(basePath, "errors.go"),
		"templates/domain/events.go.tmpl":     filepath.Join(basePath, "events.go"),
		"templates/domain/validation.go.tmpl": filepath.Join(basePath, "validation.go"),
		"templates/app/service.go.tmpl":       filepath.Join(basePath, "app", "service.go"),
		"templates/adapters/http.go.tmpl":     filepath.Join(basePath, "adapters", data.DomainLower+"_http.go"),
		"templates/adapters/postgres.go.tmpl": filepath.Join(basePath, "adapters", data.DomainLower+"_postgres.go"),
	}

	// Add optional files based on flags
	if cfg.WithTests {
		files["templates/app/service_test.go.tmpl"] = filepath.Join(basePath, "app", "service_test.go")
	}
	if cfg.WithMessaging {
		files["templates/adapters/messaging.go.tmpl"] = filepath.Join(basePath, "adapters", data.DomainLower+"_messaging.go")
	}
	if cfg.WithRiver {
		files["templates/adapters/river.go.tmpl"] = filepath.Join(basePath, "adapters", data.DomainLower+"_river.go")
	}
	if cfg.WithCQRS {
		files["templates/cqrs/commands.go.tmpl"] = filepath.Join(basePath, "cqrs", "commands.go")
		files["templates/cqrs/command_handlers.go.tmpl"] = filepath.Join(basePath, "cqrs", "command_handlers.go")
		files["templates/cqrs/events.go.tmpl"] = filepath.Join(basePath, "cqrs", "events.go")
		files["templates/cqrs/event_handlers.go.tmpl"] = filepath.Join(basePath, "cqrs", "event_handlers.go")
		files["templates/cqrs/wiring.go.tmpl"] = filepath.Join(basePath, "cqrs", "wiring.go")
	}
	if cfg.WithWorkflows {
		files["templates/adapters/temporal.go.tmpl"] = filepath.Join(basePath, "adapters", data.DomainLower+"_temporal.go")
	}
	if cfg.WithDecorators {
		files["templates/app/decorators.go.tmpl"] = filepath.Join(basePath, "app", "decorators.go")
		files["templates/app/wiring_example.go.tmpl"] = filepath.Join(basePath, "app", "wiring_example.go")
	}

	fmt.Println("\nGenerating files from templates...")
	for tmplPath, outputPath := range files {
		if err := generateFile(tmplPath, outputPath, data); err != nil {
			return fmt.Errorf("failed to generate %s: %w", outputPath, err)
		}
		// Show relative path for cleaner output
		relPath, _ := filepath.Rel(cfg.OutputDir, outputPath)
		fmt.Printf("  [FILE] %s\n", relPath)
	}

	return nil
}

func generateFile(tmplPath, outputPath string, data TemplateData) error {
	// Read template from embedded FS
	tmplContent, err := templates.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf("failed to read template %s: %w", tmplPath, err)
	}

	// Parse template
	tmpl, err := template.New(filepath.Base(tmplPath)).Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	// Execute template
	if err := tmpl.Execute(outFile, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
