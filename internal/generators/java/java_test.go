package java

import (
	"testing"

	"github.com/open-feature/cli/internal/filesystem"
	"github.com/open-feature/cli/internal/flagset"
	"github.com/open-feature/cli/internal/generators"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeJavaIdent(t *testing.T) {
	t.Run("Java reserved keywords", func(t *testing.T) {
		keywords := []string{
			"_", "abstract", "assert", "boolean", "break", "byte",
			"case", "catch", "char", "class", "const", "continue",
			"default", "do", "double", "else", "enum", "extends",
			"final", "finally", "float", "for", "goto", "if",
			"implements", "import", "instanceof", "int", "interface", "long",
			"native", "new", "package", "private", "protected", "public",
			"return", "short", "static", "strictfp", "super", "switch",
			"synchronized", "this", "throw", "throws", "transient", "try",
			"void", "volatile", "while",
		}
		for _, kw := range keywords {
			assert.Equal(t, kw+"_", safeJavaIdent(kw), "keyword %q should be escaped", kw)
		}
	})

	t.Run("Java literals and yield", func(t *testing.T) {
		for _, ident := range []string{"false", "null", "true", "yield"} {
			assert.Equal(t, ident+"_", safeJavaIdent(ident), "ident %q should be escaped", ident)
		}
	})

	t.Run("java.lang.Object methods", func(t *testing.T) {
		methods := []string{
			"clone", "equals", "finalize", "getClass", "hashCode",
			"notify", "notifyAll", "toString", "wait",
		}
		for _, method := range methods {
			assert.Equal(t, method+"_", safeJavaIdent(method), "Object method %q should be escaped", method)
		}
	})

	t.Run("leading ASCII digits", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{input: "0", want: "_0"},
			{input: "1flag", want: "_1flag"},
			{input: "2faEnabled", want: "_2faEnabled"},
			{input: "9_FLAG", want: "_9_FLAG"},
		}
		for _, tc := range cases {
			assert.Equal(t, tc.want, safeJavaIdent(tc.input))
		}
	})

	t.Run("non-reserved and edge cases", func(t *testing.T) {
		unchanged := []string{
			"",
			"enableFeatureA",
			"defaultDetails",
			"hashCode2",
			"DEFAULT",
			"CLASS",
			"Default",
			"True",
			"HashCode",
			"ToString",
			"var",
			"record",
			"sealed",
			"permits",
		}
		for _, ident := range unchanged {
			assert.Equal(t, ident, safeJavaIdent(ident), "ident %q should remain unchanged", ident)
		}
	})
}

