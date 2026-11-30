package example

import (
	"encoding/json"
)

// JSONMarshalStructWithoutExportedFields contains a struct without exported fields.
func JSONMarshalStructWithoutExportedFields() {
	var err error

	var withoutExportedFields struct {
		privateField            bool
		ExportedButOmittedField bool `json:"-"`
	}
	_, err = json.Marshal(withoutExportedFields) // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_ = err
}

type embeddedUnexportedPrivate struct {
	privateField bool
}

type embeddedUnexportedInt struct {
	I int
}

type embeddedUnexportedFloat struct {
	F float64
}

type embeddedUnexportedChan struct {
	C chan int
}

// JSONMarshalStructWithEmbeddedUnexportedStruct contains a struct, which only
// exports fields through an embedded struct of an unexported type. The
// promoted fields are checked, but they do not count as exported fields of the
// struct for the report-no-exported flag (see
// https://github.com/breml/errchkjson/issues/93).
func JSONMarshalStructWithEmbeddedUnexportedStruct() {
	var err error

	_, err = json.Marshal(struct{ embeddedUnexportedPrivate }{}) // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_, err = json.Marshal(struct{ embeddedUnexportedInt }{})     // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_, err = json.Marshal(struct{ embeddedUnexportedFloat }{})   // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_, err = json.Marshal(struct{ *embeddedUnexportedFloat }{})  // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_, _ = json.Marshal(struct{ embeddedUnexportedInt }{})       // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "Error return value of `encoding/json.Marshal` is not checked: struct does not export any field"
	_, _ = json.Marshal(struct{ embeddedUnexportedFloat }{})     // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
	_, err = json.Marshal(struct{ embeddedUnexportedChan }{})    // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "`encoding/json.Marshal` for unsupported type `chan int` found"
	_ = err

	var _, errVar = json.Marshal(struct{ privateField int }{}) // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_ = errVar
}

// JSONMarshalStructWithoutExportedFields contains a struct without exported fields.
func JSONMarshalStructWithNestedStructWithoutExportedFields() {
	var err error

	var withNestedStructWithoutExportedFields struct {
		ExportedStruct struct {
			privatField bool
		}
	}
	_, err = json.Marshal(withNestedStructWithoutExportedFields)
	_ = err
}

type recursiveEmbedded struct {
	N *recursiveEmbedded
}

// JSONMarshalRecursiveStructWithoutExportedFields contains a struct without
// exported fields, which is recursive because of a promoted field.
func JSONMarshalRecursiveStructWithoutExportedFields() {
	var err error

	_, _ = json.Marshal(struct{ recursiveEmbedded }{})   // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "Error return value of `encoding/json.Marshal` is not checked: unsafe recursive type `noexport.recursiveEmbedded` found"
	_, _ = json.Marshal(&struct{ recursiveEmbedded }{})  // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "Error return value of `encoding/json.Marshal` is not checked: unsafe recursive type `noexport.recursiveEmbedded` found"
	_, err = json.Marshal(struct{ recursiveEmbedded }{}) // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field"
	_ = err
}
