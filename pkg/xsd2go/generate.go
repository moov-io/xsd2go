package xsd2go

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/moov-io/xsd2go/pkg/template"
	"github.com/moov-io/xsd2go/pkg/xsd"
)

// defaultOutputFile is the output file name used when no name is given.
const defaultOutputFile = "models.go"

// outputFileName returns the file name to write for one template.
//
// A template named NAME.tgo or NAME.go.tmpl writes to NAME.go in the package directory.
// Other templates write to defaultName.
func outputFileName(templateName, defaultName string) string {
	base := path.Base(filepath.ToSlash(templateName))
	if strings.HasSuffix(base, ".go.tmpl") {
		return strings.TrimSuffix(base, ".go.tmpl") + ".go"
	}
	if strings.HasSuffix(base, ".tgo") {
		return strings.TrimSuffix(base, ".tgo") + ".go"
	}
	return defaultName
}

func Convert(xsdPath, goModule, outputDir string, xmlnsOverrides []string, templateNames []string, outputFile string) error {
	if len(templateNames) == 0 {
		templateNames = []string{"/pkg/template/types.tmpl"}
	}
	if outputFile == "" {
		outputFile = defaultOutputFile
	}
	for _, templateName := range templateNames {
		// Work out the name for each template on its own, so one template does not change the name of the next.
		fileName := outputFileName(templateName, outputFile)

		fmt.Printf("Processing '%s'\n", xsdPath)
		fmt.Printf("Cmd: moovio_xsd2go convert "+
			"%s %s %s --xmlns-override=%s --template-name=%s --output-file=%s \n",
			xsdPath,
			goModule,
			outputDir,
			xmlnsOverrides,
			templateName,
			fileName,
		)

		ws, err := xsd.NewWorkspace(fmt.Sprintf("%s/%s", goModule, outputDir), xsdPath, xmlnsOverrides)
		if err != nil {
			return err
		}

		for _, sch := range ws.Cache {
			if sch.Empty() {
				continue
			}

			if err := template.GenerateTypes(sch, outputDir, fileName, templateName); err != nil {
				return err
			}
		}
	}

	return nil
}
