package xsd2go

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOutputFileName(t *testing.T) {
	tests := []struct {
		template string
		expected string
	}{
		{"/pkg/template/types.tmpl", "custom.go"},
		{"templates/types.tmpl", "custom.go"},
		{"templates/extra.tgo", "extra.go"},
		{"/abs/path/extra.tgo", "extra.go"},
		{"templates/helpers.go.tmpl", "helpers.go"},
		{"templates/helpers.go.tmpl.bak", "custom.go"},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests, struct{ template, expected string }{`templates\extra.tgo`, "extra.go"})
	}
	for _, tc := range tests {
		require.Equal(t, tc.expected, outputFileName(tc.template, "custom.go"), tc.template)
	}
}

func TestConvert_MultipleTemplates(t *testing.T) {
	dir := t.TempDir()

	// One template that names its own output, and one that uses --output-file.
	extra := filepath.Join(dir, "extra.tgo")
	require.NoError(t, os.WriteFile(extra, []byte("package {{ .GoPackageName }}\n\n// extra\nconst Extra = 1\n"), 0o600))

	outputDir := filepath.Join(dir, "gen")
	for _, templates := range [][]string{
		{extra, "/pkg/template/types.tmpl"},
		{"/pkg/template/types.tmpl", extra},
	} {
		require.NoError(t, os.RemoveAll(outputDir))

		err := Convert(filepath.Join("..", "..", "tests", "xsd-examples", "valid", "simple.xsd"), "user.com/private", outputDir, nil, templates, "custom.go")
		require.NoError(t, err)

		extraBody, err := os.ReadFile(filepath.Join(outputDir, "simple_schema", "extra.go"))
		require.NoError(t, err)
		require.Contains(t, string(extraBody), "const Extra = 1")

		customBody, err := os.ReadFile(filepath.Join(outputDir, "simple_schema", "custom.go"))
		require.NoError(t, err)
		require.Contains(t, string(customBody), "type Myelement struct")

		_, err = os.Stat(filepath.Join(outputDir, "simple_schema", "models.go"))
		require.True(t, os.IsNotExist(err), "models.go must not be written when --output-file is set")
	}
}

func TestConvert_DefaultOutputFile(t *testing.T) {
	outputDir := filepath.Join(t.TempDir(), "gen")
	err := Convert(filepath.Join("..", "..", "tests", "xsd-examples", "valid", "simple.xsd"), "user.com/private", outputDir, nil, nil, "")
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(outputDir, "simple_schema", "models.go"))
	require.NoError(t, err)
}
