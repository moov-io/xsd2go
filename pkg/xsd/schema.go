package xsd

import (
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/net/html/charset"
)

// Schema is the root XSD element
type Schema struct {
	XMLName               xml.Name           `xml:"http://www.w3.org/2001/XMLSchema schema"`
	Xmlns                 Xmlns              `xml:"-"`
	TargetNamespace       string             `xml:"targetNamespace,attr"`
	ElementFormDefault    string             `xml:"elementFormDefault,attr"`
	Includes              []Include          `xml:"include"`
	Imports               []Import           `xml:"import"`
	Elements              []Element          `xml:"element"`
	Attributes            []Attribute        `xml:"attribute"`
	AttributeGroups       []AttributeGroup   `xml:"attributeGroup"`
	ComplexTypes          []ComplexType      `xml:"complexType"`
	SimpleTypes           []SimpleType       `xml:"simpleType"`
	importedModules       map[string]*Schema `xml:"-"`
	timeTypeNames         *timeTypeNames     `xml:"-"`
	ModulesPath           string             `xml:"-"`
	filePath              string             `xml:"-"`
	inlinedElements       []Element          `xml:"-"`
	goPackageNameOverride string             `xml:"-"`
}

func parseSchema(f io.Reader) (*Schema, error) {
	schema := Schema{importedModules: map[string]*Schema{}}
	d := xml.NewDecoder(f)
	d.CharsetReader = charset.NewReaderLabel

	if err := d.Decode(&schema); err != nil {
		return nil, fmt.Errorf("Error decoding XSD: %s", err)
	}

	return &schema, nil
}

func (sch *Schema) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	sch.Xmlns = parseXmlns(start)

	type s Schema
	ss := (*s)(sch)
	return d.DecodeElement(ss, &start)
}

func (sch *Schema) compile() {
	for idx := range sch.Elements {
		el := &sch.Elements[idx]
		el.compile(sch, nil)
	}
	for idx := range sch.AttributeGroups {
		att := &sch.AttributeGroups[idx]
		att.compile(sch, nil)
	}
	for idx := range sch.ComplexTypes {
		ct := &sch.ComplexTypes[idx]
		ct.compile(sch, nil)
	}
	for idx := range sch.SimpleTypes {
		st := &sch.SimpleTypes[idx]
		st.compile(sch, nil)
	}
}

func (sch *Schema) findReferencedAttribute(ref reference) *Attribute {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		panic("Internal error: referenced attribute '" + ref + "' cannot be found.")
	}
	return innerSchema.GetAttribute(ref.Name())
}

func (sch *Schema) findReferencedElement(ref reference) *Element {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		panic("Internal error: referenced element '" + string(ref) + "' cannot be found.")
	}
	if innerSchema != sch {
		sch.registerImportedModule(innerSchema)

	}
	return innerSchema.GetElement(ref.Name())
}

func (sch *Schema) findReferencedType(ref reference) Type {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		xmlnsUri := sch.Xmlns.UriByPrefix(ref.NsPrefix())
		if xmlnsUri == "http://www.w3.org/2001/XMLSchema" {
			return StaticType(ref.Name())
		}
		panic("Internal error: referenced type '" + string(ref) + "' cannot be found.")
	}
	if innerSchema != sch {
		sch.registerImportedModule(innerSchema)
	}
	return innerSchema.GetType(ref.Name())
}

func (sch *Schema) findReferencedSchemaByPrefix(xmlnsPrefix string) *Schema {
	return sch.findReferencedSchemaByXmlns(sch.xmlnsByPrefix(xmlnsPrefix))
}

func (sch *Schema) xmlnsByPrefix(xmlnsPrefix string) string {
	uri := sch.xmlnsByPrefixInternal(xmlnsPrefix)
	if uri == "" {
		panic("Internal error: Unknown xmlns prefix: " + xmlnsPrefix)
	}
	return uri
}

func (sch *Schema) xmlnsByPrefixInternal(xmlnsPrefix string) string {
	switch xmlnsPrefix {
	case "":
		return sch.TargetNamespace
	case "xml":
		return "http://www.w3.org/XML/1998/namespace"
	default:
		uri := sch.Xmlns.UriByPrefix(xmlnsPrefix)
		if uri == "" {
			for _, imported := range sch.importedModules {
				uri = imported.xmlnsByPrefixInternal(xmlnsPrefix)
				if uri != "" {
					return uri
				}
			}
		}
		return uri
	}
}

