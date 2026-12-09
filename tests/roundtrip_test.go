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

// TestGeneratedCodeCompilesWithSchemaTypeNamedXsdDate generates code for schemas that declare a type or an
// element with the Go name XsdDate or XsdTime, and for a ref to an xs:date element of another schema.
// The generated code must compile.
func TestGeneratedCodeCompilesWithSchemaTypeNamedXsdDate(t *testing.T) {
	const head = `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:t="urn:example:t" targetNamespace="urn:example:t" elementFormDefault="qualified">
`
	cases := map[string]map[string]string{
		"complex type named XsdDate": {"schema.xsd": head + `
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="X" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="When" type="t:XsdDate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"simple type named XsdDate and xs:date": {"schema.xsd": head + `
	<xsd:simpleType name="XsdDate"><xsd:restriction base="xsd:string" /></xsd:simpleType>
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Dt" type="xsd:date" />
		<xsd:element name="When" type="t:XsdDate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"element named XsdTime and xs:time": {"schema.xsd": head + `
	<xsd:element name="XsdTime" type="xsd:string" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Tm" type="xsd:time" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"ref to xs:date element of another schema": {
			"b.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:element name="Dt" type="xsd:date" />
</xsd:schema>
`,
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element ref="b:Dt" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"element of a simple type of xs:date in another schema": {
			"b.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:simpleType name="ISODate"><xsd:restriction base="xsd:date" /></xsd:simpleType>
</xsd:schema>
`,
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Dt" type="b:ISODate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"element of a complex type named XsdDate in another schema": {
			"b.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="X" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`,
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="When" type="b:XsdDate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`},
		"complex type in another schema extends a base with an xs:date element": {
			"b.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:complexType name="Base"><xsd:sequence>
		<xsd:element name="d" type="xsd:date" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="x" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`,
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="x" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="Derived"><xsd:complexContent><xsd:extension base="b:Base"><xsd:sequence>
		<xsd:element name="y" type="xsd:string" />
	</xsd:sequence></xsd:extension></xsd:complexContent></xsd:complexType>
</xsd:schema>
`},
		"derived complex type named XsdDate extends a base of another schema with an xs:date element": {
			"b.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:complexType name="Base"><xsd:sequence>
		<xsd:element name="d" type="xsd:date" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`,
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="x" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="Derived"><xsd:complexContent><xsd:extension base="b:Base"><xsd:sequence>
		<xsd:element name="y" type="xsd:string" />
	</xsd:sequence></xsd:extension></xsd:complexContent></xsd:complexType>
</xsd:schema>
`},
		"enumeration constant named XsdDate": {
			"schema.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:simpleType name="Xsd"><xsd:restriction base="xsd:string">
		<xsd:enumeration value="Date" />
	</xsd:restriction></xsd:simpleType>
	<xsd:element name="Root"><xsd:complexType><xsd:sequence>
		<xsd:element name="d" type="xsd:date" />
	</xsd:sequence></xsd:complexType></xsd:element>
</xsd:schema>
`},
	}

	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			src := t.TempDir()
			for file, body := range files {
				require.NoError(t, os.WriteFile(filepath.Join(src, file), []byte(body), 0o600))
			}
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/probe\n\ngo 1.21\n"), 0o600))
			// The output folder is relative, because it becomes part of the import path of the generated packages.
			t.Chdir(dir)
			require.NoError(t, xsd2go.Convert(filepath.Join(src, "schema.xsd"), "example.com/probe", "gen", nil, nil, ""))

			for _, args := range [][]string{{"vet", "./..."}, {"build", "./..."}} {
				cmd := exec.Command("go", args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
				out, err := cmd.CombinedOutput()
				require.NoError(t, err, "go %v:\n%s", args, out)
			}
		})
	}
}

// TestTimeTypeNamesPerPackage checks that a field uses the name of the generated date type of the package
// that contains the field. A base type of another schema can be extended by a derived type, and the two
// packages can have different names for the generated date type.
func TestTimeTypeNamesPerPackage(t *testing.T) {
	src := t.TempDir()
	b := `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:b" elementFormDefault="qualified">
	<xsd:complexType name="Base"><xsd:sequence>
		<xsd:element name="d" type="xsd:date" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="x" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`
	a := `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:b" targetNamespace="urn:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Derived"><xsd:complexContent><xsd:extension base="b:Base"><xsd:sequence>
		<xsd:element name="y" type="xsd:string" />
	</xsd:sequence></xsd:extension></xsd:complexContent></xsd:complexType>
</xsd:schema>
`
	require.NoError(t, os.WriteFile(filepath.Join(src, "b.xsd"), []byte(b), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, "schema.xsd"), []byte(a), 0o600))
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, xsd2go.Convert(filepath.Join(src, "schema.xsd"), "example.com/probe", "gen", nil, nil, ""))

	base, err := os.ReadFile(filepath.Join("gen", "b", "models.go"))
	require.NoError(t, err)
	// Package b declares the complex type XsdDate, so its generated date type is XsdDate2.
	require.Contains(t, string(base), "D XsdDate2 ")
	require.Contains(t, string(base), "type XsdDate2 string")

	derived, err := os.ReadFile(filepath.Join("gen", "schema", "models.go"))
	require.NoError(t, err)
	// Package a does not declare XsdDate, so its generated date type keeps the default name.
	require.Contains(t, string(derived), "D XsdDate ")
	require.Contains(t, string(derived), "type XsdDate string")
}
