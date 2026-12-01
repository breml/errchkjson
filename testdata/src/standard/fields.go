package example

import "encoding/json"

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

type versionNext struct {
	versionMethod `json:"in"`
	D             chan int
}

// JSONMarshalVersionSpecificFields contains test cases for fields, which are
// not encoded by all versions of encoding/json: Go 1.26 (the same as Go 1.27
// with GOEXPERIMENT=nojsonv2), Go 1.26 with GOEXPERIMENT=jsonv2 and Go 1.27. A
// type is only unsupported, if the encoding fails with all of them.
func JSONMarshalVersionSpecificFields() {
	var err error

	// Encoding only fails with some versions.
	_, _ = json.Marshal(versionNamed{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionNamed{})           // err is checked
	_, _ = json.Marshal(versionInline{})            // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionInline{})          // err is checked
	_, _ = json.Marshal(versionEmbed{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionEmbed{})           // err is checked
	_, _ = json.Marshal(versionHiddenByMethods{})   // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(versionHiddenByMethods{}) // err is checked

	// The field with the unsupported type is not encoded by any version.
	_, err = json.Marshal(versionNever{}) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"

	// The same applies to nested types.
	_, _ = json.Marshal([]versionInline{})             // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal([]versionInline{})           // err is checked
	_, _ = json.Marshal(map[string]versionInline{})    // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(map[string]versionInline{})  // err is checked
	_, _ = json.Marshal(struct{ V versionInline }{})   // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(struct{ V versionInline }{}) // err is checked

	// A type, which is unsupported by some versions, does not hide a type,
	// which is unsupported by all versions.
	_, err = json.Marshal(versionNext{}) // want "`encoding/json.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(struct {       // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		V versionExportedInline
		F float64
		C chan int
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		V versionExportedInline
		versionChan
	}{})

	// But it takes precedence over an unsafe type.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
		V versionExportedInline
		F float64
	}{})

	// Fields, which fail with different versions, fail with all versions
	// together.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		VersionMeta `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		X VersionMeta `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		X VersionMeta `json:",embed"`
	}{})

	// The embedded fields can be hidden.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
		X VersionMeta `json:",inline"`
		C int
	}{})
	_, err = json.Marshal(struct { // err is checked
		X VersionMeta `json:",embed"`
		C int
	}{})
	_, err = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
		VersionMeta `json:",inline"`
		C           int
	}{})

	// Embedded structs of unexported types with methods are not encoded as
	// regular field by the versions based on encoding/json/v2. The method
	// IsZero is only considered with the `omitzero` option.
	_, err = json.Marshal(struct { // err is checked
		versionIsZero `json:"a,omitzero"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		versionIsZero `json:"a"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		VersionExportedMethod `json:"a"`
	}{})

	// Go 1.26 with GOEXPERIMENT=jsonv2 ignores fields with the options
	// `inline` or `unknown`, which can not be embedded.
	_, err = json.Marshal(struct { // err is checked
		C chan int `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		X versionChan `json:"x,inline"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		X versionChan `json:",unknown"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		VersionMeta `json:",unknown"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		P **versionChan `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		M map[int]chan int `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		M map[marshalText]chan int `json:",inline"`
	}{})

	// As of Go 1.27, such fields with the `embed` option are regular fields.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		C chan int `json:",embed"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		X versionChan `json:"x,embed"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		P **versionChan `json:",embed"`
	}{})

	// A map with string keys is embedded. Only the least nested one is
	// encoded, if there are multiple.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		M map[string]chan int `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		M *map[string]chan int `json:",embed"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		M map[string]chan int `json:",inline"`
		N map[string]int      `json:",inline"`
	}{})

	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		M *map[string]chan int `json:",inline"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		VersionNestedMap
		N map[string]chan int `json:",inline"`
	}{})

	// Except for keys with methods.
	_, err = json.Marshal(struct { // err is checked
		M map[versionKey]chan int `json:",inline"`
	}{})

	// A field with a JSON name is not embedded and can not be hidden by a
	// field with the name of the promoted field.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		X versionChan `json:"x,embed"`
		C int
	}{})

	// The type of C is only encoded by the versions, which do not embed it. It
	// is unsupported by all of these versions, while the other one encodes
	// the promoted field instead.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		versionChan
		C versionIgnoredChan `json:",inline"`
	}{})

	// A type, which is only considered by the second pass, does not replace
	// an unsupported type found by the first pass.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsupported type `chan int` found"
		promotedFloat
		V versionExportedInline
	}{})

	// Options, which are quoted or followed by other characters.
	_, err = json.Marshal(struct { // err is checked
		C chan int `json:",'inline'"`
	}{})
	_, err = json.Marshal(struct { // err is checked
		C chan int `json:",inline:x"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		C chan int `json:",case:inline"`
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		C chan int `json:",inlined"`
	}{})
	_ = err
}

// VersionNestedMap contains a more nested map.
type VersionNestedMap struct {
	M map[string]int `json:",inline"`
}

type versionKey string

func (versionKey) MarshalText() ([]byte, error) { return nil, nil }

type versionIgnoredChan struct {
	D chan int `json:",inline"`
}

type versionExportedInline struct {
	VersionMeta
	C versionInt `json:",inline"`
}

type conflictInt struct {
	C int `json:"C"`
}

type conflictChan struct {
	C chan int `json:"C"`
}

type conflictChanMiddle struct {
	conflictChan
}