func (sch *Schema) findReferencedSchemaByXmlns(xmlns string) *Schema {
	if sch.TargetNamespace == xmlns {
		return sch
	}
	for _, imp := range sch.Imports {
		if imp.Namespace == xmlns {
			return imp.ImportedSchema
		}
	}
	for _, imp := range sch.importedModules {
		s := imp.findReferencedSchemaByXmlns(xmlns)
		if s != nil {
			return s
		}
	}
	return nil
}

func (sch *Schema) Empty() bool {
	return len(sch.Elements) == 0 && len(sch.ComplexTypes) == 0 && len(sch.ExportableSimpleTypes()) == 0
}

func (sch *Schema) encodingXmlImportNeeded() bool {
	return len(sch.Elements) != 0 || len(sch.ComplexTypes) != 0
}

// RootNamespace returns the namespace that the generated code writes on a top-level element.
//
// A top-level element is always in the target namespace of the schema. The generated struct has no namespace
// in its XMLName tag, so that decoding accepts an element in any namespace. Without a namespace on the root,
// an element that was built in code is written with no xmlns, and a validator rejects it.
//
// The root element carries the namespace, and the local elements below it use the same namespace as the default
// namespace. This is correct only when the schema qualifies its local elements (elementFormDefault="qualified").
// For another schema, RootNamespace returns "", and the template writes no MarshalXML method.
func (sch *Schema) RootNamespace() string {
	if sch.TargetNamespace == "" || sch.ElementFormDefault != "qualified" {
		return ""
	}
	return sch.TargetNamespace
}

// UnqualifiedLocalElements reports if the schema has a target namespace and top-level elements, but does not
// qualify its local elements. The generated code cannot write the namespace of such a schema correctly.
func (sch *Schema) UnqualifiedLocalElements() bool {
	return sch.TargetNamespace != "" && sch.ElementFormDefault != "qualified" && len(sch.Elements) > 0
}

// UsesTimeTypes reports if the generated code uses the XsdDate, XsdDateTime or XsdTime types.
// The template writes these types, and the imports they need, only when this is true.
//
// A top-level element is a struct with its attributes and child elements as fields,
// so only those fields count. The type of the element itself is not one of these types.
func (sch *Schema) UsesTimeTypes() bool {
	for _, el := range sch.ExportableElements() {
		if usesTimeType(el.Attributes(), el.Elements()) {
			return true
		}
	}
	for _, ct := range sch.ExportableComplexTypes() {
		if usesTimeType(ct.Attributes(), ct.Elements()) {
			return true
		}
	}
	for _, st := range sch.ExportableSimpleTypes() {
		if simpleTypeBuiltinTimeGoType(&st) != "" {
			return true
		}
	}
	return false
}

func usesTimeType(attributes []Attribute, elements []Element) bool {
	for _, attr := range attributes {
		if attributeBuiltinTimeGoType(&attr) != "" {
			return true
		}
	}
	for _, el := range elements {
		if elementBuiltinTimeGoType(&el) != "" {
			return true
		}
	}
	return false
}

func (sch *Schema) ExportableElements() []Element {
	return append(sch.Elements, sch.inlinedElements...)
}

func (sch *Schema) ExportableComplexTypes() []ComplexType {
	elCache := map[string]bool{}
	for _, el := range sch.Elements {
		elCache[el.GoName()] = true
	}

	var res []ComplexType
	for _, typ := range sch.ComplexTypes {
		_, found := elCache[typ.GoName()]
		if !found {
			res = append(res, typ)
		}
	}
	return res
}

func (sch *Schema) ExportableSimpleTypes() []SimpleType {
	elCache := map[string]bool{}
	for _, el := range sch.Elements {
		elCache[el.GoName()] = true
	}

	var res []SimpleType
	for _, typ := range sch.SimpleTypes {
		_, found := elCache[typ.GoName()]
		if !found {
			res = append(res, typ)
		}
	}
	return res
}

func (sch *Schema) GetAttribute(name string) *Attribute {
	for idx, attr := range sch.Attributes {
		if attr.Name == name {
			return &sch.Attributes[idx]
		}
	}
	return nil
}

func (sch *Schema) GetElement(name string) *Element {
	for idx, elm := range sch.Elements {
		if elm.Name == name {
			return &sch.Elements[idx]
		}
	}
	return nil
}