func TestJavaGenerator_ReservedIdentifiers(t *testing.T) {
	prevFS := filesystem.FileSystem()
	memFS := afero.NewMemMapFs()
	filesystem.SetFileSystem(memFS)
	t.Cleanup(func() {
		filesystem.SetFileSystem(prevFS)
	})

	fs := &flagset.Flagset{
		Flags: []flagset.Flag{
			{Key: "2fa-enabled", Type: flagset.BoolType, DefaultValue: false, Description: "Leading digit flag."},
			{Key: "class", Type: flagset.StringType, DefaultValue: "standard", Description: "Java keyword."},
			{Key: "default", Type: flagset.BoolType, DefaultValue: true, Description: "Java keyword."},
			{Key: "equals", Type: flagset.BoolType, DefaultValue: true, Description: "Object method."},
			{Key: "get_class", Type: flagset.StringType, DefaultValue: "cls", Description: "Object method."},
			{Key: "hash_code", Type: flagset.IntType, DefaultValue: 42, Description: "Object method."},
			{Key: "null", Type: flagset.StringType, DefaultValue: "none", Description: "Null literal."},
			{Key: "record", Type: flagset.BoolType, DefaultValue: true, Description: "Contextual keyword valid as method name."},
			{Key: "to_string", Type: flagset.BoolType, DefaultValue: false, Description: "Object method."},
			{Key: "true", Type: flagset.BoolType, DefaultValue: true, Description: "Boolean literal."},
			{Key: "var", Type: flagset.StringType, DefaultValue: "v", Description: "Contextual keyword valid as method name."},
			{Key: "yield", Type: flagset.BoolType, DefaultValue: false, Description: "Contextual keyword restricted in switch expressions."},
		},
	}

	gen := NewGenerator(fs)
	err := gen.Generate(&generators.Params[Params]{
		OutputPath: "out",
		Custom:     Params{JavaPackage: "com.example.flags"},
	})
	require.NoError(t, err)

	contentBytes, err := afero.ReadFile(memFS, "out/OpenFeature.java")
	require.NoError(t, err)
	content := string(contentBytes)

	// FlagKeys constants: leading digit is prefixed; uppercase keyword names remain valid Java identifiers.
	assert.Contains(t, content, `public static final String _2_FA_ENABLED = "2fa-enabled";`)
	assert.Contains(t, content, `public static final String DEFAULT = "default";`)
	assert.Contains(t, content, `public static final String CLASS = "class";`)
	assert.Contains(t, content, `public static final String HASH_CODE = "hash_code";`)

	// GeneratedClient interface methods.
	assert.Contains(t, content, "Boolean _2FaEnabled(EvaluationContext ctx);")
	assert.Contains(t, content, "FlagEvaluationDetails<Boolean> _2FaEnabledDetails(EvaluationContext ctx);")
	assert.Contains(t, content, "String class_(EvaluationContext ctx);")
	assert.Contains(t, content, "FlagEvaluationDetails<String> classDetails(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean default_(EvaluationContext ctx);")
	assert.Contains(t, content, "FlagEvaluationDetails<Boolean> defaultDetails(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean equals_(EvaluationContext ctx);")
	assert.Contains(t, content, "String getClass_(EvaluationContext ctx);")
	assert.Contains(t, content, "Integer hashCode_(EvaluationContext ctx);")
	assert.Contains(t, content, "String null_(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean record(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean toString_(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean true_(EvaluationContext ctx);")
	assert.Contains(t, content, "String var(EvaluationContext ctx);")
	assert.Contains(t, content, "Boolean yield_(EvaluationContext ctx);")

	// OpenFeatureGeneratedClient overrides preserve raw flag keys.
	assert.Contains(t, content, "public Boolean _2FaEnabled(EvaluationContext ctx) {")
	assert.Contains(t, content, `client.getBooleanValue("2fa-enabled", false, ctx)`)
	assert.Contains(t, content, "public Boolean default_(EvaluationContext ctx) {")
	assert.Contains(t, content, `client.getBooleanValue("default", true, ctx)`)
	assert.Contains(t, content, "public Integer hashCode_(EvaluationContext ctx) {")
	assert.Contains(t, content, `client.getIntegerValue("hash_code", 42, ctx)`)
	assert.Contains(t, content, "public FlagEvaluationDetails<Boolean> _2FaEnabledDetails(EvaluationContext ctx) {")
	assert.Contains(t, content, "public FlagEvaluationDetails<Boolean> defaultDetails(EvaluationContext ctx) {")
}

func TestJavaGenerator_CustomTemplateCanUseSafeJavaIdent(t *testing.T) {
	prevFS := filesystem.FileSystem()
	memFS := afero.NewMemMapFs()
	filesystem.SetFileSystem(memFS)
	t.Cleanup(func() {
		filesystem.SetFileSystem(prevFS)
	})

	customTmpl := `package {{ .Params.Custom.JavaPackage }};
public interface CustomFlags {
{{- range .Flagset.Flags }}
    String {{ .Key | ToCamel | SafeJavaIdent }}();
{{- end }}
}
`
	require.NoError(t, afero.WriteFile(memFS, "custom.tmpl", []byte(customTmpl), 0o644))

	fs := &flagset.Flagset{
		Flags: []flagset.Flag{
			{Key: "default", Type: flagset.StringType, DefaultValue: "a"},
			{Key: "hash_code", Type: flagset.StringType, DefaultValue: "b"},
			{Key: "2fa_enabled", Type: flagset.StringType, DefaultValue: "c"},
			{Key: "normal_flag", Type: flagset.StringType, DefaultValue: "d"},
		},
	}

	gen := NewGenerator(fs)
	err := gen.Generate(&generators.Params[Params]{
		OutputPath:   "out",
		TemplatePath: "custom.tmpl",
		Custom:       Params{JavaPackage: "com.example.custom"},
	})
	require.NoError(t, err)

	contentBytes, err := afero.ReadFile(memFS, "out/OpenFeature.java")
	require.NoError(t, err)
	content := string(contentBytes)

	want := `package com.example.custom;
public interface CustomFlags {
    String default_();
    String hashCode_();
    String _2FaEnabled();
    String normalFlag();
}
`
	assert.Equal(t, want, content)
}
