package xsd

import (
	"encoding/xml"

	"github.com/iancoleman/strcase"
)

type Type interface {
	GoName() string
	GoTypeName() string
	Schema() *Schema
	Attributes() []Attribute
	Elements() []Element
	ContainsText() bool
	compile(*Schema, *Element)
}

func injectSchemaIntoAttributes(schema *Schema, intermAttributes []Attribute) []Attribute {
	attributesWithProperScema := make([]Attribute, len(intermAttributes))
	for idx, attribute := range intermAttributes {
		attribute.schema = schema
		attributesWithProperScema[idx] = attribute
	}
	return attributesWithProperScema
}

func setXmlNameAnyForSingleElements(elements []Element) []Element {
	if len(elements) == 1 {
		result := make([]Element, 1)
		element := elements[0]
		element.XmlNameOverride = ",any"
		result[0] = element
		return result
	} else {
		for idx := range elements {
			element := &elements[idx]
			element.XmlNameOverride = ""
		}
	}
	return elements
}

type ComplexType struct {
	XMLName          xml.Name        `xml:"http://www.w3.org/2001/XMLSchema complexType"`
	Name             string          `xml:"name,attr"`
	Mixed            bool            `xml:"mixed,attr"`
	AttributesDirect []Attribute     `xml:"attribute"`
	Sequence         *Sequence       `xml:"sequence"`
	SequenceAll      *SequenceAll    `xml:"all"`
	schema           *Schema         `xml:"-"`
	SimpleContent    *SimpleContent  `xml:"simpleContent"`
	ComplexContent   *ComplexContent `xml:"complexContent"`
	Choice           *Choice         `xml:"choice"`
	content          GenericContent  `xml:"-"`
}

func (ct *ComplexType) Attributes() []Attribute {
	if ct.content != nil {
		return ct.content.Attributes()
	}
	return ct.AttributesDirect
}

func (ct *ComplexType) HasXmlNameAttribute() bool {
	for _, attribute := range ct.Attributes() {
		if attribute.GoName() == "XMLName" {
			return true
		}
	}
	return false
}

func (ct *ComplexType) Elements() []Element {
	if ct.Sequence != nil {
		return setXmlNameAnyForSingleElements(ct.Sequence.Elements())
	} else if ct.SequenceAll != nil {
		return setXmlNameAnyForSingleElements(ct.SequenceAll.Elements())
	} else if ct.content != nil {
		return setXmlNameAnyForSingleElements(ct.content.Elements())
	} else if ct.Choice != nil {
		return ct.Choice.Elements()
	}
	return []Element{}
}

func (ct *ComplexType) GoName() string {
	return strcase.ToCamel(ct.Name)
}

func (ct *ComplexType) GoTypeName() string {
	return ct.GoName()
}

func (ct *ComplexType) ContainsText() bool {
	return ct.content != nil && ct.content.ContainsText()
}

func (ct *ComplexType) Schema() *Schema {
	return ct.schema
}

func (ct *ComplexType) compile(sch *Schema, parentElement *Element) {
	ct.schema = sch
	if ct.Sequence != nil {
		ct.Sequence.compile(sch, parentElement)
	}
	if ct.SequenceAll != nil {
		if ct.Sequence != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:sequence and xsd:all")
		}
		ct.SequenceAll.compile(sch, parentElement)
	}

	// Handle improbable name clash. Consider XSD defining two attributes on the element:
	// "id" and "Id", this would create name clash given the camelization we do.
	goNames := map[string]uint{}
	for idx := range ct.Attributes() {
		attribute := &ct.Attributes()[idx]
		attribute.compile(sch)

		count := goNames[attribute.GoName()]
		count += 1
		goNames[attribute.GoName()] = count
		attribute.DuplicateCount = count
		// Second GoName may be different depending on the DuplicateCount
		goNames[attribute.GoName()] = count
	}

	if ct.ComplexContent != nil {
		ct.content = ct.ComplexContent
		if ct.SimpleContent != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:simpleContent and xsd:complexContent together")
		}
	} else if ct.SimpleContent != nil {
		ct.content = ct.SimpleContent
	}

	if ct.content != nil {
		if len(ct.AttributesDirect) > 1 {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines direct attribute and xsd:content")
		}
		if ct.Sequence != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:sequence and xsd:content")
		}
		if ct.SequenceAll != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:all and xsd:content")
		}
		ct.content.compile(sch, parentElement)
	}

	if ct.Choice != nil {
		if ct.content != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:choice and xsd:content")
		}
		if ct.Sequence != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:choice and xsd:sequence")
		}
		if ct.SequenceAll != nil {
			panic("Not implemented: xsd:complexType " + ct.Name + " defines xsd:all and xsd:sequence")
		}
		ct.Choice.compile(sch, parentElement)
	}
}

type SimpleType struct {
	XMLName     xml.Name     `xml:"http://www.w3.org/2001/XMLSchema simpleType"`
	Name        string       `xml:"name,attr"`
	Restriction *Restriction `xml:"restriction"`
	schema      *Schema      `xml:"-"`
}

func (st *SimpleType) GoName() string {
	return strcase.ToCamel(st.Name)
}

