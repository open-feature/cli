package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/open-feature/cli/internal/config"
	"github.com/open-feature/cli/internal/filesystem"
	"github.com/open-feature/cli/internal/logger"
	"github.com/open-feature/cli/internal/manifest"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

const defaultInitConfigPath = "openfeature.yaml"

func GetInitCmd() *cobra.Command {
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a new project",
		Long:  "Initialize a new project for OpenFeature CLI.",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return initializeConfig(cmd, "init")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			manifestPath := config.GetManifestPath(cmd)
			override := config.GetOverride(cmd)
			explicitProviderURL := cmd.Flags().Changed(config.ProviderURLFlagName) || cmd.Flags().Changed(config.FlagSourceURLFlagName)
			providerURL := config.GetFlagSourceURL(cmd)
			configPath := config.GetConfigPath(cmd)
			disablePrompts := config.ShouldDisableInteractivePrompts(cmd)

			if err := handleManifestCreation(manifestPath, override); err != nil {
				return err
			}

			if err := handleConfigFile(configPath, providerURL, explicitProviderURL, override, disablePrompts); err != nil {
				return err
			}

			pterm.Info.Printfln("Manifest created at %s", pterm.LightWhite(manifestPath))
			logger.Default.FileCreated(manifestPath)
			logger.Default.Success("Project initialized.")
			return nil
		},
	}

	config.AddInitFlags(initCmd)
	addStabilityInfo(initCmd)

	return initCmd
}

func confirmOverride(itemType, path string) (bool, error) {
	message := fmt.Sprintf("An existing %s was found at %s. Would you like to override it?", itemType, path)
	confirmed, err := pterm.DefaultInteractiveConfirm.Show(message)
	if err != nil {
		return false, fmt.Errorf("failed to show confirmation prompt: %w", err)
	}
	pterm.Println() // blank line for readability
	return confirmed, nil
}

func handleManifestCreation(manifestPath string, override bool) error {
	exists, err := filesystem.Exists(manifestPath)
	if err != nil {
		return fmt.Errorf("failed to check if manifest exists: %w", err)
	}

	if exists && !override {
		logger.Default.Debug(fmt.Sprintf("Manifest file already exists at %s", manifestPath))
		shouldOverride, err := confirmOverride("manifest", manifestPath)
		if err != nil {
			return fmt.Errorf("failed to get user confirmation: %w", err)
		}
		if !shouldOverride {
			logger.Default.Info("No changes were made.")
			return nil
		}
		logger.Default.Debug("User confirmed override of existing manifest")
	}

	logger.Default.Info("Initializing project...")
	if err := manifest.Create(manifestPath); err != nil {
		logger.Default.Error(fmt.Sprintf("Failed to create manifest: %v", err))
		return err
	}
	return nil
}

func findExistingProjectConfigInFs() (string, error) {
	for _, candidate := range projectConfigCandidates {
		exists, err := filesystem.Exists(candidate)
		if err != nil {
			return "", fmt.Errorf("failed to check if config file %s exists: %w", candidate, err)
		}
		if exists {
			return candidate, nil
		}
	}
	return "", nil
}

func dotConfigDirExistsInFs() bool {
	info, err := filesystem.FileSystem().Stat(".config")
	return err == nil && info.IsDir()
}

func updateExistingConfigFile(targetPath, providerURL string, override, disablePrompts bool, updateMessage string) error {
	if override {
		return writeConfigFile(targetPath, providerURL, updateMessage)
	}
	if disablePrompts {
		logger.Default.Info("Configuration file was not modified.")
		return nil
	}
	shouldOverride, err := confirmOverride("configuration file", targetPath)
	if err != nil {
		return fmt.Errorf("failed to get user confirmation: %w", err)
	}
	if shouldOverride {
		return writeConfigFile(targetPath, providerURL, updateMessage)
	}
	logger.Default.Info("Configuration file was not modified.")
	return nil
}

