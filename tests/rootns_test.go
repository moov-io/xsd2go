package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/moov-io/xsd2go/pkg/xsd2go"
	"github.com/stretchr/testify/require"
)

// TestRootNamespaceOnMarshal generates the code for rootns/doc.xsd in a new module, and runs the tests in
// rootns/rootns_test.go.txt against it. These tests write XML from values that are built in code.
// Then xmllint validates each file against the schema. A root element without a namespace is not valid.
func TestRootNamespaceOnMarshal(t *testing.T) {
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		if os.Getenv("CI") != "" && runtime.GOOS != "windows" {
			t.Fatal("xmllint is required in CI")
		}
		t.Skip("xmllint is not installed")
	}

	schema, err := filepath.Abs(filepath.Join("rootns", "doc.xsd"))
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/rootns\n\ngo 1.21\n"), 0o600))
	require.NoError(t, xsd2go.Convert(schema, "example.com/rootns", dir, nil, nil, ""))

	pkgDir := filepath.Join(dir, "doc")
	testCode, err := os.ReadFile(filepath.Join("rootns", "rootns_test.go.txt"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "rootns_test.go"), testCode, 0o600))

	xmlDir := t.TempDir()
	for _, args := range [][]string{{"vet", "./..."}, {"test", "-count=1", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "ROOTNS_OUT="+xmlDir)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "go %v:\n%s", args, out)
	}

	files, err := filepath.Glob(filepath.Join(xmlDir, "*.xml"))
	require.NoError(t, err)
	// document, document-pointer, my-note, amount, extra, reread-no-namespace, reread-same-namespace
	require.Len(t, files, 7)

	for _, file := range files {
		out, err := exec.Command(xmllint, "--noout", "--schema", schema, file).CombinedOutput()
		require.NoError(t, err, "%s does not validate:\n%s", filepath.Base(file), out)
	}

	// The check is not empty: the same files without the namespace do not validate.
	for _, file := range files {
		bs, err := os.ReadFile(file)
		require.NoError(t, err)
		stripped := strings.Replace(string(bs), ` xmlns="urn:example:doc"`, "", 1)
		require.NotEqual(t, string(bs), stripped)

		bad := filepath.Join(t.TempDir(), "bad.xml")
		require.NoError(t, os.WriteFile(bad, []byte(stripped), 0o600))
		out, err := exec.Command(xmllint, "--noout", "--schema", schema, bad).CombinedOutput()
		require.Error(t, err, "%s validates without a namespace:\n%s", filepath.Base(file), out)
	}
}

// TestNoRootNamespaceMethodForUnqualifiedSchema checks that the tool writes no MarshalXML method when the
// schema does not set elementFormDefault="qualified". The encoder of Go cannot write the namespace on such
// a root, and keep the local elements in no namespace.
func TestNoRootNamespaceMethodForUnqualifiedSchema(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/unq\n\ngo 1.21\n"), 0o600))
	schema := filepath.Join(dir, "unq.xsd")
	require.NoError(t, os.WriteFile(schema, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns="urn:example:unq" targetNamespace="urn:example:unq">
  <xs:element name="Root" type="RootType"/>
  <xs:complexType name="RootType">
    <xs:sequence>
      <xs:element name="A" type="xs:string"/>
      <xs:element name="B" type="xs:string"/>
    </xs:sequence>
  </xs:complexType>
</xs:schema>
`), 0o600))
	require.NoError(t, xsd2go.Convert(schema, "example.com/unq", dir, nil, nil, ""))

	files, err := filepath.Glob(filepath.Join(dir, "*", "models.go"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	code, err := os.ReadFile(files[0])
	require.NoError(t, err)
	require.Contains(t, string(code), "type Root struct")
	require.NotContains(t, string(code), "MarshalXML")
}