func (st *SimpleType) GoTypeName() string {
	if st.Restriction != nil && st.Restriction.typ != nil {
		// A simple type that restricts a built-in xs:date, xs:dateTime or xs:time is an alias of the
		// generated type of this package.
		if builtin := simpleTypeBuiltinTimeGoType(st); builtin != "" {
			return packageForTimeTypeNames(st.schema).renameTimeGoType(builtin)
		}
		return st.Restriction.typ.GoTypeName()
	}
	return "string"
}

// IsAlias reports if the Go type of this simple type is an alias, written as "type NAME = TYPE".
// A defined type, such as "type NAME XsdDate", does not have the methods of XsdDate. An alias does.
func (st *SimpleType) IsAlias() bool {
	return simpleTypeBuiltinTimeGoType(st) != ""
}

func (st *SimpleType) Schema() *Schema {
	return st.schema
}

func (st *SimpleType) compile(sch *Schema, parentElement *Element) {
	if st.schema == nil {
		st.schema = sch
	}

	if st.Restriction != nil {
		st.Restriction.compile(sch, parentElement)
	}
}

func (st *SimpleType) Attributes() []Attribute {
	return []Attribute{}
}

func (st *SimpleType) Elements() []Element {
	return []Element{}
}

func (st *SimpleType) Enums() []Enumeration {
	if st.Restriction != nil {
		return st.Restriction.Enums()
	}
	return []Enumeration{}
}

func (st *SimpleType) ContainsText() bool {
	return true
}

type staticType string

func (st staticType) GoName() string {
	return string(st)
}

func (ct staticType) GoTypeName() string {
	return ct.GoName()
}

func (st staticType) Attributes() []Attribute {
	return []Attribute{}
}

func (st staticType) Elements() []Element {
	return []Element{}
}

func (st staticType) Schema() *Schema {
	return nil
}

func (staticType) ContainsText() bool {
	return true
}

func (st staticType) compile(*Schema, *Element) {
}

// Go types for xs:date, xs:dateTime and xs:time. The template writes them in each package that uses them.
const (
	timeGoTypeDate     = "XsdDate"
	timeGoTypeDateTime = "XsdDateTime"
	timeGoTypeTime     = "XsdTime"
)

func isTimeGoType(name string) bool {
	return name == timeGoTypeDate || name == timeGoTypeDateTime || name == timeGoTypeTime
}

// builtinTimeGoType returns the generated Go type for a built-in xs:date, xs:dateTime or xs:time type,
// and "" for every other type. A type that the schema defines with the same name is not a built-in type.
func builtinTimeGoType(t Type) string {
	st, ok := t.(staticType)
	if !ok {
		return ""
	}
	if isTimeGoType(string(st)) {
		return string(st)
	}
	return ""
}

func simpleTypeBuiltinTimeGoType(st *SimpleType) string {
	if st == nil || st.Restriction == nil {
		return ""
	}
	if name := builtinTimeGoType(st.Restriction.typ); name != "" {
		return name
	}
	if base, ok := st.Restriction.typ.(*SimpleType); ok && base != st {
		return simpleTypeBuiltinTimeGoType(base)
	}
	return ""
}

// elementBuiltinTimeGoType returns the generated Go type when the value of the element is a built-in
// xs:date, xs:dateTime or xs:time, also through a ref or a simple type that restricts one of them.
func elementBuiltinTimeGoType(e *Element) string {
	if e.Ref != "" && e.refElm != nil {
		return elementBuiltinTimeGoType(e.refElm)
	}
	if name := builtinTimeGoType(e.typ); name != "" {
		return name
	}
	if st, ok := e.typ.(*SimpleType); ok {
		return simpleTypeBuiltinTimeGoType(st)
	}
	return ""
}

func attributeBuiltinTimeGoType(a *Attribute) string {
	if a.Ref != "" && a.refAttr != nil {
		return attributeBuiltinTimeGoType(a.refAttr)
	}
	if name := builtinTimeGoType(a.typ); name != "" {
		return name
	}
	if st, ok := a.typ.(*SimpleType); ok {
		return simpleTypeBuiltinTimeGoType(st)
	}
	return ""
}

var staticTypes = map[string]staticType{
	"string":             "string",
	"language":           "string",
	"dateTime":           timeGoTypeDateTime,
	"date":               timeGoTypeDate,
	"base64Binary":       "string",
	"normalizedString":   "string",
	"token":              "string",
	"NCName":             "string",
	"NMTOKENS":           "string",
	"anySimpleType":      "string",
	"anyType":            "string",
	"int":                "int",
	"integer":            "int64",
	"long":               "int64",
	"negativeInteger":    "int64",
	"nonNegativeInteger": "uint64",
	"anyURI":             "string",
	"double":             "float64",
	"decimal":            "float64", // no: http://books.xmlschemata.org/relaxng/ch19-77057.html
	"float":              "float64",
	"boolean":            "bool",
	"ID":                 "string",
	"IDREF":              "string",
	"positiveInteger":    "uint64",
	"unsignedInt":        "uint64",
	"gYear":              "string",
	"gYearMonth":         "string",
	"gMonthDay":          "string",
	"gDay":               "string",
	"gMonth":             "string",
	"time":               timeGoTypeTime,
}

func StaticType(name string) staticType {
	typ, found := staticTypes[name]
	if found {
		return typ
	}
	panic("Type xsd:" + name + " not implemented")
}

func IsStaticType(name string) bool {
	_, found := staticTypes[name]
	return found
}
