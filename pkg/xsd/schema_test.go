package xsd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const schemaHead = `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema"
		xmlns:t="urn:example:xsd2go:test"
		targetNamespace="urn:example:xsd2go:test"
		elementFormDefault="qualified">
`

func loadTestSchema(t *testing.T, body string) *Schema {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.xsd")
	require.NoError(t, os.WriteFile(path, []byte(schemaHead+body+"</xsd:schema>\n"), 0o600))

	ws, err := NewWorkspace("user.com/private/gen", path, nil)
	require.NoError(t, err)
	require.Len(t, ws.Cache, 1)
	for _, sch := range ws.Cache {
		return sch
	}
	return nil
}

func TestGoImportsNeeded_Time(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []string
	}{
		{
			name: "no time types",
			body: `<xsd:element name="Doc"><xsd:complexType><xsd:sequence>
				<xsd:element name="Id" type="xsd:string" />
			</xsd:sequence></xsd:complexType></xsd:element>`,
			expected: []string{"encoding/xml"},
		},
		{
			name:     "top-level element of xs:date does not use time",
			body:     `<xsd:element name="Dt" type="xsd:date" />`,
			expected: []string{"encoding/xml"},
		},
		{
			name: "element that refers to a top-level element of xs:date",
			body: `<xsd:element name="Dt" type="xsd:date" />
			<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element ref="t:Dt" />
			</xsd:sequence></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
		{
			name: "element of xs:date",
			body: `<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element name="Dt" type="xsd:date" />
			</xsd:sequence></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
		{
			name: "element of xs:dateTime",
			body: `<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element name="DtTm" type="xsd:dateTime" minOccurs="0" />
			</xsd:sequence></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
		{
			name: "element of xs:time",
			body: `<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element name="Tm" type="xsd:time" maxOccurs="unbounded" />
			</xsd:sequence></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
		{
			name: "attribute of xs:date",
			body: `<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element name="Id" type="xsd:string" />
			</xsd:sequence>
			<xsd:attribute name="On" type="xsd:date" use="optional" /></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
		{
			name:     "simple type of xs:dateTime only",
			body:     `<xsd:simpleType name="ISODateTime"><xsd:restriction base="xsd:dateTime" /></xsd:simpleType>`,
			expected: []string{"fmt", "regexp", "strings", "time"},
		},
		{
			name: "element of a simple type of xs:date",
			body: `<xsd:simpleType name="ISODate"><xsd:restriction base="xsd:date" /></xsd:simpleType>
			<xsd:complexType name="Doc"><xsd:sequence>
				<xsd:element name="Dt" type="t:ISODate" />
			</xsd:sequence></xsd:complexType>`,
			expected: []string{"encoding/xml", "fmt", "regexp", "strings", "time"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sch := loadTestSchema(t, tc.body)
			require.Equal(t, tc.expected, sch.GoImportsNeeded())
		})
	}
}

func TestElementRefToDateInOtherSchema(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	write("b.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:element name="Dt" type="xsd:date" />
</xsd:schema>
`)
	write("a.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" xmlns:a="urn:example:a"
		targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element ref="b:Dt" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`)

	ws, err := NewWorkspace("user.com/private/gen", filepath.Join(dir, "a.xsd"), nil)
	require.NoError(t, err)

	var a *Schema
	for _, sch := range ws.Cache {
		if sch.TargetNamespace == "urn:example:a" {
			a = sch
		}
	}
	require.NotNil(t, a)
	require.True(t, a.UsesTimeTypes())

	// The field must name the type of its own package, not a type of the package of the referenced element.
	cts := a.ExportableComplexTypes()
	require.Len(t, cts, 1)
	elements := cts[0].Elements()
	require.Len(t, elements, 1)
	require.Equal(t, "XsdDate", elements[0].GoTypeName())
	require.Equal(t, "", elements[0].GoForeignModule())
}

func TestTimeTypeNamesAvoidDeclaredNames(t *testing.T) {
	// The schema declares a simple type with the Go name XsdDate. The generated date type must use another name.
	sch := loadTestSchema(t, `<xsd:simpleType name="XsdDate"><xsd:restriction base="xsd:string" /></xsd:simpleType>
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Dt" type="xsd:date" />
	</xsd:sequence></xsd:complexType>`)
	require.True(t, sch.UsesTimeTypes())
	names := sch.TimeTypeNames()
	require.Equal(t, "XsdDate2", names.Date)
	require.Equal(t, "XsdDateTime2", names.DateTime)
	require.Equal(t, "NewXsdTime2", names.NewTime)

	cts := sch.ExportableComplexTypes()
	require.Len(t, cts, 1)
	elements := cts[0].Elements()
	require.Len(t, elements, 1)
	require.Equal(t, "XsdDate2", elements[0].GoTypeName())
}

func TestTimeTypeNamesDefault(t *testing.T) {
	sch := loadTestSchema(t, `<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Dt" type="xsd:date" />
	</xsd:sequence></xsd:complexType>`)
	require.Equal(t, defaultTimeTypeNames, sch.TimeTypeNames())
}

func TestSchemaTypeNamedXsdDateIsNotATimeType(t *testing.T) {
	// A complex type with the name XsdDate is not the built-in xs:date.
	sch := loadTestSchema(t, `<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="X" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="When" type="t:XsdDate" />
	</xsd:sequence></xsd:complexType>`)
	require.False(t, sch.UsesTimeTypes())
}

func TestGoImportsNeeded_UnusedForeignModuleForDateRef(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	write("b.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:element name="Dt" type="xsd:date" />
</xsd:schema>
`)
	write("a.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" xmlns:a="urn:example:a"
		targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element ref="b:Dt" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`)

	ws, err := NewWorkspace("user.com/private/gen", filepath.Join(dir, "a.xsd"), nil)
	require.NoError(t, err)

	var a *Schema
	for _, sch := range ws.Cache {
		if sch.TargetNamespace == "urn:example:a" {
			a = sch
		}
	}
	require.NotNil(t, a)
	// The field uses the local XsdDate, so the package of b is not imported.
	require.Equal(t, []string{"encoding/xml", "fmt", "regexp", "strings", "time"}, a.GoImportsNeeded())
}

func TestElementOfSimpleTypeInOtherSchemaKeepsPrefix(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	write("b.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:simpleType name="ISODate"><xsd:restriction base="xsd:date" /></xsd:simpleType>
</xsd:schema>
`)
	write("a.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" xmlns:a="urn:example:a"
		targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="Dt" type="b:ISODate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`)

	ws, err := NewWorkspace("user.com/private/gen", filepath.Join(dir, "a.xsd"), nil)
	require.NoError(t, err)

	var a *Schema
	for _, sch := range ws.Cache {
		if sch.TargetNamespace == "urn:example:a" {
			a = sch
		}
	}
	require.NotNil(t, a)

	cts := a.ExportableComplexTypes()
	require.Len(t, cts, 1)
	elements := cts[0].Elements()
	require.Len(t, elements, 1)
	// The field names b.ISODate, so the prefix and the import of b stay.
	require.Equal(t, "ISODate", elements[0].GoTypeName())
	require.Equal(t, "b.", elements[0].GoForeignModule())
	require.Contains(t, a.GoImportsNeeded(), "user.com/private/gen/b")
}

func TestElementOfForeignTypeNamedXsdDateKeepsPrefix(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	write("b.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:example:b" elementFormDefault="qualified">
	<xsd:complexType name="XsdDate"><xsd:sequence>
		<xsd:element name="X" type="xsd:string" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`)
	write("a.xsd", `<?xml version="1.0" encoding="UTF-8"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:b="urn:example:b" xmlns:a="urn:example:a"
		targetNamespace="urn:example:a" elementFormDefault="qualified">
	<xsd:import namespace="urn:example:b" schemaLocation="b.xsd" />
	<xsd:complexType name="Doc"><xsd:sequence>
		<xsd:element name="When" type="b:XsdDate" />
	</xsd:sequence></xsd:complexType>
</xsd:schema>
`)

	ws, err := NewWorkspace("user.com/private/gen", filepath.Join(dir, "a.xsd"), nil)
	require.NoError(t, err)

	var a *Schema
	for _, sch := range ws.Cache {
		if sch.TargetNamespace == "urn:example:a" {
			a = sch
		}
	}
	require.NotNil(t, a)

	cts := a.ExportableComplexTypes()
	require.Len(t, cts, 1)
	elements := cts[0].Elements()
	require.Len(t, elements, 1)
	// b.XsdDate is a complex type of b, not the built-in xs:date. The prefix and the import of b stay.
	require.Equal(t, "XsdDate", elements[0].GoTypeName())
	require.Equal(t, "b.", elements[0].GoForeignModule())
	require.Contains(t, a.GoImportsNeeded(), "user.com/private/gen/b")
}
