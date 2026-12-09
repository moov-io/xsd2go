package template

import (
	"io"
	"os"
	"testing"

	"github.com/markbates/pkger"
	"github.com/stretchr/testify/require"
)

// The built-in template is embedded in pkged.go. A change to types.tmpl has no effect on the program
// until pkged.go is made again with "make ci-update-bundled-deps". This test fails when the two differ.
func TestEmbeddedTemplateMatchesSource(t *testing.T) {
	embedded, err := pkger.Open("/pkg/template/types.tmpl")
	require.NoError(t, err)
	defer embedded.Close()

	got, err := io.ReadAll(embedded)
	require.NoError(t, err)

	want, err := os.ReadFile("types.tmpl")
	require.NoError(t, err)

	require.Equal(t, string(want), string(got), "pkged.go is out of date: run 'make ci-update-bundled-deps'")
}
