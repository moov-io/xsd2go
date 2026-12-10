# XSD2Go - Automatically generate golang xml parser based on XSD
This project is a fork of https://github.com/GoComply/xsd2go.

## Installation

```
go install github.com/moov-io/xsd2go/cli/moovio_xsd2go@latest
```

## Usage

```
moovio_xsd2go convert ${xsdFile} ${goModule} ${outputDir} [options]
```

| Argument | Meaning |
|----------|---------|
| `xsdFile` | Path to the XSD file. |
| `goModule` | Go module path of the project that holds the generated code, for example `github.com/acme/app`. |
| `outputDir` | Folder for the generated code. Use a path inside the module, relative to the module root, for example `gen`. The import path of a generated package is `goModule/outputDir/PACKAGE`. |

The options are:

| Option | Meaning |
|--------|---------|
| `--xmlns-override='XMLNS=GOPKGNAME'` | Set the Go package name for one XML namespace. Repeat the option for more than one namespace. |
| `--template-name=PATH` | Template to use instead of the built-in template. Repeat the option to use more than one template. |
| `--output-file=NAME` | Name of the generated file for templates that do not set their own name (see custom templates below). The default is `models.go`. |

### Example with an ISO 20022 message

The ISO 20022 message definitions are XSD files. For example, download `pacs.008.001.08.xsd` from the [ISO 20022 message catalogue](https://www.iso20022.org/iso-20022-message-definitions) or from the schema package of your payment network. Run this command in the root of your Go module (`github.com/acme/app`):

```
moovio_xsd2go convert \
   pacs.008.001.08.xsd \
   github.com/acme/app \
   gen \
   --xmlns-override='urn:iso:std:iso:20022:tech:xsd:pacs.008.001.08=pacs008'
```

The command writes `gen/pacs008/models.go`. Import it with `github.com/acme/app/gen/pacs008`.

### Namespace mapping

By default, the Go package name comes from the prefix that the XSD file gives to its target namespace. If the file has no prefix for that namespace, the name comes from the file name. ISO 20022 files use a default namespace (`xmlns="urn:iso:std:..."`), so the package name for `pacs.008.001.08.xsd` is `pacs_008_001_08`.

Use `--xmlns-override` to choose a different name. The value has the form `XMLNS=GOPKGNAME`. `XMLNS` is the target namespace URI of the XSD, and `GOPKGNAME` is the Go package name. In the example above, the namespace `urn:iso:std:iso:20022:tech:xsd:pacs.008.001.08` gets the package name `pacs008`.

### Output layout

The tool writes one Go package for each XSD schema that has elements or types. A package goes in its own folder:

```
${outputDir}/${package}/${output-file}
```

With the namespace override in the example above, the tool writes `gen/pacs008/models.go`. Without the override, it writes `gen/pacs_008_001_08/models.go`.

### Custom templates

The built-in template is `/pkg/template/types.tmpl`. It is part of the program, and you do not need to have a copy of it on disk. The tool uses it when you do not set `--template-name`.

A custom template is a Go `text/template` file. The path of a custom template is relative to the working directory where you run the command (or an absolute path on disk). For example, to use `templates/types.tmpl` in your project:

```
moovio_xsd2go convert pacs.008.001.08.xsd github.com/acme/app gen \
   --template-name=templates/types.tmpl \
   --output-file=models.go
```

You can set `--template-name` more than once. The tool runs each template and writes one file for each template. The tool picks the output file name for each template in this way:

1. If the template file name ends with `.tgo` or `.go.tmpl`, the output file is the same name with the suffix changed to `.go`. For example, `templates/helpers.tgo` and `templates/helpers.go.tmpl` both write `helpers.go`.
2. Otherwise, the output file is the `--output-file` name (`models.go` by default).

Each template needs its own output file name. If two templates have the same output file name, the second one overwrites the first. Give extra templates a `.tgo` or `.go.tmpl` name to prevent this.

### Namespace on the root element

When a schema sets `elementFormDefault="qualified"` and has a `targetNamespace`, the built-in template writes a `MarshalXML` method for each top-level element. The method writes `xmlns="TARGET-NAMESPACE"` on the element. The local elements below it use this namespace as the default namespace, as the schema requires. Before this change, an element that was built in code was written with no namespace, and an XSD validator did not accept the output.

* Reading is not strict. The `XMLName` tag of the struct has no namespace, so the decoder accepts an element with no namespace, with the namespace of the schema, or with another namespace.
* Writing is strict. The root element always has the namespace of the schema. An `xmlns` attribute that the caller sets on the start element is replaced.
* A custom template does not get the method, unless the template has the same code. Use `.RootNamespace` in a template. It returns the namespace to write, or an empty string when the schema does not qualify its local elements.
* If a schema has a `targetNamespace` and top-level elements, but does not set `elementFormDefault="qualified"`, the tool prints a warning and does not write the method. The encoder of Go cannot write `xmlns=""` on the local elements in this case.
* A top-level element that is also the type of a field of another struct repeats the same `xmlns` on that field. This is valid XML and the meaning does not change.
* If you add your own `MarshalXML` method for a top-level element, for example in a script that runs after the tool, remove it or the generated code does not compile (duplicate method).

### Date and time types

The built-in template maps `xs:date`, `xs:dateTime` and `xs:time` to the types `XsdDate`, `XsdDateTime` and `XsdTime`. The template writes these types in each generated package that uses them. A simple type that restricts one of them is an alias, for example `type ISODate = XsdDate`.

If the schema declares a type, a top-level element or an enumeration constant with the Go name `XsdDate`, `XsdDateTime`, `XsdTime`, or with the name of a helper of these types, all these generated names get the same number suffix, for example `XsdDate2`. The suffix is the smallest number that gives no collision. The suffix is chosen for each generated package. A field uses the names of the package that contains the field, also when a base type of another schema is extended.

Each type is a `string` that keeps the exact text of the value, including the fraction of a second and the time zone. The generated code does not choose a time zone. The types have these functions:

* `MarshalText` and `UnmarshalText` check the value against the XSD format, so `encoding/xml` reads and writes the exact text. An empty value, a value with the wrong format and a value that is not a real date or time (for example `2023-02-30`) are errors. This includes a field that was not set, unless the field is a pointer, a slice, or an attribute with `use="optional"`. An attribute with no `use` is optional in XSD, but the generated code writes it as a required attribute, so an attribute of a date or time type that was not set is also an error.
* `Time()` returns a `time.Time`. A value with no time zone is read as UTC. `TimeIn(loc)` reads a value with no time zone in `loc`. A time zone in the value is always used. The date part of the `time.Time` for an `XsdTime` is `0000-01-01`.
* `NewXsdDate(t)`, `NewXsdDateTime(t)` and `NewXsdTime(t)` write a `time.Time` with the UTC offset of its location. `NewXsdDate` writes no time zone.

The year must have four digits, and the time `24:00:00` is the end of the day. A facet in the XSD (for example a `pattern` that allows only `Z` as the time zone) is not checked.

Use a custom template if you need other types, for example to use `time.Time` in a fixed time zone.

#### Custom templates

A custom template gets the new types if it uses `.GoImportsNeeded`, `.GoTypeName` (elements) or `.GoType` (attributes). `.GoImportsNeeded` now returns `fmt`, `regexp`, `strings` and `time` when the package uses the date and time types. `.GoTypeName` and `.GoType` return `XsdDate`, `XsdDateTime` or `XsdTime` for them. For an element that refers to an `xs:date`, `xs:dateTime` or `xs:time` element in another package, `.GoForeignModule` now returns an empty string, so the field uses the type of its own package. Each package writes its own types. Do one of these:

* Copy the `{{ if .UsesTimeTypes }}` block from `pkg/template/types.tmpl` into the template, so that the types exist. Also write a simple type that restricts one of them as an alias: `type {{ .GoName }} {{ if .IsAlias }}= {{ end }}{{ .GoTypeName }}`. A defined type, such as `type ISODate XsdDate`, does not have the `MarshalText` and `UnmarshalText` methods, so the value is lost when the XML is read or written.
* Map the date and time type names to your own types. If the template uses `.GoImportsNeeded`, the imports `fmt`, `regexp` and `strings` are then not used (and `time`, if your types do not use it), and the code does not compile unless you run `goimports`. Remove these imports, or do not use `.GoImportsNeeded`. Do not also write an import of `time` in the template.

Before this change, the generated code used `time.Time` and did not import `time`, so a template or a script that added the import must be changed.

#### Known limits

* The helper code for the date and time types imports the packages `fmt`, `regexp`, `strings` and `time`. If a foreign schema has one of these package names, and a generated field uses that package, the generated file imports two packages with the same name, and the code does not compile. Use `--xmlns-override` to give the foreign schema another package name.

### Known limits of the namespace on the root element

* Only the root element gets the namespace. A local element of a type that is declared in a schema with another target namespace is written in the namespace of the root, and not in the namespace of the other schema. An element that refers (`ref`) to a top-level element of another schema has the same limit.
* The tool reads `elementFormDefault` of the main schema only. It does not read the `form` attribute of a local element, and it does not read a different `elementFormDefault` in an included file.
* A value that was read from XML in another namespace keeps that namespace on its nested elements (the `XMLName` field of each nested struct), and the encoder writes it again. Only the root element is changed.

