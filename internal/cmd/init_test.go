package cmd

import (
	"path/filepath"
	"testing"

	"github.com/open-feature/cli/internal/config"
	"github.com/open-feature/cli/internal/filesystem"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitCmd(t *testing.T) {
	fs := afero.NewMemMapFs()
	filesystem.SetFileSystem(fs)
	t.Cleanup(func() { filesystem.SetFileSystem(afero.NewOsFs()) })
	outputFile := "flags-test.json"
	cmd := GetInitCmd()
	// global flag exists on root only.
	config.AddRootFlags(cmd)

	cmd.SetArgs([]string{
		"-m",
		outputFile,
	})
	err := cmd.Execute()
	if err != nil {
		t.Error(err)
	}
	compareOutput(t, "testdata/success_init.golden", outputFile, fs)

	exists, err := afero.Exists(fs, "openfeature.yaml")
	require.NoError(t, err)
	assert.True(t, exists, "init should default to creating openfeature.yaml")
}

func TestInitCmdConfigFlagAndDiscovery(t *testing.T) {
	t.Run("creates config at explicit --config yaml path", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		filesystem.SetFileSystem(fs)
		t.Cleanup(func() { filesystem.SetFileSystem(afero.NewOsFs()) })

		cmd := GetInitCmd()
		config.AddRootFlags(cmd)
		cmd.SetArgs([]string{
			"--config", ".config/openfeature.yaml",
			"--provider-url", "https://example.com/flags",
		})
		require.NoError(t, cmd.Execute())

		content, err := afero.ReadFile(fs, ".config/openfeature.yaml")
		require.NoError(t, err)
		assert.Contains(t, string(content), "provider: https://example.com/flags")

		defaultExists, err := afero.Exists(fs, "openfeature.yaml")
		require.NoError(t, err)
		assert.False(t, defaultExists)
	})

	t.Run("creates valid json when --config ends with .json", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		filesystem.SetFileSystem(fs)
		t.Cleanup(func() { filesystem.SetFileSystem(afero.NewOsFs()) })

		cmd := GetInitCmd()
		config.AddRootFlags(cmd)
		cmd.SetArgs([]string{
			"--config", "openfeature.json",
			"--provider-url", "https://example.com/flags",
		})
		require.NoError(t, cmd.Execute())

		content, err := afero.ReadFile(fs, "openfeature.json")
		require.NoError(t, err)
		assert.JSONEq(t, `{"provider":"https://example.com/flags"}`, string(content))
	})

	t.Run("recognizes existing supported config file before creating openfeature.yaml", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		filesystem.SetFileSystem(fs)
		t.Cleanup(func() { filesystem.SetFileSystem(afero.NewOsFs()) })

		require.NoError(t, afero.WriteFile(fs, ".openfeature.yaml", []byte("provider: https://old.example.com\n"), 0o644))

		cmd := GetInitCmd()
		config.AddRootFlags(cmd)
		cmd.SetArgs([]string{
			"--override",
			"--provider-url", "https://new.example.com/flags",
		})
		require.NoError(t, cmd.Execute())

		updated, err := afero.ReadFile(fs, ".openfeature.yaml")
		require.NoError(t, err)
		assert.Contains(t, string(updated), "provider: https://new.example.com/flags")

		newDefaultExists, err := afero.Exists(fs, "openfeature.yaml")
		require.NoError(t, err)
		assert.False(t, newDefaultExists)
	})

	t.Run("init --override preserves existing config when no provider URL flag is passed", func(t *testing.T) {
		isolateConfigEnv(t)
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		original := "provider: https://existing.example.com/flags\nauthToken: keep-me\ngenerate:\n  output: custom-out\n"
		writeTestFile(t, filepath.Join(tmpDir, ".openfeature.yaml"), original)

		fs := afero.NewMemMapFs()
		filesystem.SetFileSystem(fs)
		t.Cleanup(func() { filesystem.SetFileSystem(afero.NewOsFs()) })
		require.NoError(t, afero.WriteFile(fs, ".openfeature.yaml", []byte(original), 0o644))

		cmd := GetInitCmd()
		config.AddRootFlags(cmd)
		cmd.SetArgs([]string{"--override"})
		require.NoError(t, cmd.Execute())

		after, err := afero.ReadFile(fs, ".openfeature.yaml")
		require.NoError(t, err)
		assert.Equal(t, original, string(after))
	})
}
