package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/open-feature/cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func isolateConfigEnv(t *testing.T) string {
	t.Helper()
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(fakeHome, ".config"))
	t.Setenv("OPENFEATURE_CONFIG", "")
	return fakeHome
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func setupTestCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "test",
	}

	// Add some test flags
	cmd.Flags().String("output", "", "output path")
	cmd.Flags().String("package-name", "default", "package name")
	cmd.Flags().String(config.ProviderURLFlagName, "", "provider url")
	cmd.Flags().String(config.AuthTokenFlagName, "", "auth token")

	return cmd
}

// setupConfigFileForTest creates a temporary directory with a config file
// and changes the working directory to it.
func setupConfigFileForTest(t *testing.T, configContent string) {
	t.Helper()
	isolateConfigEnv(t)
	tmpDir := t.TempDir()

	configPath := filepath.Join(tmpDir, ".openfeature.yaml")
	writeTestFile(t, configPath, configContent)

	// Change to the temporary directory so the config file can be found
	t.Chdir(tmpDir)
}

func TestRootCommandIgnoresUnrelatedConfig(t *testing.T) {
	configContent := `
generate:
  output: output-from-generate
`
	setupConfigFileForTest(t, configContent)

	rootCmd := setupTestCommand()
	err := initializeConfig(rootCmd, "")

	assert.NoError(t, err)
	assert.Equal(t, "", rootCmd.Flag("output").Value.String(),
		"Root command should not get output config from unrelated sections")
}

func TestGenerateCommandGetsGenerateConfig(t *testing.T) {
	configContent := `
generate:
  output: output-from-generate
`
	setupConfigFileForTest(t, configContent)

	generateCmd := setupTestCommand()
	err := initializeConfig(generateCmd, "generate")

	assert.NoError(t, err)
	assert.Equal(t, "output-from-generate", generateCmd.Flag("output").Value.String(),
		"Generate command should get generate.output value")
}

func TestSubcommandGetsSpecificConfig(t *testing.T) {
	configContent := `
generate:
  output: output-from-generate
  go:
    output: output-from-go
    package-name: fromconfig
`
	setupConfigFileForTest(t, configContent)

	goCmd := setupTestCommand()
	err := initializeConfig(goCmd, "generate.go")

	assert.NoError(t, err)
	assert.Equal(t, "output-from-go", goCmd.Flag("output").Value.String(),
		"Go command should get generate.go.output, not generate.output")
	assert.Equal(t, "fromconfig", goCmd.Flag("package-name").Value.String(),
		"Go command should get generate.go.package-name")
}

func TestSubcommandInheritsFromParent(t *testing.T) {
	configContent := `
generate:
  output: output-from-generate
`
	setupConfigFileForTest(t, configContent)

	otherCmd := setupTestCommand()
	err := initializeConfig(otherCmd, "generate.other")

	assert.NoError(t, err)
	assert.Equal(t, "output-from-generate", otherCmd.Flag("output").Value.String(),
		"Other command should inherit generate.output when no specific config exists")
}

func TestCommandLineOverridesConfig(t *testing.T) {
	isolateConfigEnv(t)
	// Create a temporary config file
	tmpDir := t.TempDir()

	configPath := filepath.Join(tmpDir, ".openfeature.yaml")
	configContent := `
generate:
  output: output-from-config
`
	writeTestFile(t, configPath, configContent)

	// Change to the temporary directory so the config file can be found
	t.Chdir(tmpDir)

	// Set up a command with a flag value already set via command line
	cmd := setupTestCommand()
	_ = cmd.Flags().Set("output", "output-from-cmdline")

	// Initialize config
	err := initializeConfig(cmd, "generate")
	assert.NoError(t, err)

	// Command line value should take precedence
	assert.Equal(t, "output-from-cmdline", cmd.Flag("output").Value.String(),
		"Command line value should override config file")
}

func TestConfigCandidatePriorityOrder(t *testing.T) {
	candidatesInOrder := []string{
		filepath.Join(".config", "openfeature.yaml"),
		filepath.Join(".config", "openfeature", "config.yaml"),
		"openfeature.yaml",
		"openfeature.json",
		".openfeature.yaml",
		".openfeature.json",
		filepath.Join(".openfeature", "config.yaml"),
	}

	for i, winner := range candidatesInOrder {
		t.Run("prefers_"+winner, func(t *testing.T) {
			isolateConfigEnv(t)
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			// Write every lower-priority candidate first, then the higher-priority winner.
			for j := len(candidatesInOrder) - 1; j >= i; j-- {
				rel := candidatesInOrder[j]
				var content string
				if filepath.Ext(rel) == ".json" {
					content = `{"output": "` + rel + `"}`
				} else {
					content = "output: " + rel + "\n"
				}
				writeTestFile(t, filepath.Join(tmpDir, rel), content)
			}

			cmd := setupTestCommand()
			require.NoError(t, initializeConfig(cmd, ""))
			assert.Equal(t, winner, cmd.Flag("output").Value.String())
		})
	}
}