func (sch *Schema) GetType(name string) Type {
	for idx, typ := range sch.ComplexTypes {
		if typ.Name == name {
			return &sch.ComplexTypes[idx]
		}
	}
	for idx, typ := range sch.SimpleTypes {
		if typ.Name == name {
			return &sch.SimpleTypes[idx]
		}
	}
	for idx, typ := range sch.AttributeGroups {
		if typ.Name == name {
			return &sch.AttributeGroups[idx]
		}
	}
	if IsStaticType(name) {
		return StaticType(name)
	}
	return nil
}

func (sch *Schema) GoPackageName() string {
	if sch.goPackageNameOverride != "" {
		return sch.goPackageNameOverride
	}
	xmlnsPrefix := sch.Xmlns.PrefixByUri(sch.TargetNamespace)
	if xmlnsPrefix == "" {
		xmlnsPrefix = strings.TrimSuffix(filepath.Base(sch.filePath), ".xsd")
	}
	return strings.ReplaceAll(strings.ReplaceAll(xmlnsPrefix, "-", "_"), ".", "_")
}

func (sch *Schema) GoImportsNeeded() []string {
	imports := []string{}
	if sch.encodingXmlImportNeeded() {
		imports = append(imports, "encoding/xml")
	}
	if sch.UsesTimeTypes() {
		// The helper code for the XSD date and time types uses these packages.
		imports = append(imports, "fmt", "regexp", "strings", "time")
	}
	used := sch.usedForeignModules()
	for name, importedMod := range sch.importedModules {
		if !used[name] {
			// The import was registered for a reference, but no generated field names the package.
			// For example, a ref to an xs:date element of another schema uses the local XsdDate type.
			continue
		}
		imports = append(imports, fmt.Sprintf("%s/%s", sch.ModulesPath, importedMod.GoPackageName()))
	}
	sort.Strings(imports)
	return imports
}

// usedForeignModules returns the package names that the generated fields of this schema use as a prefix.
func (sch *Schema) usedForeignModules() map[string]bool {
	used := map[string]bool{}
	add := func(attributes []Attribute, elements []Element) {
		for _, attr := range attributes {
			if m := attr.GoForeignModule(); m != "" {
				used[strings.TrimSuffix(m, ".")] = true
			}
		}
		for _, el := range elements {
			if m := el.GoForeignModule(); m != "" {
				used[strings.TrimSuffix(m, ".")] = true
			}
		}
	}
	for _, el := range sch.ExportableElements() {
		add(el.Attributes(), el.Elements())
	}
	for _, ct := range sch.ExportableComplexTypes() {
		add(ct.Attributes(), ct.Elements())
	}
	return used
}

func (sch *Schema) registerImportedModule(module *Schema) {
	sch.importedModules[module.GoPackageName()] = module
}

// Some elements are not defined at the top-level, rather these are inlined in the complexType definitions
func (sch *Schema) registerInlinedElement(el *Element, parentElement *Element) {
	if sch.isElementInlined(el) {
		if el.Name == "" {
			panic("Not implemented: found inlined xsd:element without @name attribute")
		}
		el.prefixNameWithParent(parentElement)
		sch.inlinedElements = append(sch.inlinedElements, *el)
	}
}

func (sch *Schema) isElementInlined(el *Element) bool {
	found := false
	for idx := range sch.Elements {
		e := &sch.Elements[idx]
		if e == el {
			found = true
			break
		}
	}
	return !found
}

type Import struct {
	XMLName        xml.Name `xml:"http://www.w3.org/2001/XMLSchema import"`
	Namespace      string   `xml:"namespace,attr"`
	SchemaLocation string   `xml:"schemaLocation,attr"`
	ImportedSchema *Schema  `xml:"-"`
}

func (i *Import) load(ws *Workspace, baseDir string) (err error) {
	if i.SchemaLocation != "" {
		i.ImportedSchema, err =
			ws.loadXsd(filepath.Join(baseDir, i.SchemaLocation), true)
	}
	return
}

type Include struct {
	XMLName        xml.Name `xml:"http://www.w3.org/2001/XMLSchema include"`
	Namespace      string   `xml:"namespace,attr"`
	SchemaLocation string   `xml:"schemaLocation,attr"`
	IncludedSchema *Schema  `xml:"-"`
}

func (i *Include) load(ws *Workspace, baseDir string) (err error) {
	if i.SchemaLocation != "" {
		i.IncludedSchema, err =
			ws.loadXsd(filepath.Join(baseDir, i.SchemaLocation), false)
	}
	return
}
