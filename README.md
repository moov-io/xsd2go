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

### Known limits for date and time types

The built-in template maps `xs:date`, `xs:dateTime` and `xs:time` to `time.Time`, and it writes a simple type that restricts one of them as `type NAME time.Time`. These types have two limits:

* The generated file uses `time.Time` but does not import the `time` package. Run `goimports -w` on the generated files, or add the import yourself.
* A type such as `type ISODate time.Time` does not keep the text methods of `time.Time`. The XML decoder does not read the value into the field, and the encoder writes an empty element. If your XSD files have date or time fields, use a custom template, or replace these types in the generated code with types that have `MarshalText` and `UnmarshalText` methods.
