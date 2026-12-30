package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/open-feature/cli/internal/config"
	"github.com/open-feature/cli/internal/logger"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const openfeatureConfigEnvVar = "OPENFEATURE_CONFIG"

// projectConfigCandidates lists supported project config locations in priority order (first match wins).
var projectConfigCandidates = []string{
	filepath.Join(".config", "openfeature.yaml"),
	filepath.Join(".config", "openfeature", "config.yaml"),
	"openfeature.yaml",
	"openfeature.json",
	".openfeature.yaml",
	".openfeature.json",
	filepath.Join(".openfeature", "config.yaml"),
}

// localOverrideCandidates lists machine-local override files merged on top of project config.
var localOverrideCandidates = []string{
	"openfeature.local.yaml",
	filepath.Join(".config", "openfeature.local.yaml"),
}

var flagConfigAliases = map[string][]string{
	config.ProviderURLFlagName: {"provider", "flagSourceUrl"},
	config.AuthTokenFlagName:   {"authToken"},
}

func pathIsRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func globalConfigPath() string {
	if xdgConfigHome := os.Getenv("XDG_CONFIG_HOME"); xdgConfigHome != "" {
		return filepath.Join(xdgConfigHome, "openfeature", "config.yaml")
	}
	homeDir, err := os.UserHomeDir()
	if err != nil || homeDir == "" {
		return ""
	}
	return filepath.Join(homeDir, ".config", "openfeature", "config.yaml")
}

func firstExistingFile(dir string, candidates []string) string {
	for _, rel := range candidates {
		candidate := filepath.Join(dir, rel)
		if pathIsRegularFile(candidate) {
			return candidate
		}
	}
	return ""
}

// resolveConfigLayers returns config file paths ordered from lowest to highest precedence.
func resolveConfigLayers(startDir string) []string {
	if envConfig := os.Getenv(openfeatureConfigEnvVar); envConfig != "" {
		logger.Default.Debug(fmt.Sprintf("Using config file from %s: %s", openfeatureConfigEnvVar, envConfig))
		return []string{envConfig}
	}

	var layers []string
	if globalPath := globalConfigPath(); globalPath != "" && pathIsRegularFile(globalPath) {
		layers = append(layers, globalPath)
	}

	var projectPath string
	var localPath string
	dir := filepath.Clean(startDir)
	for {
		// Nearest local override wins when both a subdirectory and project directory define one.
		if localPath == "" {
			localPath = firstExistingFile(dir, localOverrideCandidates)
		}
		if found := firstExistingFile(dir, projectConfigCandidates); found != "" {
			projectPath = found
			break
		}

		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	if projectPath != "" {
		layers = append(layers, projectPath)
	}
	if localPath != "" {
		layers = append(layers, localPath)
	}
	return layers
}

type configLayer struct {
	path  string
	viper *viper.Viper
}

// loadConfigLayers reads discovered config files and returns them ordered from highest to lowest precedence.
func loadConfigLayers(startDir string) ([]configLayer, error) {
	paths := resolveConfigLayers(startDir)
	if len(paths) == 0 {
		logger.Default.Debug("No config file found, using defaults and environment variables")
		return nil, nil
	}

	layers := make([]configLayer, 0, len(paths))
	for _, path := range slices.Backward(paths) {
		v := viper.New()
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file %q: %w", path, err)
		}
		logger.Default.Debug(fmt.Sprintf("Loaded config file: %s", path))
		layers = append(layers, configLayer{path: path, viper: v})
	}

	return layers, nil
}

func buildFlagConfigPaths(bindPrefix, flagName string) []string {
	keyNames := make([]string, 0, 1+len(flagConfigAliases[flagName]))
	keyNames = append(keyNames, flagName)
	keyNames = append(keyNames, flagConfigAliases[flagName]...)

	var prefixes []string
	if bindPrefix != "" {
		prefixes = append(prefixes, bindPrefix)
		parts := strings.Split(bindPrefix, ".")
		for i := len(parts) - 1; i > 0; i-- {
			prefixes = append(prefixes, strings.Join(parts[:i], "."))
		}
	}

	configPaths := make([]string, 0, (len(prefixes)+1)*len(keyNames))
	for _, prefix := range prefixes {
		for _, key := range keyNames {
			configPaths = append(configPaths, prefix+"."+key)
		}
	}
	configPaths = append(configPaths, keyNames...)
	return configPaths
}

// initializeConfig reads config files (global, project, local override, or OPENFEATURE_CONFIG)
// and applies configuration values to command flags based on hierarchical priority.
func initializeConfig(cmd *cobra.Command, bindPrefix string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to determine working directory: %w", err)
	}

	layers, err := loadConfigLayers(cwd)
	if err != nil {
		return err
	}

	// Track which flags were set directly via command line
	cmdLineFlags := make(map[string]bool)
	cmd.Flags().Visit(func(f *pflag.Flag) {
		cmdLineFlags[f.Name] = true
		logger.Default.Debug(fmt.Sprintf("Flag set via command line: %s=%s", f.Name, f.Value.String()))
	})
	if cmdLineFlags[config.FlagSourceURLFlagName] {
		cmdLineFlags[config.ProviderURLFlagName] = true
	}

	// Apply configuration values, checking highest-precedence layer first before falling back
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		// Skip if flag was set on command line
		if cmdLineFlags[f.Name] {
			logger.Default.Debug(fmt.Sprintf("Skipping config for %s: already set via command line", f.Name))
			return
		}

		configPaths := buildFlagConfigPaths(bindPrefix, f.Name)
		logger.Default.Debug(fmt.Sprintf("Looking for config value for flag %s in paths: %s", f.Name, strings.Join(configPaths, ", ")))

		matched := false
		for _, layer := range layers {
			for _, path := range configPaths {
				if layer.viper.IsSet(path) {
					val := layer.viper.Get(path)
					if err := f.Value.Set(fmt.Sprintf("%v", val)); err != nil {
						logger.Default.Debug(fmt.Sprintf("Error setting flag %s from %s (%s): %v", f.Name, layer.path, path, err))
					} else {
						logger.Default.Debug(fmt.Sprintf("Set flag %s=%s from %s (%s)", f.Name, val, layer.path, path))
						matched = true
						break
					}
				}
			}
			if matched {
				break
			}
		}

		// Log the final value for the flag
		logger.Default.Debug(fmt.Sprintf("Final flag value: %s=%s", f.Name, f.Value.String()))
	})

	return nil
}