func TestParentDirectoryWalkStopsAtGitBoundary(t *testing.T) {
	t.Run("finds config in repo root from nested subdirectory", func(t *testing.T) {
		isolateConfigEnv(t)
		rootDir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(rootDir, ".git"), 0o755))
		writeTestFile(t, filepath.Join(rootDir, "openfeature.yaml"), "output: from-repo-root\n")

		subDir := filepath.Join(rootDir, "apps", "web")
		require.NoError(t, os.MkdirAll(subDir, 0o755))
		t.Chdir(subDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, ""))
		assert.Equal(t, "from-repo-root", cmd.Flag("output").Value.String())
	})

	t.Run("stops at .git directory and ignores parent config above repo", func(t *testing.T) {
		isolateConfigEnv(t)
		outerDir := t.TempDir()
		writeTestFile(t, filepath.Join(outerDir, "openfeature.yaml"), "output: above-git\n")

		repoDir := filepath.Join(outerDir, "repo")
		require.NoError(t, os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755))
		subDir := filepath.Join(repoDir, "pkg")
		require.NoError(t, os.MkdirAll(subDir, 0o755))
		t.Chdir(subDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, ""))
		assert.Equal(t, "", cmd.Flag("output").Value.String())
	})

	t.Run("stops at .git file such as git worktree", func(t *testing.T) {
		isolateConfigEnv(t)
		outerDir := t.TempDir()
		writeTestFile(t, filepath.Join(outerDir, "openfeature.yaml"), "output: above-worktree\n")

		worktreeDir := filepath.Join(outerDir, "wt")
		writeTestFile(t, filepath.Join(worktreeDir, ".git"), "gitdir: ../main/.git/worktrees/wt\n")
		t.Chdir(worktreeDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, ""))
		assert.Equal(t, "", cmd.Flag("output").Value.String())
	})
}

func TestGlobalAndLocalOverrideLayering(t *testing.T) {
	t.Run("global XDG config merged with project and local override", func(t *testing.T) {
		isolateConfigEnv(t)
		xdgDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdgDir)

		writeTestFile(t, filepath.Join(xdgDir, "openfeature", "config.yaml"), `
provider: https://global.example.com
authToken: global-token
output: global-out
`)

		projectDir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(projectDir, ".git"), 0o755))
		writeTestFile(t, filepath.Join(projectDir, "openfeature.yaml"), `
provider: https://project.example.com
output: project-out
`)
		writeTestFile(t, filepath.Join(projectDir, "openfeature.local.yaml"), `
authToken: local-secret-token
`)
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://project.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
		assert.Equal(t, "local-secret-token", cmd.Flag(config.AuthTokenFlagName).Value.String())
		assert.Equal(t, "project-out", cmd.Flag("output").Value.String())
	})

	t.Run("falls back to HOME/.config when XDG_CONFIG_HOME is unset", func(t *testing.T) {
		fakeHome := isolateConfigEnv(t)
		t.Setenv("XDG_CONFIG_HOME", "")

		writeTestFile(t, filepath.Join(fakeHome, ".config", "openfeature", "config.yaml"), `
provider: https://home-config.example.com
authToken: home-token
`)
		projectDir := t.TempDir()
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://home-config.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
		assert.Equal(t, "home-token", cmd.Flag(config.AuthTokenFlagName).Value.String())
	})

	t.Run("supports .config/openfeature.local.yaml override", func(t *testing.T) {
		isolateConfigEnv(t)
		projectDir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(projectDir, ".git"), 0o755))
		writeTestFile(t, filepath.Join(projectDir, ".config", "openfeature.yaml"), "output: from-dotconfig\n")
		writeTestFile(t, filepath.Join(projectDir, ".config", "openfeature.local.yaml"), "output: from-local\n")
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, ""))
		assert.Equal(t, "from-local", cmd.Flag("output").Value.String())
	})
}

