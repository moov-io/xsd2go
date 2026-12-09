package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/moov-io/xsd2go/pkg/xsd2go"
	"github.com/stretchr/testify/require"
)

// TestDatesRoundTrip generates the code for dates.xsd in a new module and runs the tests in
// roundtrip/dates_test.go.txt against it. The tests read and write real XML with the generated types.
func TestDatesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/dates\n\ngo 1.21\n"), 0o600))

	err := xsd2go.Convert(filepath.Join("xsd-examples", "valid", "dates.xsd"), "example.com/dates", dir, nil, nil, "")
	require.NoError(t, err)

	pkgDir := filepath.Join(dir, "dates")
	testCode, err := os.ReadFile(filepath.Join("roundtrip", "dates_test.go.txt"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "dates_test.go"), testCode, 0o600))

	for _, args := range [][]string{{"vet", "./..."}, {"test", "-count=1", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "go %v:\n%s", args, out)
	}
}