func handleConfigFile(explicitConfigPath, providerURL string, explicitProviderURL, override, disablePrompts bool) error {
	if explicitConfigPath != "" {
		exists, err := filesystem.Exists(explicitConfigPath)
		if err != nil {
			return fmt.Errorf("failed to check if config file %s exists: %w", explicitConfigPath, err)
		}
		if !exists {
			return writeConfigFile(explicitConfigPath, providerURL, fmt.Sprintf("Creating %s configuration file", explicitConfigPath))
		}
		if !explicitProviderURL {
			return nil
		}
		return updateExistingConfigFile(
			explicitConfigPath,
			providerURL,
			override,
			disablePrompts,
			fmt.Sprintf("Updating configuration file %s", explicitConfigPath),
		)
	}

	existingPath, err := findExistingProjectConfigInFs()
	if err != nil {
		return err
	}

	if existingPath == "" {
		targetPath := defaultInitConfigPath
		if dotConfigDirExistsInFs() && !disablePrompts {
			useDotConfig, promptErr := pterm.DefaultInteractiveConfirm.Show(
				"A .config directory was found. Would you like to create .config/openfeature.yaml instead?",
			)
			if promptErr != nil {
				return fmt.Errorf("failed to get user confirmation: %w", promptErr)
			}
			pterm.Println()
			if useDotConfig {
				targetPath = filepath.Join(".config", "openfeature.yaml")
			}
		}
		return writeConfigFile(targetPath, providerURL, fmt.Sprintf("Creating %s configuration file", targetPath))
	}

	if !explicitProviderURL {
		return nil // no config update requested
	}

	return updateExistingConfigFile(
		existingPath,
		providerURL,
		override,
		disablePrompts,
		fmt.Sprintf("Updating provider URL in %s", existingPath),
	)
}

func writeConfigFile(configPath, providerURL, message string) error {
	pterm.Info.Println(message, pterm.LightWhite(providerURL))
	if strings.EqualFold(filepath.Ext(configPath), ".json") {
		content, err := getJSONConfigContent(providerURL)
		if err != nil {
			return fmt.Errorf("failed to generate JSON config: %w", err)
		}
		return filesystem.WriteFile(configPath, []byte(content))
	}
	templateContent := getConfigTemplate(providerURL)
	return filesystem.WriteFile(configPath, []byte(templateContent))
}

func getJSONConfigContent(providerURL string) (string, error) {
	cfg := map[string]string{}
	if providerURL != "" {
		cfg["provider"] = providerURL
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

type configTemplateData struct {
	ProviderURL    string
	HasProviderURL bool
}

const configTemplateText = `# OpenFeature CLI Configuration
# This file configures the OpenFeature CLI for your project.
# For full documentation, visit: https://github.com/open-feature/cli#configuration

# Global Configuration
# Path to your flag manifest file (default: "flags.json")
# manifest: "flags.json"

# URL of your flag provider for the 'pull' and 'push' commands
# Supports http://, https://, and file:// protocols (file:// only for pull)
{{if .HasProviderURL}}provider: {{.ProviderURL}}{{else}}# provider: "https://your-flag-service.com/api/flags"{{end}}

# Authentication token for remote flag providers (if required)
# authToken: "your-bearer-token"

# Enable debug logging (default: false)
# debug: false

# Disable interactive prompts (default: false)
# no-input: false

# Command-Specific Configuration
# Override global settings for specific commands

# pull:
#   provider: "https://api.example.com/flags"
#   auth-token: "pull-specific-token"
#   no-prompt: false

# push:
#   provider: "https://api.example.com/flags"
#   auth-token: "push-specific-token"
#   dry-run: false

# generate:
#   output: "generated"
#
#   # Language-specific generator options
#   go:
#     output: "go/flags"
#     package-name: "openfeature"
#
#   typescript:
#     output: "ts/flags"
#
#   csharp:
#     output: "csharp/flags"
#     namespace: "OpenFeature"
#
#   java:
#     output: "java/flags"
#     package-name: "com.example.openfeature"
`

func getConfigTemplate(providerURL string) string {
	tmpl := template.Must(template.New("config").Parse(configTemplateText))

	data := configTemplateData{
		ProviderURL:    providerURL,
		HasProviderURL: providerURL != "",
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		// Fallback to a simple template if there's an error
		return fmt.Sprintf("# Error generating config template: %v\n", err)
	}

	return buf.String()
}