func TestOpenFeatureConfigEnvOverride(t *testing.T) {
	t.Run("OPENFEATURE_CONFIG skips global, project, and local configs", func(t *testing.T) {
		isolateConfigEnv(t)
		xdgDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdgDir)
		writeTestFile(t, filepath.Join(xdgDir, "openfeature", "config.yaml"), "authToken: should-not-load\n")

		projectDir := t.TempDir()
		writeTestFile(t, filepath.Join(projectDir, "openfeature.yaml"), "output: project-ignored\n")
		writeTestFile(t, filepath.Join(projectDir, "openfeature.local.yaml"), "package-name: local-ignored\n")
		t.Chdir(projectDir)

		explicitPath := filepath.Join(t.TempDir(), "ci-config.yaml")
		writeTestFile(t, explicitPath, "provider: https://ci.example.com\n")
		t.Setenv("OPENFEATURE_CONFIG", explicitPath)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://ci.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
		assert.Equal(t, "", cmd.Flag(config.AuthTokenFlagName).Value.String())
		assert.Equal(t, "", cmd.Flag("output").Value.String())
		assert.Equal(t, "default", cmd.Flag("package-name").Value.String())
	})

	t.Run("CLI flags still override OPENFEATURE_CONFIG", func(t *testing.T) {
		isolateConfigEnv(t)
		t.Chdir(t.TempDir())

		explicitPath := filepath.Join(t.TempDir(), "ci-config.yaml")
		writeTestFile(t, explicitPath, "output: from-env-file\n")
		t.Setenv("OPENFEATURE_CONFIG", explicitPath)

		cmd := setupTestCommand()
		require.NoError(t, cmd.Flags().Set("output", "from-cli"))
		require.NoError(t, initializeConfig(cmd, ""))
		assert.Equal(t, "from-cli", cmd.Flag("output").Value.String())
	})

	t.Run("returns error when OPENFEATURE_CONFIG points to missing file", func(t *testing.T) {
		isolateConfigEnv(t)
		t.Chdir(t.TempDir())
		t.Setenv("OPENFEATURE_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.yaml"))

		cmd := setupTestCommand()
		err := initializeConfig(cmd, "")
		assert.Error(t, err)
	})
}

func TestConfigPrecedenceEdgeCases(t *testing.T) {
	t.Run("keeps subdirectory local override when project config is in parent directory", func(t *testing.T) {
		isolateConfigEnv(t)
		rootDir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(rootDir, ".git"), 0o755))
		writeTestFile(t, filepath.Join(rootDir, "openfeature.yaml"), "output: project-out\nprovider: https://project.example.com\n")

		subDir := filepath.Join(rootDir, "apps", "web")
		writeTestFile(t, filepath.Join(subDir, "openfeature.local.yaml"), "output: sub-local-out\n")
		t.Chdir(subDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "sub-local-out", cmd.Flag("output").Value.String())
		assert.Equal(t, "https://project.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
	})

	t.Run("global command-scoped key does not override project top-level key", func(t *testing.T) {
		isolateConfigEnv(t)
		xdgDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdgDir)
		writeTestFile(t, filepath.Join(xdgDir, "openfeature", "config.yaml"), `
pull:
  provider: https://global-pull.example.com
  authToken: global-pull-token
`)

		projectDir := t.TempDir()
		writeTestFile(t, filepath.Join(projectDir, "openfeature.yaml"), "provider: https://project.example.com\n")
		writeTestFile(t, filepath.Join(projectDir, "openfeature.local.yaml"), "authToken: local-token\n")
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://project.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
		assert.Equal(t, "local-token", cmd.Flag(config.AuthTokenFlagName).Value.String())
	})

	t.Run("normalizes alias keys per layer so project provider overrides global provider-url", func(t *testing.T) {
		isolateConfigEnv(t)
		xdgDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdgDir)
		writeTestFile(t, filepath.Join(xdgDir, "openfeature", "config.yaml"), `
provider-url: https://global.example.com
auth-token: global-token
`)

		projectDir := t.TempDir()
		writeTestFile(t, filepath.Join(projectDir, "openfeature.yaml"), "provider: https://project.example.com\n")
		writeTestFile(t, filepath.Join(projectDir, "openfeature.local.yaml"), "authToken: local-token\n")
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://project.example.com", cmd.Flag(config.ProviderURLFlagName).Value.String())
		assert.Equal(t, "local-token", cmd.Flag(config.AuthTokenFlagName).Value.String())
	})

	t.Run("explicit --flag-source-url CLI flag overrides configured provider", func(t *testing.T) {
		isolateConfigEnv(t)
		projectDir := t.TempDir()
		writeTestFile(t, filepath.Join(projectDir, ".openfeature.yaml"), "provider: https://configured.example.com\n")
		t.Chdir(projectDir)

		cmd := setupTestCommand()
		cmd.Flags().String(config.FlagSourceURLFlagName, "", "legacy url")
		require.NoError(t, cmd.Flags().Set(config.FlagSourceURLFlagName, "https://cli-legacy.example.com"))

		require.NoError(t, initializeConfig(cmd, "pull"))
		assert.Equal(t, "https://cli-legacy.example.com", config.GetFlagSourceURL(cmd))
	})
}
