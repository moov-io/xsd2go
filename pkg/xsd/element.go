package xsd

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/iancoleman/strcase"
)

// Element defines single XML element
type Element struct {
	XMLName         xml.Name     `xml:"http://www.w3.org/2001/XMLSchema element"`
	Name            string       `xml:"name,attr"`
	nameOverride    string       `xml:"-"`
	XmlNameOverride string       `xml:"-"`
	FieldOverride   bool         `xml:"-"`
	Type            reference    `xml:"type,attr"`
	Ref             reference    `xml:"ref,attr"`
	MinOccurs       string       `xml:"minOccurs,attr"`
	MaxOccurs       string       `xml:"maxOccurs,attr"`
	refElm          *Element     `xml:"-"`
	ComplexType     *ComplexType `xml:"complexType"`
	SimpleType      *SimpleType  `xml:"simpleType"`
	schema          *Schema      `xml:"-"`
	typ             Type         `xml:"-"`
}

func (e *Element) Attributes() []Attribute {
	if e.typ != nil {
		return injectSchemaIntoAttributes(e.schema, e.typ.Attributes())
	}
	return []Attribute{}
}

func (e *Element) Elements() []Element {
	if e.typ != nil {
		return e.typ.Elements()
	}
	return []Element{}
}

func (e *Element) GoFieldName() string {
	name := e.Name
	if name == "" {
		return e.refElm.GoName()
	}
	if e.FieldOverride {
		name += "Elm"
	}
	return strcase.ToCamel(name)
}

func (e *Element) GoName() string {
	if e.nameOverride != "" {
		return strcase.ToCamel(e.nameOverride)
	}
	return e.GoFieldName()
}

func (e *Element) GoMemLayout() string {
	if e.isArray() {
		return "[]"
	}
	if (e.MaxOccurs == "1" || e.MaxOccurs == "") && e.MinOccurs == "0" && e.GoTypeName() != "string" {
		return "*"
	}
	return ""
}

func (e *Element) GoTypeName() string {
	if e.Type != "" {
		// A built-in xs:date, xs:dateTime or xs:time uses the name of the generated type of the package that is written.
		if builtin := builtinTimeGoType(e.typ); builtin != "" {
			return packageForTimeTypeNames(e.schema).renameTimeGoType(builtin)
		}
		return e.typ.GoName()
	} else if e.Ref != "" {
		// Only a ref to an element of a built-in xs:date, xs:dateTime or xs:time uses the local type.
		if e.refElm != nil {
			if builtin := builtinTimeGoType(e.refElm.typ); builtin != "" {
				return packageForTimeTypeNames(e.schema).renameTimeGoType(builtin)
			}
		}
		return e.refElm.GoTypeName()
	} else if e.isPlainString() {
		return "string"
	}
	return e.GoName()
}

func (e *Element) GoForeignModule() string {
	// Each package writes its own XsdDate, XsdDateTime and XsdTime types. A field never names the type of another package.
	// The prefix is removed only when the field uses the generated date or time type of this package.
	// A field of a simple type from another schema (for example b.ISODate) keeps the prefix of that package.
	if e.usesLocalTimeType() {
		return ""
	}
	if e.isPlainString() && e.refElm == nil && e.typ == nil {
		return ""
	}

	foreignSchema := (*Schema)(nil)
	if e.refElm != nil {
		foreignSchema = e.refElm.schema
	} else if e.typ != nil {
		foreignSchema = e.typ.Schema()
	}

	if foreignSchema != nil && foreignSchema != e.schema &&
		foreignSchema.TargetNamespace != e.schema.TargetNamespace {
		return foreignSchema.GoPackageName() + "."
	}
	return ""
}

func (e *Element) XmlName() string {
	if e.XmlNameOverride != "" {
		return e.XmlNameOverride
	}
	name := e.Name
	if name == "" {
		return e.refElm.XmlName()
	}
	return name
}

func (e *Element) ContainsText() bool {
	return e.typ != nil && e.typ.ContainsText()
}

func (e *Element) isPlainString() bool {
	return e.SimpleType != nil || (e.Type == "" && e.Ref == "" && e.ComplexType == nil) || (e.typ != nil && e.typ.GoTypeName() == "string")
}

func (e *Element) isArray() bool {
	if e.MaxOccurs == "unbounded" {
		return true
	}
	occurs, err := strconv.Atoi(e.MaxOccurs)
	return err == nil && occurs > 1
}

func (e *Element) compile(s *Schema, parentElement *Element) {
	e.schema = s
	if e.ComplexType != nil {
		e.typ = e.ComplexType
		if e.SimpleType != nil {
			panic("Not implemented: xsd:element " + e.Name + " defines ./xsd:simpleType and ./xsd:complexType together")
		} else if e.Type != "" {
			panic("Not implemented: xsd:element " + e.Name + " defines ./@type= and ./xsd:complexType together")
		}
		e.typ.compile(s, e)
	} else if e.SimpleType != nil {
		e.typ = e.SimpleType
		if e.Type != "" {
			panic("Not implemented: xsd:element " + e.Name + " defines ./@type= and ./xsd:simpleType together")
		}
		e.typ.compile(s, e)
	} else if e.Type != "" {
		e.typ = e.schema.findReferencedType(e.Type)
		if e.typ == nil {
			panic("Cannot resolve type reference: " + string(e.Type))
		}
	} else if e.Ref != "" {
		e.refElm = e.schema.findReferencedElement(e.Ref)
		if e.refElm == nil {
			panic("Cannot resolve element reference: " + e.Ref)
		}
	}

	if e.Ref == "" && e.Type == "" && !e.isPlainString() {
		e.schema.registerInlinedElement(e, parentElement)
	}
}

func (e *Element) prefixNameWithParent(parentElement *Element) {
	// In case there are inlined xsd:elements within another xsd:elements, it may happen that two top-level xsd:elements
	// define child xsd:element of a same name. In such case, we need to override children name to avoid name clashes.
	if parentElement != nil {
		e.nameOverride = fmt.Sprintf("%s-%s", parentElement.GoName(), e.GoName())
	}
}

func (e *Element) Array() bool {
	return e.isArray()
}

// usesLocalTimeType reports if the field of this element uses the generated date or time type of its own package.
// It follows the same branches as GoTypeName, and it checks the built-in type, not the Go name.
// A type from another schema with the Go name XsdDate is not the built-in xs:date.
func (e *Element) usesLocalTimeType() bool {
	if e.Type != "" {
		return builtinTimeGoType(e.typ) != ""
	}
	if e.Ref != "" && e.refElm != nil {
		// Only a ref to an element of a built-in xs:date, xs:dateTime or xs:time uses the local type.
		// A ref to an element of a named simple type keeps the name and the package of that simple type.
		return builtinTimeGoType(e.refElm.typ) != ""
	}
	return false
}
