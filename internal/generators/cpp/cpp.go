package cpp

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
	"github.com/open-feature/cli/internal/flagset"
	"github.com/open-feature/cli/internal/generators"
)

type CppGenerator struct {
	generators.CommonGenerator
}

type Params struct {
	Namespace    string
	CppNamespace string
}

//go:embed cpp.tmpl
var cppTmpl string

// OpenFeatureType maps FlagType to the corresponding C++ type name.
func OpenFeatureType(t flagset.FlagType) string {
	switch t {
	case flagset.BoolType:
		return "bool"
	case flagset.StringType:
		return "std::string"
	case flagset.IntType:
		return "int64_t"
	case flagset.FloatType:
		return "double"
	case flagset.ObjectType:
		return "openfeature::Value"
	default:
		return ""
	}
}

// OpenFeatureMethodType maps FlagType to the method name type segment.
func OpenFeatureMethodType(t flagset.FlagType) string {
	switch t {
	case flagset.BoolType:
		return "Boolean"
	case flagset.StringType:
		return "String"
	case flagset.IntType:
		return "Integer"
	case flagset.FloatType:
		return "Double"
	case flagset.ObjectType:
		return "Object"
	default:
		return ""
	}
}

// QuoteCppString formats s as a C++ string literal using fixed-width octal
// escapes for non-printable bytes so following characters cannot be consumed by
// greedy hexadecimal escapes.
func QuoteCppString(s string) string {
	var builder strings.Builder
	builder.Grow(len(s) + 2)
	builder.WriteByte('"')
	for i := range len(s) {
		b := s[i]
		switch b {
		case '"':
			builder.WriteString(`\"`)
		case '\\':
			builder.WriteString(`\\`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if b >= 0x20 && b <= 0x7e {
				builder.WriteByte(b)
			} else {
				fmt.Fprintf(&builder, "\\%03o", b)
			}
		}
	}
	builder.WriteByte('"')
	return builder.String()
}

// FormatComment prefixes every line of text with prefix so multiline strings
// remain safely inside C++ line comments, and appends a trailing comment guard
// on any line ending in a backslash to prevent C++ phase-2 line splicing and
// -Wcomment warnings.
func FormatComment(prefix, text string) string {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	for i, line := range lines {
		if trimmed := strings.TrimRight(line, " \t\v\f"); strings.HasSuffix(trimmed, `\`) {
			lines[i] = prefix + trimmed + " //"
		} else {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

func isValidCppIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i := range len(name) {
		c := name[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLetter && c != '_' {
				return false
			}
		} else if !isLetter && !isDigit && c != '_' {
			return false
		}
	}
	if strings.Contains(name, "__") {
		return false
	}
	if len(name) >= 2 && name[0] == '_' && name[1] >= 'A' && name[1] <= 'Z' {
		return false
	}
	return true
}

func containsNulByte(value any) bool {
	switch val := value.(type) {
	case string:
		return strings.ContainsRune(val, 0)
	case map[string]any:
		for k, v := range val {
			if strings.ContainsRune(k, 0) || containsNulByte(v) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(val, containsNulByte)
	}
	return false
}

func int64Value(value any) (int64, error) {
	switch v := value.(type) {
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case uint8:
		return int64(v), nil
	case uint16:
		return int64(v), nil
	case uint32:
		return int64(v), nil
	case uint:
		if uint64(v) > math.MaxInt64 {
			return 0, fmt.Errorf("value %d exceeds int64 range", v)
		}
		return int64(v), nil
	case uint64:
		if v > math.MaxInt64 {
			return 0, fmt.Errorf("value %d exceeds int64 range", v)
		}
		return int64(v), nil
	case float32:
		return floatToInt64(float64(v))
	case float64:
		return floatToInt64(v)
	default:
		return 0, fmt.Errorf("unsupported integer type %T", value)
	}
}

func floatToInt64(f float64) (int64, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("non-finite float %v", f)
	}
	if math.Trunc(f) != f {
		return 0, fmt.Errorf("non-integral float %v", f)
	}
	if f < -0x1p63 || f >= 0x1p63 {
		return 0, fmt.Errorf("value %v outside int64 range", f)
	}
	return int64(f), nil
}

func formatInt64Literal(v int64) string {
	if v == math.MinInt64 {
		return "std::numeric_limits<int64_t>::min()"
	}
	return strconv.FormatInt(v, 10)
}

func validateFlagset(fs *flagset.Flagset) error {
	if fs == nil {
		return nil
	}
	for _, flag := range fs.Flags {
		if strings.ContainsRune(flag.Key, 0) {
			return fmt.Errorf("flag key %q contains an embedded NUL byte", flag.Key)
		}
		constName := strcase.ToScreamingSnake(flag.Key)
		methodName := strcase.ToCamel(flag.Key)
		if !isValidCppIdentifier(constName) || !isValidCppIdentifier(methodName) {
			return fmt.Errorf("flag key %q does not produce valid C++ identifiers (constant %q, method %q)", flag.Key, constName, methodName)
		}
		if methodName == "GeneratedClient" {
			return fmt.Errorf("flag key %q produces method name %q which collides with the GeneratedClient class", flag.Key, methodName)
		}
		if constName == "NULL" {
			return fmt.Errorf("flag key %q produces constant name %q which collides with the C++ NULL macro", flag.Key, constName)
		}
		switch flag.Type {
		case flagset.IntType:
			if _, err := int64Value(flag.DefaultValue); err != nil {
				return fmt.Errorf("flag %q default value %v is not a valid int64: %w", flag.Key, flag.DefaultValue, err)
			}
		case flagset.StringType:
			if strings.ContainsRune(fmt.Sprintf("%v", flag.DefaultValue), 0) {
				return fmt.Errorf("flag %q default value contains an embedded NUL byte", flag.Key)
			}
		case flagset.ObjectType:
			if containsNulByte(flag.DefaultValue) {
				return fmt.Errorf("flag %q default value contains an embedded NUL byte", flag.Key)
			}
		}
	}
	return nil
}

// FormatDefaultValue formats flag default values into valid C++ literals.
func FormatDefaultValue(flag flagset.Flag) string {
	switch flag.Type {
	case flagset.StringType:
		return QuoteCppString(fmt.Sprintf("%v", flag.DefaultValue))
	case flagset.BoolType:
		if flag.DefaultValue == true {
			return "true"
		}
		return "false"
	case flagset.IntType:
		if n, err := int64Value(flag.DefaultValue); err == nil {
			return formatInt64Literal(n)
		}
		return fmt.Sprintf("%v", flag.DefaultValue)
	case flagset.FloatType:
		if f, ok := flag.DefaultValue.(float64); ok && (math.IsNaN(f) || math.IsInf(f, 0)) {
			return formatNonFiniteDouble(f)
		}
		if f, ok := flag.DefaultValue.(float32); ok && (math.IsNaN(float64(f)) || math.IsInf(float64(f), 0)) {
			return formatNonFiniteDouble(float64(f))
		}
		valStr := fmt.Sprintf("%v", flag.DefaultValue)
		if !strings.Contains(valStr, ".") && !strings.ContainsAny(valStr, "eE") {
			valStr += ".0"
		}
		return valStr
	case flagset.ObjectType:
		return ToValueLiteral(flag.DefaultValue)
	default:
		return fmt.Sprintf("%v", flag.DefaultValue)
	}
}

func formatNonFiniteDouble(f float64) string {
	switch {
	case math.IsNaN(f):
		return "std::numeric_limits<double>::quiet_NaN()"
	case math.IsInf(f, 1):
		return "std::numeric_limits<double>::infinity()"
	default:
		return "-std::numeric_limits<double>::infinity()"
	}
}

// ToValueLiteral recursively formats values into C++ openfeature::Value initializers.
func ToValueLiteral(value any) string {
	switch val := value.(type) {
	case nil:
		return "openfeature::Value()"
	case bool:
		return fmt.Sprintf("openfeature::Value(%t)", val)
	case string:
		return fmt.Sprintf("openfeature::Value(std::string(%s))", QuoteCppString(val))
	case int, int8, int16, int32, int64, uint8, uint16, uint32:
		if n, err := int64Value(val); err == nil {
			return fmt.Sprintf("openfeature::Value(static_cast<int64_t>(%s))", formatInt64Literal(n))
		}
		return "openfeature::Value()"
	case uint:
		if uint64(val) <= math.MaxInt64 {
			return fmt.Sprintf("openfeature::Value(static_cast<int64_t>(%s))", formatInt64Literal(int64(val)))
		}
		return floatToValueLiteral(float64(val))
	case uint64:
		if val <= math.MaxInt64 {
			return fmt.Sprintf("openfeature::Value(static_cast<int64_t>(%s))", formatInt64Literal(int64(val)))
		}
		return floatToValueLiteral(float64(val))
	case float32:
		return floatToValueLiteral(float64(val))
	case float64:
		return floatToValueLiteral(val)
	case map[string]any:
		return mapToValueLiteral(val)
	case []any:
		return sliceToValueLiteral(val)
	default:
		return "openfeature::Value()"
	}
}

func floatToValueLiteral(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return fmt.Sprintf("openfeature::Value(%s)", formatNonFiniteDouble(f))
	}
	if n, err := floatToInt64(f); err == nil {
		return fmt.Sprintf("openfeature::Value(static_cast<int64_t>(%s))", formatInt64Literal(n))
	}
	return fmt.Sprintf("openfeature::Value(static_cast<double>(%v))", f)
}

func mapToValueLiteral(m map[string]any) string {
	keys := slices.Sorted(maps.Keys(m))
	var builder strings.Builder
	builder.WriteString("openfeature::Value(std::map<std::string, openfeature::Value>{")
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(", ")
		}
		fmt.Fprintf(&builder, "{%s, %s}", QuoteCppString(k), ToValueLiteral(m[k]))
	}
	builder.WriteString("})")
	return builder.String()
}

func sliceToValueLiteral(s []any) string {
	var builder strings.Builder
	builder.WriteString("openfeature::Value(std::vector<openfeature::Value>{")
	for i, elem := range s {
		if i > 0 {
			builder.WriteString(", ")
		}
		builder.WriteString(ToValueLiteral(elem))
	}
	builder.WriteString("})")
	return builder.String()
}

func (g *CppGenerator) Generate(params *generators.Params[Params]) error {
	if err := validateFlagset(g.Flagset); err != nil {
		return err
	}

	funcs := template.FuncMap{
		"CppQuote":      QuoteCppString,
		"FormatComment": FormatComment,
		"OpenFeatureType": func(t flagset.FlagType) (string, error) {
			mapped := OpenFeatureType(t)
			if mapped == "" {
				return "", fmt.Errorf("unsupported flag type: %v", t)
			}
			return mapped, nil
		},
		"OpenFeatureMethodType": func(t flagset.FlagType) (string, error) {
			mapped := OpenFeatureMethodType(t)
			if mapped == "" {
				return "", fmt.Errorf("unsupported flag type: %v", t)
			}
			return mapped, nil
		},
		"FormatDefaultValue": FormatDefaultValue,
		"ToValueLiteral":     ToValueLiteral,
	}

	custom := params.Custom
	if custom.CppNamespace == "" && custom.Namespace != "" {
		custom.CppNamespace = custom.Namespace
	} else if custom.Namespace == "" && custom.CppNamespace != "" {
		custom.Namespace = custom.CppNamespace
	}

	newParams := &generators.Params[any]{
		OutputPath:   params.OutputPath,
		TemplatePath: params.TemplatePath,
		Custom:       custom,
	}

	return g.GenerateFile(funcs, cppTmpl, newParams, "openfeature.h")
}

// NewGenerator creates a generator for C++.
func NewGenerator(fs *flagset.Flagset) *CppGenerator {
	return &CppGenerator{
		CommonGenerator: *generators.NewGenerator(fs, map[flagset.FlagType]bool{}),
	}
}
