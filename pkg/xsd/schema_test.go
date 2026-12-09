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
