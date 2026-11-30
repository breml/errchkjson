package example

import (
	"encoding/json"
	"io/ioutil"
)

type versionChan struct {
	C chan int
}

type versionInt struct {
	I int
}

type versionMethod struct {
	C chan int
}

func (*versionMethod) UnmarshalJSON([]byte) error { return nil }

type versionIsZero struct {
	C chan int
}

func (versionIsZero) IsZero() bool { return false }

// VersionExportedMethod is a struct of an exported type with a method.
type VersionExportedMethod struct {
	C chan int
}

func (*VersionExportedMethod) UnmarshalJSON([]byte) error { return nil }

// VersionMeta is embedded with the `inline` option (as common for Kubernetes).
type VersionMeta struct {
	C chan int
}

// VersionID hides an embedded struct with the same JSON object name.
type VersionID struct {
	N int
}

type versionNamed struct {
	versionMethod `json:"in"`
}

type versionNever struct {
	VersionID     `json:"A"`
	versionMethod `json:"A"`
}

type versionInline struct {
	versionChan
	C versionInt `json:",inline"`
}

type versionEmbed struct {
	versionChan
	C versionInt `json:",embed"`
}

type versionDeep struct {
	versionChan
}

type versionHiddenByMethods struct {
	versionDeep
	versionMethodInt `json:"C"`
}

type versionMethodInt struct {
	I int
}

func (*versionMethodInt) UnmarshalJSON([]byte) error { return nil }

// JSONMarshalVersionSpecificFields contains test cases for fields, which are
// not encoded by all versions of encoding/json. A type is only unsupported, if
// the encoding fails with all of them.
func JSONMarshalVersionSpecificFields() {
	var err error

	_, _ = json.Marshal(versionNamed{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionNamed{})           // err is checked
	_, _ = json.Marshal(versionInline{})            // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionInline{})          // err is checked
	_, _ = json.Marshal(versionEmbed{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionEmbed{})           // err is checked
	_, _ = json.Marshal(versionHiddenByMethods{})   // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionHiddenByMethods{}) // err is checked

	// The field with the unsupported type is not encoded by any version.
	_, _ = json.Marshal(versionNever{})   // want "Error return value of `encoding/json.Marshal` is not checked$"
	_, err = json.Marshal(versionNever{}) // err is checked

	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		X VersionMeta `json:",inline"`
	}{})
	_ = err
}

type pointerReceiver struct{}

func (*pointerReceiver) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }

type recursive struct {
	Next *recursive
}

type recursiveBeforeChan struct {
	Next *recursiveBeforeChan
	C    chan int
}

type embeddedFloat struct {
	F float64
}

type embeddedChan struct {
	C chan int
}

// JSONMarshalV1 contains test cases for marshaler methods with a pointer
// receiver, recursive types and promoted fields. The error is never reported
// as safe to omit.
func JSONMarshalV1() {
	var err error

	_, _ = json.Marshal(pointerReceiver{})    // want "Error return value of `encoding/json.Marshal` is not checked$"
	_, _ = json.Marshal(&pointerReceiver{})   // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `nosafe.pointerReceiver` found"
	_, err = json.Marshal(&pointerReceiver{}) // err is checked

	_, _ = json.Marshal(recursive{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsafe recursive type `nosafe.recursive` found"
	_, err = json.Marshal(recursive{})           // err is checked
	_, err = json.Marshal(recursiveBeforeChan{}) // want "`encoding/json.Marshal` for unsupported type `chan int` found"

	_, _ = json.Marshal(struct{ embeddedFloat }{})   // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
	_, err = json.Marshal(struct{ embeddedFloat }{}) // err is checked
	_, err = json.Marshal(struct{ embeddedChan }{})  // want "`encoding/json.Marshal` for unsupported type `chan int` found"

	// Fields, which are hidden by an other field, are not encoded.
	_, err = json.Marshal(struct { // err is checked
		embeddedChan
		C int
	}{})
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked$"
		embeddedFloat
		F int
	}{})
	_ = err
}

// JSONMarshalNestedCalls contains test cases for JSON calls inside of other
// statements and calls.
func JSONMarshalNestedCalls() error {
	enc := json.NewEncoder(ioutil.Discard)
	defer enc.Encode(1)   // want "Error return value of `\\(\\*encoding/json.Encoder\\).Encode` is not checked$"
	defer enc.Encode(1.5) // want "Error return value of `\\(\\*encoding/json.Encoder\\).Encode` is not checked: unsafe type `float64` found"
	go enc.Encode(1)      // want "Error return value of `\\(\\*encoding/json.Encoder\\).Encode` is not checked$"

	var _, errVar = json.Marshal(1)
	_ = errVar
	if enc.Encode(1) != nil { // the error is compared
		return nil
	}
	_ = enc.Encode(func() int { // want "Error return value of `\\(\\*encoding/json.Encoder\\).Encode` is not checked$"
		_, _ = json.Marshal(1.5) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
		return 0
	}())

	return run(func() {
		_, _ = json.Marshal(1.5) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
	})
}

func run(f func()) error {
	f()
	return nil
}
