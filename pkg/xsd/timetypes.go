package xsd

import (
	"strconv"
	"sync"
)

// timeTypeNames are the names of the generated date and time types and of the helper functions,
// constants and variables in the template block {{ if .UsesTimeTypes }}.
// The names get a suffix when the schema declares a type or an element with the same Go name.
type timeTypeNames struct {
	Date        string
	DateTime    string
	Time        string
	NewDate     string
	NewDateTime string
	NewTime     string
	Parse       string
	ParseZone   string
	ZonePattern string
	DateRE      string
	DateTimeRE  string
	TimeRE      string
}

var defaultTimeTypeNames = timeTypeNames{
	Date:        "XsdDate",
	DateTime:    "XsdDateTime",
	Time:        "XsdTime",
	NewDate:     "NewXsdDate",
	NewDateTime: "NewXsdDateTime",
	NewTime:     "NewXsdTime",
	Parse:       "parseXsdTemporal",
	ParseZone:   "parseXsdZone",
	ZonePattern: "xsdZonePattern",
	DateRE:      "xsdDateRE",
	DateTimeRE:  "xsdDateTimeRE",
	TimeRE:      "xsdTimeRE",
}

func (n *timeTypeNames) all() []*string {
	return []*string{&n.Date, &n.DateTime, &n.Time, &n.NewDate, &n.NewDateTime, &n.NewTime,
		&n.Parse, &n.ParseZone, &n.ZonePattern, &n.DateRE, &n.DateTimeRE, &n.TimeRE}
}

// declaredGoNames returns the Go names of the types and top-level elements that the generated package declares.
func (sch *Schema) declaredGoNames() map[string]bool {
	names := map[string]bool{}
	for _, el := range sch.ExportableElements() {
		names[el.GoName()] = true
	}
	for _, ct := range sch.ExportableComplexTypes() {
		names[ct.GoName()] = true
	}
	for _, st := range sch.ExportableSimpleTypes() {
		names[st.GoName()] = true
		// The template writes one constant for each enumeration value: the Go name of the simple type
		// and the Go name of the value, for example XsdDate for the simple type Xsd and the value Date.
		for _, enum := range st.Enums() {
			names[st.GoName()+enum.GoName()] = true
		}
	}
	return names
}

// TimeTypeNames returns the names for the generated date and time types of this package.
// The default names are used, unless the schema declares a type or an element with one of these Go names.
// Then all names get the same number suffix, for example XsdDate2.
func (sch *Schema) TimeTypeNames() timeTypeNames {
	if sch.timeTypeNames != nil {
		return *sch.timeTypeNames
	}
	declared := sch.declaredGoNames()
	names := defaultTimeTypeNames
	for suffix := 2; ; suffix++ {
		collision := false
		for _, p := range names.all() {
			if declared[*p] {
				collision = true
			}
		}
		if !collision {
			cached := names
			sch.timeTypeNames = &cached
			return names
		}
		s := strconv.Itoa(suffix)
		names = defaultTimeTypeNames
		for _, p := range names.all() {
			*p = *p + s
		}
	}
}

// renameTimeGoType returns the name of the generated date or time type of this schema for a built-in name.
func (sch *Schema) renameTimeGoType(name string) string {
	if sch == nil || !isTimeGoType(name) {
		return name
	}
	n := sch.TimeTypeNames()
	switch name {
	case timeGoTypeDate:
		return n.Date
	case timeGoTypeDateTime:
		return n.DateTime
	case timeGoTypeTime:
		return n.Time
	}
	return name
}

// generatedPackage is the schema of the package that the template is writing now.
//
// An extension can compile the particles of a base type of another schema again. Then the schema pointer
// of a shared element or attribute is the schema of the derived type, not the schema of the package that
// writes the field. The name of a generated date or time type must be the name of the package that writes it.
// So the template sets this variable before it writes a package, and the name methods use it.
// The mutex makes sure that two renders in the same process do not use the variable at the same time.
var generatedPackage *Schema

// generatedPackageMu makes sure that only one render uses generatedPackage at a time.
// GenerateTypes calls LockGeneratedPackage before it writes a package, and UnlockGeneratedPackage after it.
var generatedPackageMu sync.Mutex

// LockGeneratedPackage tells the name methods which package the template writes now.
// It blocks until no other render uses the name methods.
func LockGeneratedPackage(sch *Schema) {
	generatedPackageMu.Lock()
	generatedPackage = sch
}

// UnlockGeneratedPackage ends the render that called LockGeneratedPackage.
func UnlockGeneratedPackage() {
	generatedPackage = nil
	generatedPackageMu.Unlock()
}

// packageForTimeTypeNames returns the schema whose names of the generated date and time types apply.
func packageForTimeTypeNames(own *Schema) *Schema {
	if generatedPackage != nil {
		return generatedPackage
	}
	return own
}