type conflictOuter struct {
	conflictChanMiddle
}

// ConflictLeft and ConflictRight both embed ConflictBase.
type ConflictLeft struct {
	ConflictBase
}

// ConflictRight and ConflictLeft both embed ConflictBase.
type ConflictRight struct {
	ConflictBase
}

// ConflictBase is embedded twice, its fields hide each other.
type ConflictBase struct {
	ConflictNested
	C chan int
}

// ConflictNested is only visited once, because ConflictBase is.
type ConflictNested struct {
	F float64
}

// OrderExported is an embedded struct, its fields are checked in the order of
// their definition.
type OrderExported struct {
	F float64
}

type pathLevel4 struct {
	A, B, C int
	F       float64
}

type pathLevel3 struct{ pathLevel4 }

type pathLevel2 struct {
	A int
	pathLevel3
	PathLevelOther
}

// PathLevelOther is embedded next to pathLevel3.
type PathLevelOther struct {
	X int
	G chan int
}

type pathOther2 struct{ PathLevelOther }

type pathOther1 struct{ pathOther2 }

type pathLevel1 struct{ pathLevel2 }

// UnexportedExportedMiddle is embedded in a struct of an unexported type.
type UnexportedExportedMiddle struct {
	F float64
}

type unexportedOuter struct {
	UnexportedExportedMiddle
}

// JSONMarshalFieldConflicts contains test cases for fields with the same JSON
// object name and for the order, in which promoted fields are checked.
func JSONMarshalFieldConflicts() {
	var err error

	// The less nested field wins, even if only the more nested one has a name
	// in the struct tag.
	_, err = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
		conflictChan
		C int
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		conflictInt
		C chan int
	}{})
	_, err = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
		conflictOuter
		conflictInt
	}{})

	// A struct, which is embedded twice at the same depth, hides itself, but
	// the structs embedded in it are only visited once.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
		ConflictLeft
		ConflictRight
	}{})

	// Promoted fields are checked in the order of their definition.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
		OrderExported
		C chan int
	}{})

	// Embedded structs in multiple levels.
	_, err = json.Marshal(struct{ pathLevel1 }{}) // err is checked
	_, err = json.Marshal(struct{ pathOther1 }{}) // want "`encoding/json.Marshal` for unsupported type `chan int` found"

	// Fields promoted by an exported type embedded in a struct of an
	// unexported type must not hide findings for later fields.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		unexportedOuter
		C chan int
	}{})

	// Only `json:"-"` ignores a field, `json:"-,"` sets the name.
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		C chan int `json:"-,"`
	}{})

	// Names with digits and punctuation are valid.
	_, err = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
		versionDeep
		versionC1
		X int `json:"c1"`
		Y int `json:"a/b.c"`
		Z int `json:"C"`
	}{})
	_ = err
}

type versionC1 struct {
	X chan int `json:"c1"`
	Y chan int `json:"a/b.c"`
}

// JSONMarshalFormatOptionFields contains test cases for the `format` option on
// fields, which are unsafe or embedded.
func JSONMarshalFormatOptionFields() {
	var err error

	// The error in the struct tag takes precedence over an unsafe type.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsafe struct tag option `format:x` on field `F` found"
		F float64 `json:",format:x"`
	}{})

	// Embedded non-struct types are regular fields.
	_, _ = json.Marshal(struct { // want "Error return value of `encoding/json.Marshal` is not checked: unsafe struct tag option `format:x` on field `FormatInt` found"
		FormatInt `json:",format:x"`
	}{})

	// An error in the struct tag of an embedded struct of an unexported type
	// is found before later fields.
	_, err = json.Marshal(struct { // err is checked
		embeddedUnexportedFormat `json:"e,format:x"`
		C                        chan int
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		embeddedUnexportedFormat `json:",format:x"`
		C                        chan int
	}{})
	_, err = json.Marshal(struct { // want "`encoding/json.Marshal` for unsupported type `chan int` found"
		promotedFloat `json:",format:x"`
		C             chan int
	}{})
	_ = err
}

// FormatInt is an embedded non-struct type.
type FormatInt int

type addressableInner struct {
	V pointerReceiverJSON
}

type addressableNested struct {
	P *addressableInner
}

type addressableCycle struct {
	Next *addressableCycle
	V    pointerReceiverChan
}

type addressableMiddle struct {
	addressableInner
}

// JSONMarshalAddressableNested contains test cases for the addressability of
// nested values and for the order of the checks for maps.
func JSONMarshalAddressableNested() {
	var err error

	// A value behind a pointer can be addressed, even if the pointer can not.
	_, _ = json.Marshal(addressableNested{})            // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `standard.pointerReceiverJSON` found"
	_, _ = json.Marshal(map[string]*addressableInner{}) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `standard.pointerReceiverJSON` found"
	_, _ = json.Marshal(struct{ *addressableMiddle }{}) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `standard.pointerReceiverJSON` found"

	// The argument can not be addressed, the next value can.
	_, err = json.Marshal(addressableCycle{}) // want "`encoding/json.Marshal` for unsupported type `chan int` found"

	// An unsupported type takes precedence over an unsafe map key, which
	// takes precedence over an unsafe type.
	_, err = json.Marshal(map[marshalText]chan int{}) // want "`encoding/json.Marshal` for unsupported type `chan int` found"
	_, _ = json.Marshal(map[marshalText]float64{})    // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `standard.marshalText` as map key found"
	_ = err
}
