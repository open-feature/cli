package sync

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/h2non/gock"
	syncclient "github.com/open-feature/cli/internal/api/client"
	"github.com/open-feature/cli/internal/flagset"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xeipuuv/gojsonschema"
	"go.yaml.in/yaml/v3"
)

func TestFloatFlagSyncSupport(t *testing.T) {
	t.Run("generated enum types and FlagDefaultValue support float", func(t *testing.T) {
		assert.True(t, syncclient.ManifestFlagTypeFloat.Valid())
		assert.True(t, syncclient.PostOpenfeatureV0ManifestFlagsJSONBodyTypeFloat.Valid())
		assert.True(t, syncclient.PutOpenfeatureV0ManifestFlagsKeyJSONBodyTypeFloat.Valid())

		var val syncclient.FlagDefaultValue
		require.NoError(t, val.FromFlagDefaultValue3(3.14))
		got, err := val.AsFlagDefaultValue3()
		require.NoError(t, err)
		assert.InDelta(t, 3.14, got, 1e-9)
	})

	t.Run("PullFlags parses float and integer flags", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.example.com").
			Get("/openfeature/v0/manifest").
			Reply(200).
			JSON(map[string]any{
				"flags": []map[string]any{
					{
						"key":          "discount-rate",
						"type":         "float",
						"defaultValue": 0.15,
					},
					{
						"key":          "retry-limit",
						"type":         "integer",
						"defaultValue": 3,
					},
				},
			})

		client, err := NewClient("https://api.example.com", "")
		require.NoError(t, err)

		fs, err := client.PullFlags(t.Context())
		require.NoError(t, err)
		require.Len(t, fs.Flags, 2)

		assert.Equal(t, "discount-rate", fs.Flags[0].Key)
		assert.Equal(t, flagset.FloatType, fs.Flags[0].Type)
		assert.InDelta(t, 0.15, fs.Flags[0].DefaultValue, 1e-9)

		assert.Equal(t, "retry-limit", fs.Flags[1].Key)
		assert.Equal(t, flagset.IntType, fs.Flags[1].Type)
		assert.Equal(t, float64(3), fs.Flags[1].DefaultValue)
		assert.True(t, gock.IsDone())
	})

	t.Run("PushFlags creates and updates float flags", func(t *testing.T) {
		defer gock.Off()

		var postBody map[string]any
		gock.New("https://api.example.com").
			Post("/openfeature/v0/manifest/flags").
			AddMatcher(func(req *http.Request, _ *gock.Request) (bool, error) {
				return json.NewDecoder(req.Body).Decode(&postBody) == nil, nil
			}).
			Reply(201).
			JSON(map[string]any{
				"flag": map[string]any{
					"key":          "new-float-flag",
					"type":         "float",
					"defaultValue": 2.75,
				},
				"updatedAt": "2024-03-02T09:45:03.000Z",
			})

		var putBody map[string]any
		gock.New("https://api.example.com").
			Put("/openfeature/v0/manifest/flags/existing-float-flag").
			AddMatcher(func(req *http.Request, _ *gock.Request) (bool, error) {
				return json.NewDecoder(req.Body).Decode(&putBody) == nil, nil
			}).
			Reply(200).
			JSON(map[string]any{
				"flag": map[string]any{
					"key":          "existing-float-flag",
					"type":         "float",
					"defaultValue": 1.5,
				},
				"updatedAt": "2024-03-02T09:45:03.000Z",
			})

		client, err := NewClient("https://api.example.com", "")
		require.NoError(t, err)

		localFlags := &flagset.Flagset{
			Flags: []flagset.Flag{
				{Key: "new-float-flag", Type: flagset.FloatType, DefaultValue: 2.75},
				{Key: "existing-float-flag", Type: flagset.FloatType, DefaultValue: 1.5},
			},
		}
		remoteFlags := &flagset.Flagset{
			Flags: []flagset.Flag{
				{Key: "existing-float-flag", Type: flagset.FloatType, DefaultValue: 1.25},
			},
		}

		res, err := client.PushFlags(t.Context(), localFlags, remoteFlags, false)
		require.NoError(t, err)
		require.Len(t, res.Created, 1)
		require.Len(t, res.Updated, 1)

		assert.Equal(t, "float", postBody["type"])
		assert.InDelta(t, 2.75, postBody["defaultValue"], 1e-9)
		assert.Equal(t, "float", putBody["type"])
		assert.InDelta(t, 1.5, putBody["defaultValue"], 1e-9)
		assert.True(t, gock.IsDone())
	})

	t.Run("OpenAPI FlagDefaultValue schema accepts integer, float, boolean, string, and object", func(t *testing.T) {
		rawSpec, err := os.ReadFile(filepath.Join("..", "..", "..", "api", "v0", "sync.yaml"))
		require.NoError(t, err)

		var spec struct {
			Components struct {
				Schemas map[string]any `yaml:"schemas"`
			} `yaml:"components"`
		}
		require.NoError(t, yaml.Unmarshal(rawSpec, &spec))

		defaultSchema, ok := spec.Components.Schemas["FlagDefaultValue"]
		require.True(t, ok, "FlagDefaultValue schema must exist in api/v0/sync.yaml")

		schemaLoader := gojsonschema.NewGoLoader(defaultSchema)

		validCases := []struct {
			name  string
			value any
		}{
			{name: "integer positive", value: 3},
			{name: "integer zero", value: 0},
			{name: "float fractional", value: 3.14},
			{name: "boolean", value: true},
			{name: "string", value: "variant-a"},
			{name: "object", value: map[string]any{"nested": "value"}},
		}
		for _, tc := range validCases {
			t.Run("valid/"+tc.name, func(t *testing.T) {
				result, err := gojsonschema.Validate(schemaLoader, gojsonschema.NewGoLoader(tc.value))
				require.NoError(t, err)
				assert.True(t, result.Valid(), "expected %v to be valid, got errors: %v", tc.value, result.Errors())
			})
		}

		invalidCases := []struct {
			name  string
			value any
		}{
			{name: "array", value: []any{1, 2}},
			{name: "null", value: nil},
		}
		for _, tc := range invalidCases {
			t.Run("invalid/"+tc.name, func(t *testing.T) {
				result, err := gojsonschema.Validate(schemaLoader, gojsonschema.NewGoLoader(tc.value))
				require.NoError(t, err)
				assert.False(t, result.Valid(), "expected %v to be invalid", tc.value)
			})
		}
	})
}
