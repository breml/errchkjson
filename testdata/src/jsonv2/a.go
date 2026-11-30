package jsonv2

import (
	"bytes"
	stdjson "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"io"
	"time"
	"unsafe"

	expjsontext "github.com/go-json-experiment/json/jsontext"
)

type marshalText struct{}

func (_ marshalText) MarshalText() ([]byte, error) {
	return []byte(`mt`), nil
}

type marshalJSONTo struct{}

func (_ marshalJSONTo) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String("mjt"))
}

type appendText struct{}

func (_ appendText) AppendText(b []byte) ([]byte, error) {
	return append(b, `at`...), nil
}

type ptrMarshalJSON struct{ A int }

func (_ *ptrMarshalJSON) MarshalJSON() ([]byte, error) {
	return []byte(`"pmj"`), nil
}

type ptrMarshalText struct{ A int }

func (_ *ptrMarshalText) MarshalText() ([]byte, error) {
	return []byte(`pmt`), nil
}

type ptrMarshalJSONTo struct{ A int }

func (_ *ptrMarshalJSONTo) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String("pmjt"))
}

type ptrAppendText struct{ A int }

func (_ *ptrAppendText) AppendText(b []byte) ([]byte, error) {
	return append(b, `pat`...), nil
}

type ptrTextKey int

func (_ *ptrTextKey) MarshalText() ([]byte, error) {
	return []byte(`ptk`), nil
}

type innerString struct {
	S string
}

type innerFloat struct {
	F float64
}

type innerDuration struct {
	D time.Duration
}

type EmbeddedInt int

type embeddedInt int

type EmbeddedSlice []int

type EmbeddedIface interface{ M() }

type namedString string

type namedInt int

type namedDuration time.Duration

type aliasDuration = time.Duration

// The following types have a MarshalJSONTo method, which does not match the
// encoding/json/v2.MarshalerTo interface.
type notMarshalerToResult struct{ A int }

func (_ notMarshalerToResult) MarshalJSONTo(enc *jsontext.Encoder) ([]byte, error) {
	return nil, nil
}

type notMarshalerToByValue struct{ A int }

func (_ notMarshalerToByValue) MarshalJSONTo(enc jsontext.Encoder) error {
	return nil
}

type notMarshalerToOptions struct{ A int }

func (_ notMarshalerToOptions) MarshalJSONTo(enc *jsontext.Encoder, opts json.Options) error {
	return nil
}

type notMarshalerToExperiment struct{ A int }

func (_ notMarshalerToExperiment) MarshalJSONTo(enc *expjsontext.Encoder) error {
	return nil
}

type structKey struct{ id int }

type unexportedOnly struct {
	a int
}

type inner struct {
	X int
}

// JSONv2MarshalSafeTypes contains test cases for types, that are safe to
// marshal with encoding/json/v2.
func JSONv2MarshalSafeTypes() {
	var err error

	_, _ = json.Marshal(nil)   // nil is safe
	json.Marshal(nil)          // nil is safe
	_, err = json.Marshal(nil) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	fmt.Print(json.Marshal(nil)) // nil is safe, error is passed as argument

	var b bool
	_, _ = json.Marshal(b)   // bool is safe
	_, err = json.Marshal(b) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var i int
	_, _ = json.Marshal(i)    // int is safe
	_, err = json.Marshal(&i) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var byteSlice []byte
	_, _ = json.Marshal(byteSlice)   // []byte is safe (base64)
	_, err = json.Marshal(byteSlice) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var mapIntBool map[int]bool
	_, _ = json.Marshal(mapIntBool)   // map[int]bool is safe
	_, err = json.Marshal(mapIntBool) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var safeStruct struct {
		Bool    bool
		Int     int    `json:"int,omitzero"`
		IntStr  int    `json:"int_str,string"`
		IntPtr  *int   `json:"int_ptr,string"`
		Ints    []int  `json:"ints"`
		Inner   inner  `json:"inner"`
		inner          // embedded struct, its fields are promoted
		Omitted string `json:"-"`
		ignored string // unexported
	}
	_ = safeStruct.ignored
	_, err = json.Marshal(safeStruct) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var emptyStruct struct{}
	_, err = json.Marshal(emptyStruct) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// encoding/json/v2 matches JSON object names case sensitive.
	var caseDistinctNames struct {
		A int `json:"x"`
		B int `json:"X"`
	}
	_, err = json.Marshal(caseDistinctNames) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Named types with time.Duration as underlying type do not have the
	// methods of time.Duration and are encoded as integer.
	var nd namedDuration
	_, err = json.Marshal(nd) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var mapND map[namedDuration]int
	_, err = json.Marshal(mapND) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var stringOptionNamedInt struct {
		N namedInt `json:",string"`
	}
	_, err = json.Marshal(stringOptionNamedInt) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Methods named MarshalJSONTo, which do not match the
	// encoding/json/v2.MarshalerTo interface, are ignored.
	_, err = json.Marshal(notMarshalerToResult{}) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(notMarshalerToByValue{}) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(notMarshalerToOptions{}) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(notMarshalerToExperiment{}) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = stdjson.Marshal(notMarshalerToExperiment{}) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var floatStr struct {
		F float64 `json:"f,string"`
	}
	_, err = json.Marshal(floatStr) // float is unsafe, but the string option is valid
	_ = err

	var buf bytes.Buffer
	_ = json.MarshalWrite(&buf, b)   // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked$"
	json.MarshalWrite(&buf, b)       // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked$"
	err = json.MarshalWrite(&buf, b) // safe, but the io.Writer may return an error
	_ = err

	enc := jsontext.NewEncoder(io.Discard)
	_ = json.MarshalEncode(enc, b)   // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked$"
	err = json.MarshalEncode(enc, b) // safe, but the jsontext.Encoder may return an error
	_ = err
}

// JSONv2MarshalUnsafeTypes contains test cases for types, that can lead to an
// error, if marshaled with encoding/json/v2. Some of these types always fail
// to encode with all versions of encoding/json/v2 (e.g. time.Duration or
// duplicate JSON object names) and are therefore reported as unsupported.
func JSONv2MarshalUnsafeTypes() {
	var err error

	var str string
	json.Marshal(str)          // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"
	_, _ = json.Marshal(str)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"
	_, err = json.Marshal(str) // err is checked
	_ = err
	fmt.Print(json.Marshal(str)) // err is passed and therefore considered as checked

	var safeV1 struct {
		Name string `json:"name"`
		N    int    `json:"n"`
	}
	_, _ = json.Marshal(safeV1)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"
	_, err = json.Marshal(safeV1) // err is checked
	_ = err

	var mapStrInt map[string]int
	_, _ = json.Marshal(mapStrInt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` as map key found"

	var ns namedString
	_, _ = json.Marshal(ns) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.namedString` found"

	var strs []string
	_, _ = json.Marshal(strs) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"

	var mapNSInt map[namedString]int
	_, _ = json.Marshal(mapNSInt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.namedString` as map key found"

	var mapIntStrs map[int][]string
	_, _ = json.Marshal(mapIntStrs) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"

	var ad aliasDuration
	_, _ = json.Marshal(ad) // want "`encoding/json/v2.Marshal` for unsupported type `jsonv2.aliasDuration` found"
	var pad *aliasDuration
	_, _ = json.Marshal(pad) // want "`encoding/json/v2.Marshal` for unsupported type `jsonv2.aliasDuration` found"
	var mapADInt map[aliasDuration]int
	_, _ = json.Marshal(mapADInt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.aliasDuration` as map key found"

	var stringOptionString struct {
		S string `json:",string"`
	}
	_, _ = json.Marshal(stringOptionString) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `string` on field `S` found"

	var stringOptionStruct struct {
		I inner `json:",string"`
	}
	_, _ = json.Marshal(stringOptionStruct) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `string` on field `I` found"

	var stringOptionBytes struct {
		B []byte `json:",string"`
	}
	_, _ = json.Marshal(stringOptionBytes) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `string` on field `B` found"

	var mapF64Int map[float64]int
	_, _ = json.Marshal(mapF64Int) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` as map key found"

	var f64 float64
	_, _ = json.Marshal(f64) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"

	var ei any
	_, _ = json.Marshal(ei) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `any` found"

	var d time.Duration
	_, _ = json.Marshal(d)   // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, err = json.Marshal(d) // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_ = err

	var durations struct {
		TTL   time.Duration            `json:"ttl"`
		Ptr   *time.Duration           `json:"ptr"`
		Slice []time.Duration          `json:"slice"`
		Map   map[int]time.Duration    `json:"map"`
		Key   map[time.Duration]int    `json:"key"`
		Deep  map[int][]*time.Duration `json:"deep"`
	}
	_, _ = json.Marshal(durations)         // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, _ = json.Marshal(durations.Ptr)     // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, _ = json.Marshal(durations.Slice)   // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, _ = json.Marshal(durations.Map)     // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, _ = json.Marshal(durations.Key)     // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `time.Duration` as map key found"
	_, _ = json.Marshal(durations.Deep)    // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, err = json.Marshal(durations.Deep)  // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_, _ = stdjson.Marshal(durations.Deep) // time.Duration is safe with encoding/json
	_ = err

	var formatTag struct {
		When time.Time `json:"when,format:RFC3339"`
	}
	_, _ = json.Marshal(formatTag) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:RFC3339` on field `When` found"

	var formatTagDuration struct {
		D time.Duration `json:"d,format:nano"`
	}
	_, _ = json.Marshal(formatTagDuration) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:nano` on field `D` found"

	// encoding/json/v2 rejects JSON object names containing a backslash or
	// quote characters. Single-quoted names are only rejected as of Go 1.27,
	// encoding/json/v2 of Go 1.26 accepts them (e.g. `'a,b'` is the name
	// `a,b`), they are therefore unsafe.
	var quotedName struct {
		I int `json:"'a,b'"`
	}
	_, _ = json.Marshal(quotedName)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'a,b'` on field `I` found"
	_, err = json.Marshal(quotedName) // err is checked
	_ = err

	var quotedNameOnly struct {
		I int `json:"'a'"`
	}
	_, _ = json.Marshal(quotedNameOnly) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'a'` on field `I` found"

	var quotedNameFormat struct {
		I int `json:"'a,b',format:foo"`
	}
	_, err = json.Marshal(quotedNameFormat) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:foo` on field `I` found: invalid value for type `int`"
	_ = err

	var quoteInName struct {
		I int `json:"a'b,omitempty"`
	}
	_, _ = json.Marshal(quoteInName) // want "`encoding/json/v2.Marshal` for unsupported JSON object name `a'b` on field `I` found"

	var backslashInName struct {
		I int `json:"a\\b"`
	}
	_, _ = json.Marshal(backslashInName) // want "`encoding/json/v2.Marshal` for unsupported JSON object name `a.b` on field `I` found"

	var doubleQuoteInName struct {
		I int `json:"a\"b"`
	}
	_, _ = json.Marshal(doubleQuoteInName) // want "`encoding/json/v2.Marshal` for unsupported JSON object name `a.b` on field `I` found"

	var validNames struct {
		A int `json:"a-b c.d"`
		B int `json:"üñí"`
		C int `json:",omitempty"`
	}
	_, err = json.Marshal(validNames) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var stringOptionBool struct {
		B bool `json:"b,string"`
	}
	_, _ = json.Marshal(stringOptionBool) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `string` on field `B` found"

	var stringOptionSlice struct {
		S []int `json:",string"`
	}
	_, _ = json.Marshal(stringOptionSlice) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `string` on field `S` found"

	var duplicateNames struct {
		A int `json:"x"`
		B int `json:"x"`
	}
	_, _ = json.Marshal(duplicateNames) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `x` in struct .* found"

	var duplicateFieldName struct {
		X int
		Y int `json:"X"`
	}
	_, _ = json.Marshal(duplicateFieldName) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `X` in struct .* found"

	var uo unexportedOnly
	_, _ = json.Marshal(uo)    // want "`encoding/json/v2.Marshal` for unsupported struct `jsonv2.unexportedOnly` without exported fields found"
	_, _ = stdjson.Marshal(uo) // safe with encoding/json

	// encoding/json/v2 rejects json struct tags (other than `json:"-"`) on
	// unexported fields.
	var taggedUnexported struct {
		A int
		b int `json:"b"`
	}
	_ = taggedUnexported.b
	_, _ = json.Marshal(taggedUnexported)   // want "`encoding/json/v2.Marshal` for unsupported struct tag on unexported field `b` found"
	_, err = json.Marshal(taggedUnexported) // want "`encoding/json/v2.Marshal` for unsupported struct tag on unexported field `b` found"
	_ = err
	_, err = stdjson.Marshal(taggedUnexported) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var taggedUnexportedEmpty struct {
		A int
		b int `json:""`
	}
	_ = taggedUnexportedEmpty.b
	_, _ = json.Marshal(taggedUnexportedEmpty) // want "`encoding/json/v2.Marshal` for unsupported struct tag on unexported field `b` found"

	var taggedUnexportedOption struct {
		A int
		b int `json:",omitempty"`
	}
	_ = taggedUnexportedOption.b
	_, _ = json.Marshal(taggedUnexportedOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag on unexported field `b` found"

	var ignoredUnexported struct {
		A int
		b int `json:"-"`
		c int `xml:"c"`
	}
	_, _ = ignoredUnexported.b, ignoredUnexported.c
	_, err = json.Marshal(ignoredUnexported) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// encoding/json/v2 only rejects structs without exported fields, if no
	// field has a json struct tag.
	var unexportedOnlyIgnored struct {
		a int `json:"-"`
	}
	_ = unexportedOnlyIgnored.a
	_, err = json.Marshal(unexportedOnlyIgnored) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var ignoredExportedAndUnexported struct {
		A int `json:"-"`
		b int
	}
	_ = ignoredExportedAndUnexported.b
	_, err = json.Marshal(ignoredExportedAndUnexported) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var ignoredExportedOnly struct {
		A int `json:"-"`
	}
	_, err = json.Marshal(ignoredExportedOnly) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var unexportedOtherTag struct {
		a int `xml:"a"`
	}
	_ = unexportedOtherTag.a
	_, _ = json.Marshal(unexportedOtherTag) // want "`encoding/json/v2.Marshal` for unsupported struct .* without exported fields found"

	// encoding/json/v2 encodes the exported fields of embedded structs of
	// unexported types.
	var embeddedSafe struct {
		inner
		Y int
	}
	_, err = json.Marshal(embeddedSafe) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedString struct {
		innerString
	}
	_, _ = json.Marshal(embeddedString)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"
	_, err = json.Marshal(embeddedString) // err is checked
	_ = err

	var embeddedFloatPtr struct {
		*innerFloat
	}
	_, _ = json.Marshal(embeddedFloatPtr) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"

	var embeddedDuration struct {
		innerDuration
		B int
	}
	_, _ = json.Marshal(embeddedDuration) // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"

	var embeddedNamed struct {
		innerString `json:"inner"`
	}
	_, _ = json.Marshal(embeddedNamed) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"

	var embeddedUnexportedOnly struct {
		unexportedOnly
		B int
	}
	_, _ = json.Marshal(embeddedUnexportedOnly) // want "`encoding/json/v2.Marshal` for unsupported struct `jsonv2.unexportedOnly` without exported fields found"

	var embeddedNamedDup struct {
		inner `json:"x"`
		X     int `json:"x"`
	}
	_, _ = json.Marshal(embeddedNamedDup) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `x` in struct .* found"

	var embeddedPromotedConflict struct {
		inner
		X int
	}
	_, err = json.Marshal(embeddedPromotedConflict) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedIgnored struct {
		innerString `json:"-"`
		B           int
	}
	_, err = json.Marshal(embeddedIgnored) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// encoding/json/v2 rejects embedded fields of non-struct types without a
	// JSON name and embedded fields of unexported non-struct types.
	var embeddedNonStruct struct {
		EmbeddedInt
	}
	_, _ = json.Marshal(embeddedNonStruct)   // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedInt` of non-struct type without JSON name found"
	_, err = json.Marshal(embeddedNonStruct) // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedInt` of non-struct type without JSON name found"
	_ = err
	_, err = stdjson.Marshal(embeddedNonStruct) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedNonStructPtr struct {
		*EmbeddedInt
	}
	_, _ = json.Marshal(embeddedNonStructPtr) // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedInt` of non-struct type without JSON name found"

	var embeddedNonStructOption struct {
		EmbeddedInt `json:",omitempty"`
	}
	_, _ = json.Marshal(embeddedNonStructOption) // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedInt` of non-struct type without JSON name found"

	var embeddedSlice struct {
		EmbeddedSlice
	}
	_, _ = json.Marshal(embeddedSlice) // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedSlice` of non-struct type without JSON name found"

	var embeddedIface struct {
		EmbeddedIface
	}
	_, _ = json.Marshal(embeddedIface) // want "`encoding/json/v2.Marshal` for unsupported embedded field `EmbeddedIface` of non-struct type without JSON name found"

	var embeddedNonStructNamed struct {
		EmbeddedInt `json:"i"`
	}
	_, err = json.Marshal(embeddedNonStructNamed) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedUnexportedNonStruct struct {
		embeddedInt
		B int
	}
	_, _ = json.Marshal(embeddedUnexportedNonStruct)      // want "`encoding/json/v2.Marshal` for unsupported embedded field `embeddedInt` of unexported non-struct type found"
	_, err = stdjson.Marshal(embeddedUnexportedNonStruct) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedUnexportedNonStructNamed struct {
		embeddedInt `json:"i"`
	}
	_, _ = json.Marshal(embeddedUnexportedNonStructNamed) // want "`encoding/json/v2.Marshal` for unsupported embedded field `embeddedInt` of unexported non-struct type found"

	var embeddedUnexportedNonStructIgnored struct {
		embeddedInt `json:"-"`
		B           int
	}
	_, err = json.Marshal(embeddedUnexportedNonStructIgnored) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var embeddedError struct {
		error
	}
	_, _ = json.Marshal(embeddedError) // want "`encoding/json/v2.Marshal` for unsupported embedded field `error` of unexported non-struct type found"

	var nestedUnexportedOnly struct {
		Inner unexportedOnly `json:"inner"`
	}
	_, _ = json.Marshal(nestedUnexportedOnly) // want "`encoding/json/v2.Marshal` for unsupported struct `jsonv2.unexportedOnly` without exported fields found"

	var mt marshalText
	_, _ = json.Marshal(mt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.marshalText` found"

	var mjt marshalJSONTo
	_, _ = json.Marshal(mjt)    // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.marshalJSONTo` found"
	_, _ = stdjson.Marshal(mjt) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `jsonv2.marshalJSONTo` found"

	var mapMJTString map[marshalJSONTo]string
	_, _ = stdjson.Marshal(mapMJTString) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `jsonv2.marshalJSONTo` as map key found"

	var at appendText
	_, _ = json.Marshal(at) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.appendText` found"

	// encoding/json/v2 always calls marshal methods with a pointer receiver,
	// even if the value is not addressable.
	var pmj ptrMarshalJSON
	_, _ = json.Marshal(pmj)      // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSON` found"
	_, _ = json.Marshal(&pmj)     // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSON` found"
	_, err = json.Marshal(pmj)    // err is checked
	_, err = stdjson.Marshal(pmj) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var pmt ptrMarshalText
	_, _ = json.Marshal(pmt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalText` found"

	var pmjt ptrMarshalJSONTo
	_, _ = json.Marshal(pmjt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSONTo` found"

	var pat ptrAppendText
	_, _ = json.Marshal(pat) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrAppendText` found"

	var pmjSlice []ptrMarshalJSON
	_, _ = json.Marshal(pmjSlice) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSON` found"

	var pmjMap map[int]ptrMarshalJSON
	_, _ = json.Marshal(pmjMap) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSON` found"

	var pmjField struct {
		F ptrMarshalJSONTo `json:"f"`
	}
	_, _ = json.Marshal(pmjField) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSONTo` found"

	var ptkMap map[ptrTextKey]int
	_, _ = json.Marshal(ptkMap)      // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.ptrTextKey` as map key found"
	_, err = stdjson.Marshal(ptkMap) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	var buf bytes.Buffer
	_ = json.MarshalWrite(&buf, str)   // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"
	err = json.MarshalWrite(&buf, str) // err is checked
	_ = err

	enc := jsontext.NewEncoder(io.Discard)
	_ = json.MarshalEncode(enc, str) // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked: unsafe type `string` found"
}

// JSONv2MarshalWithOptions contains test cases, where options are passed. The
// options may change the encoding of any type, therefore these are always
// considered unsafe.
func JSONv2MarshalWithOptions() {
	var err error

	var b bool
	_, _ = json.Marshal(b, json.Deterministic(true))   // want "Error return value of `encoding/json/v2.Marshal` is not checked: options passed, safety of the encoding can not be determined"
	_, err = json.Marshal(b, json.Deterministic(true)) // err is checked, no report about a safe argument
	_ = err

	opts := []json.Options{json.Deterministic(true)}
	_, _ = json.Marshal(b, opts...)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: options passed, safety of the encoding can not be determined"
	_, err = json.Marshal(b, opts...) // err is checked
	_ = err

	ch := make(chan int)
	_, err = json.Marshal(ch, opts...) // no report about an unsupported type, options may provide a custom marshaler
	_ = err

	var buf bytes.Buffer
	_ = json.MarshalWrite(&buf, b, opts...) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: options passed, safety of the encoding can not be determined"
}

// JSONv2MarshalInvalidTypes contains test cases for types, that are not
// supported by encoding/json/v2.
func JSONv2MarshalInvalidTypes() {
	var err error

	ch := make(chan int)
	_, _ = json.Marshal(ch)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(ch) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err
	_, _ = json.Marshal(ch) //nolint:errchkjson // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"

	var c128 complex128
	_, _ = json.Marshal(c128) // want "`encoding/json/v2.Marshal` for unsupported type `complex128` found"

	f := func() {}
	_, _ = json.Marshal(f) // want "`encoding/json/v2.Marshal` for unsupported type `func\\(\\)` found"

	var unsafePtr unsafe.Pointer
	_, _ = json.Marshal(unsafePtr) // want "`encoding/json/v2.Marshal` for unsupported type `unsafe.Pointer` found"

	// encoding/json/v2 encodes nil and empty maps without considering the
	// key type, maps with unsupported key types are reported as unsupported
	// nevertheless.
	var mapBoolStr map[bool]int
	_, _ = json.Marshal(mapBoolStr)   // want "`encoding/json/v2.Marshal` for unsupported type `bool` as map key found"
	_, err = json.Marshal(mapBoolStr) // want "`encoding/json/v2.Marshal` for unsupported type `bool` as map key found"
	_ = err

	var mapStructInt map[structKey]int
	_, _ = json.Marshal(mapStructInt)   // want "`encoding/json/v2.Marshal` for unsupported type `jsonv2.structKey` as map key found"
	_, err = json.Marshal(mapStructInt) // want "`encoding/json/v2.Marshal` for unsupported type `jsonv2.structKey` as map key found"
	_ = err

	var buf bytes.Buffer
	_ = json.MarshalWrite(&buf, ch) // want "`encoding/json/v2.MarshalWrite` for unsupported type `chan int` found"

	// The options of the encoder (e.g. json.WithMarshalers) can change the
	// encoding of any type.
	enc := jsontext.NewEncoder(io.Discard)
	_ = json.MarshalEncode(enc, ch)   // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked: unsupported type `chan int` found"
	err = json.MarshalEncode(enc, ch) // err is checked
	_ = err
}

func writerAndBool() (io.Writer, bool)          { return io.Discard, true }
func writerAndString() (io.Writer, string)      { return io.Discard, "" }
func writerAndChan() (io.Writer, chan int)      { return io.Discard, nil }
func encoderAndBool() (*jsontext.Encoder, bool) { return jsontext.NewEncoder(io.Discard), true }
func boolAndOptions() (bool, json.Options)      { return true, json.Deterministic(true) }
func writerBoolAndOptions() (io.Writer, bool, json.Options) {
	return io.Discard, true, json.Deterministic(true)
}

// JSONv2MarshalTagOptions contains test cases for json struct tag options,
// which are rejected by encoding/json/v2.
func JSONv2MarshalTagOptions() {
	var err error

	var trailingComma struct {
		A int `json:"a,"`
	}
	_, _ = json.Marshal(trailingComma) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `` on field `A` found: malformed option"
	var emptyOption struct {
		A int `json:"a,,omitempty"`
	}
	_, _ = json.Marshal(emptyOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `` on field `A` found: malformed option"
	var quotedOption struct {
		A int `json:",'omitempty'"`
	}
	_, _ = json.Marshal(quotedOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'omitempty'` on field `A` found: malformed option"
	var optionWithValue struct {
		A int `json:",omitempty:x"`
	}
	_, _ = json.Marshal(optionWithValue) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `omitempty:x` on field `A` found: malformed option"
	var misspelledOption struct {
		A int `json:",omitEmpty"`
	}
	_, _ = json.Marshal(misspelledOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `omitEmpty` on field `A` found: invalid spelling of `omitempty`"
	var underscoreOption struct {
		A int `json:",omit_empty"`
	}
	_, _ = json.Marshal(underscoreOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `omit_empty` on field `A` found: invalid spelling of `omitempty`"
	var upperCaseOption struct {
		A int `json:",OMITZERO"`
	}
	_, _ = json.Marshal(upperCaseOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `OMITZERO` on field `A` found: invalid spelling of `omitzero`"
	var duplicateOption struct {
		A int `json:",omitempty,omitempty"`
	}
	_, _ = json.Marshal(duplicateOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `omitempty` on field `A` found: duplicate option"
	var caseUnknown struct {
		A int `json:",case:foo"`
	}
	_, _ = json.Marshal(caseUnknown) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `case:foo` on field `A` found: invalid value, only `case:ignore` and `case:strict` are supported"
	var caseMissing struct {
		A int `json:",case"`
	}
	_, _ = json.Marshal(caseMissing) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `case` on field `A` found: invalid value, only `case:ignore` and `case:strict` are supported"
	var caseBoth struct {
		A int `json:",case:ignore,case:strict"`
	}
	_, _ = json.Marshal(caseBoth) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `case:strict` on field `A` found: duplicate option"
	var formatMissing struct {
		A int `json:",format"`
	}
	_, _ = json.Marshal(formatMissing) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format` on field `A` found: missing value for `format`"
	var embedInt struct {
		A int `json:",embed"`
	}
	_, _ = json.Marshal(embedInt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `A` found: type `int` must be a struct, a map with string key or jsontext.Value"
	var embedSlice struct {
		A []int `json:",embed"`
	}
	_, _ = json.Marshal(embedSlice) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `A` found: type `\\[\\]int` must be a struct, a map with string key or jsontext.Value"
	var embedOmitzero struct {
		F inner `json:",embed,omitzero"`
	}
	_, _ = json.Marshal(embedOmitzero) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `F` found: option `omitzero` is not allowed, only `embed` is supported"
	var embedNamed struct {
		inner `json:"x,embed"`
	}
	_, _ = json.Marshal(embedNamed) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `inner` found: JSON object name `x` is not allowed"
	var embeddedOmitempty struct {
		inner `json:",omitempty"`
	}
	_, _ = json.Marshal(embeddedOmitempty) // want "`encoding/json/v2.Marshal` for unsupported embedded field `inner` found: option `omitempty` is not allowed, only `embed` is supported"
	var embeddedCase struct {
		inner `json:",case:ignore"`
	}
	_, _ = json.Marshal(embeddedCase)    // want "`encoding/json/v2.Marshal` for unsupported embedded field `inner` found: option `case` is not allowed, only `embed` is supported"
	_, err = json.Marshal(trailingComma) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `` on field `A` found: malformed option"
	_ = err
	_, err = stdjson.Marshal(trailingComma) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = stdjson.Marshal(misspelledOption) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = stdjson.Marshal(embedInt) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	// Unknown options are ignored by encoding/json/v2.
	var unknownOption struct {
		A int `json:",foo"`
	}
	_, err = json.Marshal(unknownOption) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var unknownOptionUnderscore struct {
		A int `json:",foo_bar"`
	}
	_, err = json.Marshal(unknownOptionUnderscore) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var caseIgnore struct {
		A int `json:",case:ignore"`
	}
	_, err = json.Marshal(caseIgnore) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var caseStrict struct {
		A int `json:"a,case:strict,omitempty"`
	}
	_, err = json.Marshal(caseStrict) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var omitemptyOmitzero struct {
		A int `json:",omitempty,omitzero"`
	}
	_, err = json.Marshal(omitemptyOmitzero) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var embedStruct struct {
		F inner `json:",embed"`
		G int   `json:"F"`
	}
	// The `embed` option is not known by encoding/json/v2 of Go 1.26, F is
	// therefore a regular field and conflicts with G.
	_, _ = json.Marshal(embedStruct)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe duplicate JSON object name `F` in struct .* found"
	_, err = json.Marshal(embedStruct) // err is checked
	_ = err
	var embedStructPtr struct {
		F *inner `json:",embed"`
	}
	_, err = json.Marshal(embedStructPtr) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var embeddedUnknownOption struct {
		inner `json:",foo"`
	}
	_, err = json.Marshal(embeddedUnknownOption) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	var embeddedEmbedOption struct {
		inner `json:",embed"`
	}
	_, err = json.Marshal(embeddedEmbedOption) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
}

// JSONv2MarshalPointerMapKey contains test cases for pointer map keys, which
// are encoded like the pointed to value by encoding/json/v2.
func JSONv2MarshalPointerMapKey() {
	var err error

	var mapPtrInt map[*int]int
	_, _ = json.Marshal(mapPtrInt)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `\\*int` as map key found"
	_, err = json.Marshal(mapPtrInt) // err is checked
	_ = err

	var mapPtrNamedString map[*namedString]int
	_, _ = json.Marshal(mapPtrNamedString) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `\\*jsonv2.namedString` as map key found"

	var mapPtrBool map[*bool]int
	_, err = json.Marshal(mapPtrBool) // err is checked
	_ = err

	var mapPtrStruct map[*structKey]int
	_, err = json.Marshal(mapPtrStruct) // err is checked
	_ = err

	_, err = stdjson.Marshal(mapPtrInt) // want "`encoding/json.Marshal` for unsupported type `\\*int` as map key found"
	_ = err
}

// JSONv2MarshalErrorTargets contains test cases for the different ways the
// returned error is handled.
func JSONv2MarshalErrorTargets() {
	var b bool
	var str string
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(io.Discard)

	if err := json.MarshalWrite(&buf, str); err != nil { // err is checked
		_ = err
	}
	if err := json.MarshalWrite(&buf, b); err != nil { // safe, but the io.Writer may return an error
		_ = err
	}
	if _, err := json.Marshal(b); err != nil { // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
		_ = err
	}
	if _, err := json.Marshal(str); err != nil { // err is checked
		_ = err
	}

	go json.MarshalWrite(&buf, str)    // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"
	defer json.MarshalWrite(&buf, str) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"

	fmt.Print(json.MarshalEncode(enc, str)) // err is passed as argument

	_ = json.MarshalEncode(enc, b, json.Deterministic(true))    // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked: options passed, safety of the encoding can not be determined"
	err := json.MarshalEncode(enc, b, json.Deterministic(true)) // err is checked
	_ = err
}

// JSONv2MarshalMultiValueArgument contains test cases, where the arguments are
// passed as the result of a call returning multiple values.
func JSONv2MarshalMultiValueArgument() {
	var err error

	_ = json.MarshalWrite(writerAndBool())   // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked$"
	json.MarshalWrite(writerAndBool())       // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked$"
	err = json.MarshalWrite(writerAndBool()) // safe, but the io.Writer may return an error
	_ = err
	fmt.Print(json.MarshalWrite(writerAndBool())) // err is passed as argument

	_ = json.MarshalWrite(writerAndString())   // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"
	err = json.MarshalWrite(writerAndString()) // err is checked
	_ = err

	_ = json.MarshalWrite(writerAndChan()) // want "`encoding/json/v2.MarshalWrite` for unsupported type `chan int` found"

	_ = json.MarshalEncode(encoderAndBool()) // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked$"

	_, _ = json.Marshal(boolAndOptions())   // want "Error return value of `encoding/json/v2.Marshal` is not checked: options passed, safety of the encoding can not be determined"
	_, err = json.Marshal(boolAndOptions()) // err is checked, no report about a safe argument
	_ = err

	_ = json.MarshalWrite(writerBoolAndOptions()) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: options passed, safety of the encoding can not be determined"
}

// Returned errors are the caller's responsibility.
func returned() ([]byte, error) {
	var str string
	return json.Marshal(str)
}

type unmarshalJSONBase struct{ ID int }

func (_ *unmarshalJSONBase) UnmarshalJSON([]byte) error { return nil }

type UnmarshalTextBase struct{ ID int }

func (_ *UnmarshalTextBase) UnmarshalText([]byte) error { return nil }

type UnmarshalJSONFromBase struct{ ID int }

func (_ *UnmarshalJSONFromBase) UnmarshalJSONFrom(dec *jsontext.Decoder) error { return nil }

type unmarshalTextKey string

func (_ *unmarshalTextKey) UnmarshalText([]byte) error { return nil }

type isZeroInner struct{ ID int }

func (_ isZeroInner) IsZero() bool { return false }

// JSONv2MarshalEmbedMethods contains test cases for embedded fields, which
// implement methods to customize the encoding or decoding.
func JSONv2MarshalEmbedMethods() {
	var err error

	var embeddedUnmarshalJSON struct {
		unmarshalJSONBase
	}
	_, _ = json.Marshal(embeddedUnmarshalJSON)   // want "`encoding/json/v2.Marshal` for unsupported embedded field `unmarshalJSONBase` found: type `jsonv2.unmarshalJSONBase` must not implement marshal or unmarshal methods"
	_, err = json.Marshal(embeddedUnmarshalJSON) // want "`encoding/json/v2.Marshal` for unsupported embedded field `unmarshalJSONBase` found: type `jsonv2.unmarshalJSONBase` must not implement marshal or unmarshal methods"
	_ = err

	var embeddedPtrUnmarshalText struct {
		*UnmarshalTextBase
	}
	_, _ = json.Marshal(embeddedPtrUnmarshalText) // want "`encoding/json/v2.Marshal` for unsupported embedded field `UnmarshalTextBase` found: type `jsonv2.UnmarshalTextBase` must not implement marshal or unmarshal methods"

	var embedUnmarshalJSONFrom struct {
		F UnmarshalJSONFromBase `json:",embed"`
	}
	_, _ = json.Marshal(embedUnmarshalJSONFrom) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `F` found: type `jsonv2.UnmarshalJSONFromBase` must not implement marshal or unmarshal methods"

	var embedMapKeyUnmarshalText struct {
		M map[unmarshalTextKey]int `json:",embed"`
	}
	_, _ = json.Marshal(embedMapKeyUnmarshalText) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `M` found: map key type `jsonv2.unmarshalTextKey` must not implement marshal or unmarshal methods"

	var embedValue struct {
		inner
		N jsontext.Value `json:",embed"`
	}
	_, _ = json.Marshal(embedValue) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `encoding/json/jsontext.Value` found"

	// Methods of unexported types can not be called by encoding/json/v2.
	var unexportedNamedUnmarshalJSON struct {
		unmarshalJSONBase `json:"base"`
	}
	_, _ = json.Marshal(unexportedNamedUnmarshalJSON) // want "`encoding/json/v2.Marshal` for unsupported field `unmarshalJSONBase` of unexported type with methods for JSON encoding found"

	var unexportedNamedIsZeroOmitzero struct {
		isZeroInner `json:"in,omitzero"`
	}
	_, _ = json.Marshal(unexportedNamedIsZeroOmitzero) // want "`encoding/json/v2.Marshal` for unsupported field `isZeroInner` of unexported type with methods for JSON encoding found"

	var unexportedNamedIsZero struct {
		isZeroInner `json:"in"`
	}
	_, err = json.Marshal(unexportedNamedIsZero) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var exportedNamedUnmarshalText struct {
		UnmarshalTextBase `json:"base"`
	}
	_, err = json.Marshal(exportedNamedUnmarshalText) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var fieldUnmarshalJSON struct {
		F unmarshalJSONBase
	}
	_, err = json.Marshal(fieldUnmarshalJSON) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
}

// JSONv2MarshalGo126Options contains test cases for the json struct tag
// options `inline` and `unknown`, which are only known by encoding/json/v2 of
// Go 1.26 (GOEXPERIMENT=jsonv2).
func JSONv2MarshalGo126Options() {
	var err error

	var inlineInt struct {
		X int `json:",inline"`
	}
	_, _ = json.Marshal(inlineInt) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: type `int` must be a struct, a map with string key or jsontext.Value"

	var unknownStruct struct {
		X inner `json:",unknown"`
	}
	_, _ = json.Marshal(unknownStruct) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: type `jsonv2.inner` must be a map with string key or jsontext.Value for option `unknown`"

	var inlineUnknown struct {
		X map[string]int `json:",inline,unknown"`
	}
	_, _ = json.Marshal(inlineUnknown) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: options `inline` and `unknown` can not be combined"

	var inlineNamed struct {
		X inner `json:"x,inline"`
	}
	_, _ = json.Marshal(inlineNamed) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: JSON object name `x` is not allowed"

	var inlineMisspelled struct {
		X int `json:",Inline"`
	}
	_, _ = json.Marshal(inlineMisspelled) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `Inline` on field `X` found: invalid spelling of `inline`"

	var inlineStruct struct {
		X inner `json:",inline"`
	}
	_, err = json.Marshal(inlineStruct) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var unknownValue struct {
		X jsontext.Value `json:",unknown"`
	}
	_, _ = json.Marshal(unknownValue) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `encoding/json/jsontext.Value` found"

	var embedInline struct {
		X inner `json:",embed,inline"`
	}
	_, err = json.Marshal(embedInline) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
}

type byteArrayKey [2]byte

type namedByte byte

type recursiveMapV2 map[int]recursiveMapV2

type recursiveSliceV2 []recursiveSliceV2

// JSONv2MarshalMiscellaneous contains further test cases for encoding/json/v2.
func JSONv2MarshalMiscellaneous() {
	var err error

	// Unknown options are ignored, unless they appear more than once.
	var duplicateUnknownOption struct {
		A int `json:"a,foo,foo"`
	}
	_, _ = json.Marshal(duplicateUnknownOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `foo` on field `A` found: duplicate option"

	var invalidUTF8Name struct {
		A int "json:\"\\xff\""
	}
	_, _ = json.Marshal(invalidUTF8Name)      // want "`encoding/json/v2.Marshal` for unsupported JSON object name with invalid UTF-8 on field `A` found"
	_, err = stdjson.Marshal(invalidUTF8Name) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err

	// Arrays of bytes are encoded as base64 encoded string.
	var mapByteArrayKey map[[2]byte]int
	_, err = json.Marshal(mapByteArrayKey) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var mapNamedByteArrayKey map[byteArrayKey]int
	_, err = json.Marshal(mapNamedByteArrayKey) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var mapPtrByteArrayKey map[*[2]byte]int
	_, _ = json.Marshal(mapPtrByteArrayKey) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `\\*\\[2\\]byte` as map key found"

	var mapNamedByteElemKey map[[2]namedByte]int
	_, err = json.Marshal(mapNamedByteElemKey) // want "`encoding/json/v2.Marshal` for unsupported type `\\[2\\]jsonv2.namedByte` as map key found"
	_ = err

	var mapIntArrayKey map[[2]int]int
	_, err = json.Marshal(mapIntArrayKey) // want "`encoding/json/v2.Marshal` for unsupported type `\\[2\\]int` as map key found"
	_ = err

	_, err = stdjson.Marshal(mapByteArrayKey) // want "`encoding/json.Marshal` for unsupported type `\\[2\\]byte` as map key found"
	_ = err

	// Recursive types, see JSONv2MarshalRecursiveTypes.
	var recursiveMap recursiveMapV2
	_, _ = json.Marshal(recursiveMap)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.recursiveMapV2` found"
	_, err = json.Marshal(recursiveMap) // err is checked
	_ = err

	var recursiveSlice recursiveSliceV2
	_, _ = json.Marshal(recursiveSlice)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.recursiveSliceV2` found"
	_, err = json.Marshal(recursiveSlice) // err is checked
	_ = err
}

// JSONv2MarshalAssignments contains test cases for multi-value assignments
// and var declarations.
func JSONv2MarshalAssignments() {
	var b bool
	var str string
	var buf bytes.Buffer

	n, err := 0, json.MarshalWrite(&buf, str) // err is checked
	_, _ = n, err

	_, _ = 0, json.MarshalWrite(&buf, str) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"

	errA, _ := json.MarshalWrite(&buf, b), json.MarshalWrite(&buf, str) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"
	_ = errA

	var errVar = json.MarshalWrite(&buf, str) // err is checked
	_ = errVar

	var _ = json.MarshalWrite(&buf, str) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `string` found"

	var _, errSafe = json.Marshal(b) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = errSafe

	var data, errUnsafe = json.Marshal(str) // err is checked
	_, _ = data, errUnsafe

	var _, _ = json.Marshal(str) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"

	// The left-hand side of a multi-value assignment is inspected as well.
	ch := make(chan int)
	values := make([]int, 1)
	values[indexOf(json.Marshal(ch))], n = 1, 2 // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	values[indexOf(json.Marshal(ch))] = 1       // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	values[func() int {
		_, _ = json.Marshal(str) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"
		return 0
	}()], err = 1, json.MarshalWrite(&buf, str)

	// The same applies, if the assigned value is returned by one of the
	// JSON encoding functions.
	results := make([][]byte, 1)
	results[indexOf(json.Marshal(ch))], err = json.Marshal(str) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
}

func indexOf(_ []byte, _ error) int { return 0 }

type selfPtrKey *selfPtrKey

type selfPtr *selfPtr

// JSONv2MarshalSelfReferencingPointers contains test cases for named pointer
// types referencing themselves.
func JSONv2MarshalSelfReferencingPointers() {
	var err error

	var mapSelfPtrKey map[selfPtrKey]int
	_, _ = json.Marshal(mapSelfPtrKey)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.selfPtrKey` as map key found"
	_, err = json.Marshal(mapSelfPtrKey) // err is checked
	_ = err

	// The `string` option never fails for a self-referencing pointer type,
	// because every value ends in nil or a cycle. A cycle is not detected by
	// encoding/json/v2 and leads to a stack overflow (see
	// https://go.dev/issue/82947), the type is therefore unsafe as recursive
	// type.
	var stringSelfPtr struct {
		X selfPtr `json:",string"`
	}
	_, _ = json.Marshal(stringSelfPtr)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.selfPtr` found"
	_, err = json.Marshal(stringSelfPtr) // err is checked
	_ = err
}

// JSONv2MarshalDashName contains test cases for the JSON object name `-`,
// which is rejected by encoding/json/v2 of Go 1.26 (GOEXPERIMENT=jsonv2).
func JSONv2MarshalDashName() {
	var dashName struct {
		A int `json:"-,omitempty"`
	}
	_, _ = json.Marshal(dashName)    // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err := json.Marshal(dashName) // err is checked
	_ = err

	// encoding/json does not reject the JSON object name `-`.
	_, err = stdjson.Marshal(dashName) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err
}

// JSONv2MarshalUnsupportedPrecedence contains test cases for structs with
// unsafe and unsupported fields, the unsupported field takes precedence
// independent of the order of the fields.
func JSONv2MarshalUnsupportedPrecedence() {
	var stringBeforeChan struct {
		Name string
		C    chan int
	}
	_, err := json.Marshal(stringBeforeChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var mapBeforeFunc struct {
		Labels map[string]string
		Fn     func()
	}
	_, err = json.Marshal(mapBeforeFunc) // want "`encoding/json/v2.Marshal` for unsupported type `func\\(\\)` found"
	_ = err

	// The `string` option on non-numeric types is only rejected by
	// encoding/json/v2 of Go 1.27 (unsafe).
	var tagBeforeChan struct {
		A string   `json:"a,string"`
		C chan int `json:"c,string"`
	}
	_, err = json.Marshal(tagBeforeChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// encoding/json reports the first unsafe field (unchanged behavior, known
	// false negative).
	var floatBeforeChan struct {
		F float64
		C chan int
	}
	_, err = stdjson.Marshal(floatBeforeChan) // err is checked
	_ = err
}

// JSONv2MarshalUnsupportedNotEncoded contains test cases for unsupported
// types, which are not encoded by encoding/json/v2 for some values (e.g. nil or
// empty slices and maps, nil pointers or omitted zero values). These types
// are reported as unsupported nevertheless, because such values are expected
// to contain a value of the unsupported type at some point.
func JSONv2MarshalUnsupportedNotEncoded() {
	var err error

	var sliceChan []chan int
	_, _ = json.Marshal(sliceChan)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(sliceChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var mapChan map[int]chan int
	_, _ = json.Marshal(mapChan)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(mapChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var ptrChanField struct {
		P *chan int
	}
	_, _ = json.Marshal(ptrChanField)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(ptrChanField) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// Arrays of length 0 are encoded without considering the element type.
	var emptyArrayChan [0]chan int
	_, err = json.Marshal(emptyArrayChan) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var omitzeroFunc struct {
		F func() `json:",omitzero"`
	}
	_, _ = json.Marshal(omitzeroFunc)   // want "`encoding/json/v2.Marshal` for unsupported type `func\\(\\)` found"
	_, err = json.Marshal(omitzeroFunc) // want "`encoding/json/v2.Marshal` for unsupported type `func\\(\\)` found"
	_ = err

	// Always encoded.
	var arrayChan [1]chan int
	_, err = json.Marshal(arrayChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var omitemptyFunc struct {
		F func() `json:",omitempty"`
	}
	_, err = json.Marshal(omitemptyFunc) // want "`encoding/json/v2.Marshal` for unsupported type `func\\(\\)` found"
	_ = err

	// The same applies to encoding/json.
	_, err = stdjson.Marshal(sliceChan) // want "`encoding/json.Marshal` for unsupported type `chan int` found"
	_ = err
}

// JSONv2MarshalEncodeEncoderOptions contains test cases for the options of
// the jsontext.Encoder passed to MarshalEncode.
func JSONv2MarshalEncodeEncoderOptions() {
	enc := jsontext.NewEncoder(io.Discard, json.WithMarshalers(json.MarshalFunc(func(c chan int) ([]byte, error) {
		return []byte(`"chan"`), nil
	})))
	err := json.MarshalEncode(enc, make(chan int)) // err is checked
	_ = err
}

type node struct {
	ID   int
	Next *node
}

type treeNode struct {
	Children []treeNode
}

type mutualA struct {
	B *mutualB
}

type mutualB struct {
	A []mutualA
}

type genericList[T any] struct {
	Value T
	Next  *genericList[T]
}

type notRecursive struct {
	A inner
	B inner
	C *inner
}

type recursiveIgnored struct {
	ID   int
	Next *recursiveIgnored `json:"-"`
	prev *recursiveIgnored
}

// JSONv2MarshalRecursiveTypes contains test cases for recursive types.
// encoding/json/v2 returns an error for cyclic values and for values with a
// nesting depth larger than 10000, recursive types are therefore unsafe (see
// https://github.com/breml/errchkjson/issues/94).
func JSONv2MarshalRecursiveTypes() {
	var err error

	var n node
	_, _ = json.Marshal(n)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.node` found"
	_, err = json.Marshal(n) // err is checked
	_ = err

	_, _ = json.Marshal(&n) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.node` found"

	var nodes []node
	_, _ = json.Marshal(nodes) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.node` found"

	var tree treeNode
	_, _ = json.Marshal(tree) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.treeNode` found"

	var mutual mutualA
	_, _ = json.Marshal(mutual) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.mutualA` found"

	var list genericList[int]
	_, _ = json.Marshal(list) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.genericList\\[int\\]` found"

	var p selfPtr
	_, _ = json.Marshal(p) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.selfPtr` found"

	// Types used more than once are not recursive.
	var nr notRecursive
	_, err = json.Marshal(nr) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Fields, which are not encoded, are not considered.
	var ri recursiveIgnored
	_, err = json.Marshal(ri) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Recursive types are unsafe for encoding/json as well, see
	// https://github.com/breml/errchkjson/issues/94.
	_, _ = stdjson.Marshal(n)   // want "Error return value of `encoding/json.Marshal` is not checked: unsafe recursive type `jsonv2.node` found"
	_, err = stdjson.Marshal(n) // err is checked
	_ = err
}

type cacheChan chan int

type cacheStruct struct {
	C chan int
}

type shadowedChanInner struct {
	C chan int
	N int
}

type shadowedChanOuter struct {
	shadowedChanInner
	C int
}

type ambiguousChan1 struct {
	X chan int
}

type ambiguousChan2 struct {
	X chan int
}

type ambiguousChanOuter struct {
	ambiguousChan1
	ambiguousChan2
	N int
}

type shadowedStringInner struct {
	S string
	N int
}

type shadowedStringOuter struct {
	shadowedStringInner
	S int
}

type taggedChan struct {
	X chan int `json:"X"`
}

type untaggedInt struct {
	X int
}

type taggedInt struct {
	X int `json:"X"`
}

type untaggedChan struct {
	X chan int
}

type taggedChanOuter struct {
	taggedChan
	untaggedInt
}

type untaggedChanOuter struct {
	taggedInt
	untaggedChan
}

type embedSelf struct {
	*embedSelf
	X int
}

type embedMutual1 struct {
	*embedMutual2
	X int
}

type embedMutual2 struct {
	*embedMutual1
	Y int
}

type embedSelfNamed struct {
	*embedSelfNamed `json:"self"`
	X               int
}

type embedRecursiveField struct {
	*embedRecursiveFieldNext
}

type embedRecursiveFieldNext struct {
	Next *embedRecursiveField
}

type embeddedBroken struct {
	A int
	B int `json:"A"`
}

type embeddedChan struct {
	C chan int
}

type aliasDeep struct {
	F float64
}

type aliasInner struct {
	aliasDeep
}

type aliasOfInner = aliasInner

type aliasOuter struct {
	aliasInner
	aliasOfInner
}

type aliasPtrOuter struct {
	*aliasInner
	aliasOfInner
}

type shadowedInlineInner struct {
	X chan int `json:",inline"`
}

type shadowedInlineOuter struct {
	X int
	shadowedInlineInner
}

type shadowedEmbedInner struct {
	X chan int `json:",embed"`
}

type shadowedEmbedOuter struct {
	X int
	shadowedEmbedInner
}

type shadowedQuotedInner struct {
	X chan int `json:"'X'"`
}

type shadowedQuotedOuter struct {
	X int
	shadowedQuotedInner
}

type shadowedInlineMapInner struct {
	X map[string]chan int `json:",inline"`
}

type shadowedInlineMapOuter struct {
	X int
	shadowedInlineMapInner
}

type embeddedChanInner struct {
	C chan int
}

type embeddedIntInner struct {
	X int
}

type inlineMapChanInner struct {
	N map[string]chan int `json:",inline"`
}

type inlineMapChanInner2 struct {
	N2 map[string]chan int `json:",inline"`
}

type embedMapChanInner struct {
	N map[string]chan int `json:",embed"`
}

// JSONv2MarshalFieldResolution contains test cases for the resolution of the
// fields, which are encoded by encoding/json/v2, and for the caching of the
// results of already checked types.
func JSONv2MarshalFieldResolution() {
	var err error

	// A type checked behind a slice, pointer or `omitzero` field is still
	// unsupported, if it is used directly.
	var sliceThenDirect struct {
		A []cacheChan
		B cacheChan
	}
	_, err = json.Marshal(sliceThenDirect) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var ptrThenDirect struct {
		P *cacheStruct
		V cacheStruct
	}
	_, err = json.Marshal(ptrThenDirect) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var omitzeroThenDirect struct {
		A cacheStruct `json:",omitzero"`
		B cacheStruct
	}
	_, err = json.Marshal(omitzeroThenDirect) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var sliceThenDirectStd struct {
		A []cacheChan
		B cacheChan
	}
	_, err = stdjson.Marshal(sliceThenDirectStd) // want "`encoding/json.Marshal` for unsupported type `chan int` found"
	_ = err

	// Fields shadowed by a less nested field or ambiguous fields at the same
	// depth are not encoded.
	var shadowedChan shadowedChanOuter
	_, err = json.Marshal(shadowedChan) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var ambiguousChan ambiguousChanOuter
	_, err = json.Marshal(ambiguousChan) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var shadowedString shadowedStringOuter
	_, err = json.Marshal(shadowedString) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// For fields at the same depth, a field with an explicit JSON name takes
	// precedence over a field without JSON name.
	var taggedChanWins taggedChanOuter
	_, err = json.Marshal(taggedChanWins) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var taggedIntWins untaggedChanOuter
	_, err = json.Marshal(taggedIntWins) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Embedding a struct in itself is not recursive, because an embedded
	// struct is only visited once.
	var self embedSelf
	_, err = json.Marshal(self) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var mutual embedMutual1
	_, err = json.Marshal(mutual) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var selfNamed embedSelfNamed
	_, _ = json.Marshal(selfNamed) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.embedSelfNamed` found"

	var recursiveField embedRecursiveField
	_, _ = json.Marshal(recursiveField) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe recursive type `jsonv2.embedRecursiveField` found"

	// The definition of an embedded struct is checked, even if it is
	// embedded through a nil pointer, but its fields are not encoded.
	var embedBrokenPtr struct {
		*embeddedBroken
	}
	_, err = json.Marshal(embedBrokenPtr) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `A` in struct `jsonv2.embeddedBroken` found"
	_ = err

	var embedChanPtr struct {
		*embeddedChan
	}
	_, _ = json.Marshal(embedChanPtr)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(embedChanPtr) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var embedChan struct {
		embeddedChan
	}
	_, err = json.Marshal(embedChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// A nil pointer is encoded as null, it is reported nevertheless.
	var chanPtr *chan int
	_, _ = json.Marshal(chanPtr)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(chanPtr) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	ch := make(chan int)
	_, err = json.Marshal(&ch) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err
	_, err = json.Marshal((new(chan int))) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var durationPtr *time.Duration
	_, err = json.Marshal(durationPtr) // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_ = err

	// An alias denotes the same type as the aliased type. A struct, which is
	// embedded by its name and by an alias, is only visited once, its
	// embedded structs are therefore encoded.
	var alias aliasOuter
	_, _ = json.Marshal(alias)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"
	_, err = json.Marshal(alias) // err is checked
	_ = err

	var aliasPtr aliasPtrOuter
	_, _ = json.Marshal(aliasPtr)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"
	_, err = json.Marshal(aliasPtr) // err is checked
	_ = err

	// Identical unnamed struct types are the same type. Such a struct, which
	// is embedded by multiple fields, is only visited once, its embedded
	// structs are therefore encoded.
	var identicalEmbed struct {
		A struct{ embeddedChan } `json:",inline,embed"`
		B struct{ embeddedChan } `json:",inline,embed"`
	}
	_, _ = json.Marshal(identicalEmbed)   // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_, err = json.Marshal(identicalEmbed) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var identicalEmbedPtr struct {
		A struct{ embeddedChan }  `json:",inline,embed"`
		B *struct{ embeddedChan } `json:",inline,embed"`
	}
	_, err = json.Marshal(identicalEmbedPtr) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// With the `embed` option only, the fields are regular fields for Go
	// 1.26, with the `inline` option only, they are regular fields as of Go
	// 1.27. The channel is encoded by all versions.
	var identicalEmbedGo127 struct {
		A struct{ embeddedChan } `json:",embed"`
		B struct{ embeddedChan } `json:",embed"`
	}
	_, err = json.Marshal(identicalEmbedGo127) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var identicalEmbedGo126 struct {
		A struct{ embeddedChan } `json:",inline"`
		B struct{ embeddedChan } `json:",inline"`
	}
	_, err = json.Marshal(identicalEmbedGo126) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// Struct types with different struct tags or field types are not
	// identical, both are visited and the promoted fields are in conflict.
	var distinctEmbedTag struct {
		A struct{ embeddedChan } `json:",inline,embed"`
		B struct {
			embeddedChan `json:""`
		} `json:",inline,embed"`
	}
	_, err = json.Marshal(distinctEmbedTag) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	var distinctEmbedPtr struct {
		A struct{ embeddedChan }  `json:",inline,embed"`
		B struct{ *embeddedChan } `json:",inline,embed"`
	}
	_, err = json.Marshal(distinctEmbedPtr) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Fields with the `inline` option are regular fields as of Go 1.27 and
	// fields with the `embed` option or a single-quoted name are regular
	// fields for Go 1.26. If such a field is shadowed by a less nested
	// field, it is not encoded by this version, an unsupported type is
	// therefore only unsafe.
	var shadowedInline shadowedInlineOuter
	_, _ = json.Marshal(shadowedInline)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: type `chan int` must be a struct, a map with string key or jsontext.Value"
	_, err = json.Marshal(shadowedInline) // err is checked
	_ = err

	var shadowedEmbed shadowedEmbedOuter
	_, _ = json.Marshal(shadowedEmbed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `X` found: type `chan int` must be a struct, a map with string key or jsontext.Value"
	_, err = json.Marshal(shadowedEmbed) // err is checked
	_ = err

	var shadowedQuoted shadowedQuotedOuter
	_, _ = json.Marshal(shadowedQuoted)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'X'` on field `X` found"
	_, err = json.Marshal(shadowedQuoted) // err is checked
	_ = err

	var shadowedInlineMap shadowedInlineMapOuter
	_, _ = json.Marshal(shadowedInlineMap)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(shadowedInlineMap) // err is checked
	_ = err

	// Without a name conflict, these fields are rejected or encoded by all
	// versions.
	var inlineChan struct {
		X chan int `json:",inline"`
	}
	_, err = json.Marshal(inlineChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var embedOptionChan struct {
		X chan int `json:",embed"`
	}
	_, err = json.Marshal(embedOptionChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var quotedNameChan struct {
		X chan int `json:"'X'"`
	}
	_, err = json.Marshal(quotedNameChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// A name conflict with a field of the same struct is rejected by the
	// version, for which the field is a regular field.
	var conflictEmbedChan struct {
		X chan int `json:",embed"`
		Y int      `json:"X"`
	}
	_, err = json.Marshal(conflictEmbedChan) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe embedded field `X` found: type `chan int` must be a struct, a map with string key or jsontext.Value"
	_ = err

	var conflictInlineChan struct {
		X chan int `json:",inline"`
		Y int      `json:"X"`
	}
	_, err = json.Marshal(conflictInlineChan) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe embedded field `X` found: type `chan int` must be a struct, a map with string key or jsontext.Value"
	_ = err

	// The fields of a struct with the `inline` option are promoted by
	// encoding/json/v2 of Go 1.26, the fields of a struct with the `embed`
	// option as of Go 1.27, while the other version encodes the struct as
	// regular field. A promoted field can be shadowed by a less nested
	// field or be ambiguous, an unsupported type of such a field is
	// therefore only unsafe.
	var inlineStructShadowed struct {
		C  int
		In embeddedChanInner `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineStructShadowed) // err is checked
	_ = err

	var embedStructShadowed struct {
		C  int
		In embeddedChanInner `json:",embed"`
	}
	_, _ = json.Marshal(embedStructShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(embedStructShadowed) // err is checked
	_ = err

	var inlineStructPtrShadowed struct {
		C  int
		In *embeddedChanInner `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructPtrShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineStructPtrShadowed) // err is checked
	_ = err

	var inlineStructNestedShadowed struct {
		C  int
		In struct {
			embeddedChanInner
			D int
		} `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructNestedShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineStructNestedShadowed) // err is checked
	_ = err

	var inlineStructShadowedByQuoted struct {
		X  int               `json:"'C'"`
		In embeddedChanInner `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructShadowedByQuoted)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'C'` on field `X` found"
	_, err = json.Marshal(inlineStructShadowedByQuoted) // err is checked
	_ = err

	var inlineStructAmbiguous struct {
		ambiguousChan1
		In embeddedIntInner `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructAmbiguous)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineStructAmbiguous) // err is checked
	_ = err

	var embedStructAmbiguous struct {
		ambiguousChan1
		In embeddedIntInner `json:",embed"`
	}
	_, _ = json.Marshal(embedStructAmbiguous)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(embedStructAmbiguous) // err is checked
	_ = err

	var inlineStructTwice struct {
		embeddedChanInner
		In embeddedChanInner `json:",inline"`
	}
	_, _ = json.Marshal(inlineStructTwice)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineStructTwice) // err is checked
	_ = err

	// A struct with the `embed` and the `inline` option is embedded by all
	// versions.
	var embedInlineStructShadowed struct {
		C  int
		In embeddedChanInner `json:",embed,inline"`
	}
	_, err = json.Marshal(embedInlineStructShadowed) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// An embedded struct is embedded by all versions, regardless of the
	// `inline` option.
	var inlineStructDeepShadowed struct {
		In struct {
			C                 int
			embeddedChanInner `json:",inline"`
		} `json:",inline"`
	}
	_, err = json.Marshal(inlineStructDeepShadowed) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Without a name conflict, the promoted field is encoded by all
	// versions.
	var inlineStructChan struct {
		In embeddedChanInner `json:",inline"`
	}
	_, err = json.Marshal(inlineStructChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var embedStructChan struct {
		In embeddedChanInner `json:",embed"`
	}
	_, err = json.Marshal(embedStructChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var embedInlineStructChan struct {
		In embeddedChanInner `json:",embed,inline"`
	}
	_, err = json.Marshal(embedInlineStructChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// The definition of a struct with the `inline` or `embed` option is
	// checked by all versions.
	var inlineStructUnexportedTag struct {
		C  int
		In struct {
			A int
			a int `json:"x"`
		} `json:",inline"`
	}
	_, err = json.Marshal(inlineStructUnexportedTag) // want "`encoding/json/v2.Marshal` for unsupported struct tag on unexported field `a` found"
	_ = err

	var inlineStructDuplicate struct {
		In struct {
			A int `json:"x"`
			B int `json:"x"`
		} `json:",inline"`
	}
	_, err = json.Marshal(inlineStructDuplicate) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `x` in struct .* found"
	_ = err

	// Of the embedded maps (`inline` option for Go 1.26, `embed` option as
	// of Go 1.27), only the one, which exists alone at the shallowest depth,
	// is encoded.
	var inlineMapShadowed struct {
		M map[string]int `json:",inline"`
		inlineMapChanInner
	}
	_, _ = json.Marshal(inlineMapShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` as map key found"
	_, err = json.Marshal(inlineMapShadowed) // err is checked
	_ = err

	var embedMapShadowed struct {
		M map[string]int `json:",embed"`
		embedMapChanInner
	}
	_, _ = json.Marshal(embedMapShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` as map key found"
	_, err = json.Marshal(embedMapShadowed) // err is checked
	_ = err

	var inlineMapAmbiguous struct {
		inlineMapChanInner
		inlineMapChanInner2
	}
	_, _ = json.Marshal(inlineMapAmbiguous)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsupported type `chan int` found"
	_, err = json.Marshal(inlineMapAmbiguous) // err is checked
	_ = err

	var inlineMapDominant struct {
		inlineMapChanInner
	}
	_, err = json.Marshal(inlineMapDominant) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	// A struct, which embeds more than one map or jsontext.Value, is
	// rejected by the versions, which embed the fields.
	var twoInlineMaps struct {
		A map[string]int `json:",inline"`
		B map[string]int `json:",inline"`
	}
	_, _ = json.Marshal(twoInlineMaps)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` as map key found"
	_, err = json.Marshal(twoInlineMaps) // err is checked
	_ = err

	var twoInlineMapsChan struct {
		A map[string]chan int `json:",inline"`
		B map[string]chan int `json:",inline"`
	}
	_, err = json.Marshal(twoInlineMapsChan) // want "`encoding/json/v2.Marshal` for unsupported type `chan int` found"
	_ = err

	var twoEmbedInlineMaps struct {
		A map[string]int `json:",embed,inline"`
		B map[string]int `json:",embed,inline"`
	}
	_, err = json.Marshal(twoEmbedInlineMaps) // want "`encoding/json/v2.Marshal` for unsupported embedded field `B` found: only one map or jsontext.Value can be embedded in struct .*"
	_ = err

	// Options other than `embed`, `inline` and `unknown` are rejected for
	// embedded structs by all versions.
	var embeddedInlineOmitempty struct {
		inner `json:",inline,omitempty"`
	}
	_, err = json.Marshal(embeddedInlineOmitempty) // want "`encoding/json/v2.Marshal` for unsupported embedded field `inner` found: option `omitempty` is not allowed, only `embed` is supported"
	_ = err

	// An embedded struct with a JSON name and the `inline` option is
	// rejected by encoding/json/v2 of Go 1.26 and is a regular field as of
	// Go 1.27.
	var embeddedNamedInline struct {
		inner `json:"x,inline"`
	}
	_, _ = json.Marshal(embeddedNamedInline)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `inner` found: JSON object name `x` is not allowed"
	_, err = json.Marshal(embeddedNamedInline) // err is checked
	_ = err
}

// JSONv2MarshalAlwaysFailing contains test cases for struct definitions,
// which are only rejected by some versions of encoding/json/v2 (unsafe) or by
// all versions (unsupported).
func JSONv2MarshalAlwaysFailing() {
	var err error

	// encoding/json/v2 of Go 1.26 supports time.Duration with the `format`
	// option.
	var durationFormat struct {
		D time.Duration `json:",format:units"`
	}
	_, _ = json.Marshal(durationFormat)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:units` on field `D` found"
	_, err = json.Marshal(durationFormat) // err is checked
	_ = err

	// Conflicts with fields with the `embed` option are only rejected by
	// encoding/json/v2 of Go 1.26.
	var dupEmbedOption struct {
		Inner inner `json:",embed"`
		B     int   `json:"Inner"`
	}
	_, _ = json.Marshal(dupEmbedOption)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe duplicate JSON object name `Inner` in struct .* found"
	_, err = json.Marshal(dupEmbedOption) // err is checked
	_ = err

	// Single-quoted options are accepted by encoding/json/v2 of Go 1.26,
	// unless they only consist of letters and digits.
	var quotedOption struct {
		A int `json:"a,'x y'"`
	}
	_, _ = json.Marshal(quotedOption)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `'x y'` on field `A` found: malformed option"
	_, err = json.Marshal(quotedOption) // err is checked
	_ = err

	// Single-quoted names may contain commas for encoding/json/v2 of Go 1.26.
	var quotedNameOptions struct {
		A int `json:"'a,b',omitempty"`
	}
	_, _ = json.Marshal(quotedNameOptions)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'a,b'` on field `A` found"
	_, err = json.Marshal(quotedNameOptions) // err is checked
	_ = err

	// Misspellings of `embed` are only rejected by Go 1.27, misspellings of
	// `inline` and `unknown` only by Go 1.26.
	var misspelledEmbed struct {
		A int `json:"a,Embed"`
	}
	_, _ = json.Marshal(misspelledEmbed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `Embed` on field `A` found: invalid spelling of `embed`"
	_, err = json.Marshal(misspelledEmbed) // err is checked
	_ = err

	var misspelledInline struct {
		B int `json:"b,Inline"`
	}
	_, _ = json.Marshal(misspelledInline)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `Inline` on field `B` found: invalid spelling of `inline`"
	_, err = json.Marshal(misspelledInline) // err is checked
	_ = err

	// In combination, struct tags rejected by different versions are rejected
	// by all versions.
	var misspelledEmbedAndInline struct {
		A int `json:"a,Embed"`
		B int `json:"b,Inline"`
	}
	_, err = json.Marshal(misspelledEmbedAndInline) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe struct tag option `Embed` on field `A` found: invalid spelling of `embed`"
	_ = err

	var dashNameAndString struct {
		A string `json:"-,string"`
	}
	_, err = json.Marshal(dashNameAndString) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe JSON object name `-` on field `A` found"
	_ = err

	// Behind a pointer, struct definitions rejected by all versions in
	// combination are unsupported as well.
	var misspelledPtr *struct {
		A int `json:"a,Embed"`
		B int `json:"b,Inline"`
	}
	_, _ = json.Marshal(misspelledPtr)   // want "`encoding/json/v2.Marshal` for unsupported struct definition"
	_, err = json.Marshal(misspelledPtr) // want "`encoding/json/v2.Marshal` for unsupported struct definition"
	_ = err

	// The `unknown` option on an embedded struct is only rejected by
	// encoding/json/v2 of Go 1.26.
	var embeddedUnknown struct {
		inner `json:",unknown"`
	}
	_, _ = json.Marshal(embeddedUnknown)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe embedded field `inner` found: type `jsonv2.inner` must be a map with string key or jsontext.Value for option `unknown`"
	_, err = json.Marshal(embeddedUnknown) // err is checked
	_ = err

	// The JSON object name `-` with a trailing comma is rejected by all
	// versions.
	var dashTrailingComma struct {
		A int `json:"-,"`
	}
	_, err = json.Marshal(dashTrailingComma) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `` on field `A` found: malformed option"
	_ = err

	// Struct definitions rejected by all versions are unsupported behind
	// slices, pointers and maps as well, although these struct definitions
	// are only checked, if a value is encoded.
	var sliceDup []struct {
		A int
		B int `json:"A"`
	}
	_, _ = json.Marshal(sliceDup)   // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `A` in struct .* found"
	_, err = json.Marshal(sliceDup) // want "`encoding/json/v2.Marshal` for unsupported duplicate JSON object name `A` in struct .* found"
	_ = err

	// encoding/json/v2 of Go 1.26 supports pointers to time.Duration with the
	// `format` option as well.
	var durationPtrFormat struct {
		D *time.Duration `json:",format:units"`
	}
	_, _ = json.Marshal(durationPtrFormat)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:units` on field `D` found"
	_, err = json.Marshal(durationPtrFormat) // err is checked
	_ = err

	var durationPtrPtrFormat struct {
		D **time.Duration `json:",format:units"`
	}
	_, _ = json.Marshal(durationPtrPtrFormat)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:units` on field `D` found"
	_, err = json.Marshal(durationPtrPtrFormat) // err is checked
	_ = err

	// Single-quoted options and single-quoted values of the `format` option
	// may contain commas.
	var quotedOptionComma struct {
		A int `json:"a,'x,y'"`
	}
	_, _ = json.Marshal(quotedOptionComma)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `'x,y'` on field `A` found: malformed option"
	_, err = json.Marshal(quotedOptionComma) // err is checked
	_ = err

	var formatComma struct {
		T time.Time `json:"t,format:'2006-01-02, 15:04'"`
	}
	_, _ = json.Marshal(formatComma)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:'2006-01-02, 15:04'` on field `T` found"
	_, err = json.Marshal(formatComma) // err is checked
	_ = err

	// A single-quoted string, which is not followed by a comma, is rejected
	// by all versions.
	var quotedOptionCommaJunk struct {
		A int `json:"a,'x,y'z"`
	}
	_, err = json.Marshal(quotedOptionCommaJunk) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x` on field `A` found: malformed option"
	_ = err

	var formatCommaJunk struct {
		T time.Time `json:"t,format:'a,b'z"`
	}
	_, err = json.Marshal(formatCommaJunk) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:'a` on field `T` found: malformed value for `format`"
	_ = err

	// Single-quoted strings, which are not terminated or invalid, are
	// rejected by all versions.
	var unterminatedOption struct {
		A int `json:"a,'x,y"`
	}
	_, err = json.Marshal(unterminatedOption) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x` on field `A` found: malformed option"
	_ = err

	var unterminatedOptionOnly struct {
		A int `json:",'x"`
	}
	_, err = json.Marshal(unterminatedOptionOnly) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x` on field `A` found: malformed option"
	_ = err

	var quotedOptionJunk struct {
		A int `json:",'x-'y"`
	}
	_, err = json.Marshal(quotedOptionJunk) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x-'y` on field `A` found: malformed option"
	_ = err

	var quotedOptionInvalidEscape struct {
		A int `json:",'x\\qy'"`
	}
	_, err = json.Marshal(quotedOptionInvalidEscape) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x\\\\qy'` on field `A` found: malformed option"
	_ = err

	var unterminatedFormat struct {
		A int `json:",format:'abc"`
	}
	_, err = json.Marshal(unterminatedFormat) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:'abc` on field `A` found: malformed value for `format`"
	_ = err

	var unterminatedName struct {
		A int `json:"'abc"`
	}
	_, err = json.Marshal(unterminatedName) // want "`encoding/json/v2.Marshal` for unsupported JSON object name `'abc` on field `A` found"
	_ = err

	var quotedNameJunk struct {
		A int `json:"'a'b"`
	}
	_, err = json.Marshal(quotedNameJunk) // want "`encoding/json/v2.Marshal` for unsupported JSON object name `'a'b` on field `A` found"
	_ = err

	// Valid single-quoted strings with escape sequences are accepted by
	// encoding/json/v2 of Go 1.26.
	var quotedOptionEscape struct {
		A int `json:",'x\\'y'"`
	}
	_, _ = json.Marshal(quotedOptionEscape)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `'x\\\\'y'` on field `A` found: malformed option"
	_, err = json.Marshal(quotedOptionEscape) // err is checked
	_ = err

	var formatQuotedEmpty struct {
		A int `json:",format:''"`
	}
	_, _ = json.Marshal(formatQuotedEmpty)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:''` on field `A` found"
	_, err = json.Marshal(formatQuotedEmpty) // err is checked
	_ = err

	// A single-quoted option, which appears more than once, is rejected by
	// all versions.
	var quotedOptionDuplicate struct {
		A int `json:",'x-y','x-y'"`
	}
	_, err = json.Marshal(quotedOptionDuplicate) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `'x-y'` on field `A` found: duplicate option"
	_ = err

	// The `format` option without a valid value or followed by another
	// option is rejected by all versions.
	var formatEmptyValue struct {
		A int `json:",format:"`
	}
	_, err = json.Marshal(formatEmptyValue) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:` on field `A` found: malformed value for `format`"
	_ = err

	var formatValueJunk struct {
		A int `json:",format:x-y"`
	}
	_, err = json.Marshal(formatValueJunk) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x-y` on field `A` found: malformed value for `format`"
	_ = err

	var formatNotLast struct {
		A int `json:",format:x,omitempty"`
	}
	_, err = json.Marshal(formatNotLast) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `omitempty` on field `A` found: the `format` option must be specified last"
	_ = err

	// The name of a field with a single-quoted name conflicts with the
	// same name of another field for encoding/json/v2 of Go 1.26.
	var quotedNameDuplicate struct {
		A int `json:"'a'"`
		B int `json:"a"`
	}
	_, err = json.Marshal(quotedNameDuplicate) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe JSON object name `'a'` on field `A` found"
	_ = err

	// encoding/json/v2 of Go 1.27 does not reject the `string` option on
	// types with marshal methods, the methods are called without considering
	// the option. Such a struct is therefore not rejected by all versions in
	// combination with a struct tag rejected by Go 1.26.
	var stringMarshalText struct {
		A marshalText `json:"a,string"`
	}
	_, _ = json.Marshal(stringMarshalText)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.marshalText` found"
	_, err = json.Marshal(stringMarshalText) // err is checked
	_ = err

	var dashNameAndStringMarshalText struct {
		A marshalText `json:"-,string"`
	}
	_, _ = json.Marshal(dashNameAndStringMarshalText)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err = json.Marshal(dashNameAndStringMarshalText) // err is checked
	_ = err

	var dashNameAndStringPtrMarshalJSON struct {
		A ptrMarshalJSON `json:"-,string"`
	}
	_, _ = json.Marshal(dashNameAndStringPtrMarshalJSON)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err = json.Marshal(dashNameAndStringPtrMarshalJSON) // err is checked
	_ = err

	var dashNameAndStringMarshalJSONTo struct {
		A marshalJSONTo `json:"-,string"`
	}
	_, _ = json.Marshal(dashNameAndStringMarshalJSONTo)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err = json.Marshal(dashNameAndStringMarshalJSONTo) // err is checked
	_ = err

	var dashNameAndStringAppendText struct {
		A appendText `json:"-,string"`
	}
	_, _ = json.Marshal(dashNameAndStringAppendText)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err = json.Marshal(dashNameAndStringAppendText) // err is checked
	_ = err

	var dashNameAndStringMarshalerPtr struct {
		A *marshalText `json:"-,string"`
	}
	_, _ = json.Marshal(dashNameAndStringMarshalerPtr)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `-` on field `A` found"
	_, err = json.Marshal(dashNameAndStringMarshalerPtr) // err is checked
	_ = err

	// The `string` option is rejected for time.Time and interfaces, although
	// they have marshal methods.
	var dashNameAndStringTime struct {
		A time.Time `json:"-,string"`
	}
	_, err = json.Marshal(dashNameAndStringTime) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe JSON object name `-` on field `A` found"
	_ = err

	var dashNameAndStringInterface struct {
		A json.Marshaler `json:"-,string"`
	}
	_, err = json.Marshal(dashNameAndStringInterface) // want "`encoding/json/v2.Marshal` for unsupported struct definition \\(rejected by all versions of encoding/json/v2\\) found: unsafe JSON object name `-` on field `A` found"
	_ = err
}

type constString string

type constMarshalText string

func (constMarshalText) MarshalText() ([]byte, error) {
	return []byte(`mt`), nil
}

const (
	validString   constString      = "valid"
	invalidString constString      = "\xff"
	floatConst                     = 1.5
	marshalConst  constMarshalText = "mt"
)

// JSONv2MarshalConstants contains test cases for constant arguments. A string
// constant with valid UTF-8 and a float constant (constants are always finite)
// are always encoded without error.
func JSONv2MarshalConstants() {
	var err error
	var buf bytes.Buffer

	_, err = json.Marshal("hello") // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(1.5) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(("hello")) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(validString) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_, err = json.Marshal(float32(floatConst)) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err
	_ = json.MarshalWrite(&buf, "hello") // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked$"

	// A string constant with invalid UTF-8 fails.
	_, _ = json.Marshal(invalidString) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.constString` found"
	_, _ = json.Marshal("\xff")        // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `string` found"

	// The encoding of types with methods does not only depend on the value.
	_, _ = json.Marshal(marshalConst) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `jsonv2.constMarshalText` found"

	// time.Duration is always unsupported.
	_, err = json.Marshal(time.Second) // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_ = err

	// Options may change the encoding of any value.
	_, _ = json.Marshal("hello", json.Deterministic(true)) // want "Error return value of `encoding/json/v2.Marshal` is not checked: options passed, safety of the encoding can not be determined"

	// For backwards compatibility, constants are not considered for
	// encoding/json.
	_, _ = stdjson.Marshal(1.5) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `float64` found"
}

type formatNamedByte byte

type formatShadowedInner struct {
	A int `json:",format:x"`
}

// JSONv2MarshalFormatValues contains test cases for the values of the `format`
// option. The option is rejected as of Go 1.27, while encoding/json/v2 of
// Go 1.26 (GOEXPERIMENT=jsonv2) supports it depending on the type of the
// field. A value, which is not supported for the type of the field, is
// therefore rejected by all versions.
func JSONv2MarshalFormatValues() {
	var err error

	var formatInt struct {
		A int `json:",format:x"`
	}
	_, err = json.Marshal(formatInt) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `int`"
	_ = err

	var formatString struct {
		A string `json:",format:'a b'"`
	}
	_, err = json.Marshal(formatString) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:'a b'` on field `A` found: invalid value for type `string`"
	_ = err

	var formatPtrInt struct {
		A *int `json:",format:x"`
	}
	_, err = json.Marshal(formatPtrInt) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `\\*int`"
	_ = err

	var formatIntOmitzero struct {
		A int `json:",omitzero,format:x"`
	}
	_, err = json.Marshal(formatIntOmitzero) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `int`"
	_ = err

	var formatStruct struct {
		A inner `json:",format:x"`
	}
	_, err = json.Marshal(formatStruct) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `jsonv2.inner`"
	_ = err

	var formatInterface struct {
		A json.Marshaler `json:",format:x"`
	}
	_, err = json.Marshal(formatInterface) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `encoding/json/v2.Marshaler`"
	_ = err

	var formatFloat struct {
		A float64 `json:",format:x"`
	}
	_, err = json.Marshal(formatFloat) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `float64`"
	_ = err

	var formatBytes struct {
		A []byte `json:",format:emitnull"`
	}
	_, err = json.Marshal(formatBytes) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:emitnull` on field `A` found: invalid value for type `\\[\\]byte`"
	_ = err

	var formatNamedBytes struct {
		A []formatNamedByte `json:",format:base64"`
	}
	_, err = json.Marshal(formatNamedBytes) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:base64` on field `A` found: invalid value for type `\\[\\]jsonv2.formatNamedByte`"
	_ = err

	var formatSlice struct {
		A []int `json:",format:base64"`
	}
	_, err = json.Marshal(formatSlice) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:base64` on field `A` found: invalid value for type `\\[\\]int`"
	_ = err

	var formatArray struct {
		A [2]int `json:",format:emitnull"`
	}
	_, err = json.Marshal(formatArray) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:emitnull` on field `A` found: invalid value for type `\\[2\\]int`"
	_ = err

	var formatMap struct {
		A map[int]int `json:",format:x"`
	}
	_, err = json.Marshal(formatMap) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `map\\[int\\]int`"
	_ = err

	var formatTime struct {
		A time.Time `json:",format:x"`
	}
	_, err = json.Marshal(formatTime) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `time.Time`"
	_ = err

	var formatDuration struct {
		A time.Duration `json:",format:x"`
	}
	_, err = json.Marshal(formatDuration) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `time.Duration`"
	_ = err

	// Without a value, time.Duration has no representation.
	var formatDurationEmpty struct {
		A time.Duration `json:",format:''"`
	}
	_, err = json.Marshal(formatDurationEmpty) // want "`encoding/json/v2.Marshal` for unsupported type `time.Duration` found"
	_ = err

	// Values supported by encoding/json/v2 of Go 1.26.
	var formatFloatNonfinite struct {
		A float64 `json:",format:nonfinite"`
	}
	_, _ = json.Marshal(formatFloatNonfinite)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:nonfinite` on field `A` found"
	_, err = json.Marshal(formatFloatNonfinite) // err is checked
	_ = err

	var formatBytesBase64 struct {
		A []byte            `json:",format:base64"`
		B [2]byte           `json:",format:hex"`
		C *[]byte           `json:",format:array"`
		D []int             `json:",format:emitnull"`
		E []formatNamedByte `json:",format:emitempty"`
		F map[int]int       `json:",format:emitempty"`
		G time.Time         `json:",format:unix"`
		H time.Time         `json:",format:'2006-01-02'"`
		I time.Duration     `json:",format:iso8601"`
	}
	_, _ = json.Marshal(formatBytesBase64)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:base64` on field `A` found"
	_, err = json.Marshal(formatBytesBase64) // err is checked
	_ = err

	// The empty value is the same as no `format` option.
	var formatIntEmpty struct {
		A int `json:",format:''"`
	}
	_, _ = json.Marshal(formatIntEmpty)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:''` on field `A` found"
	_, err = json.Marshal(formatIntEmpty) // err is checked
	_ = err

	// The option is not considered for types with marshal methods.
	var formatMarshalText struct {
		A marshalText    `json:",format:x"`
		B ptrMarshalJSON `json:",format:x"`
	}
	_, _ = json.Marshal(formatMarshalText)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:x` on field `A` found"
	_, err = json.Marshal(formatMarshalText) // err is checked
	_ = err

	// The option is only considered for the fields, which are encoded.
	var formatShadowed struct {
		A int
		formatShadowedInner
	}
	_, _ = json.Marshal(formatShadowed)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe struct tag option `format:x` on field `A` found"
	_, err = json.Marshal(formatShadowed) // err is checked
	_ = err

	var formatEmbedded struct {
		formatShadowedInner
	}
	_, err = json.Marshal(formatEmbedded) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `int`"
	_ = err
}

type versionQuotedNameInner struct {
	A int `json:"'a'"`
}

type versionQuotedNameFloatInner struct {
	A int `json:"'a'"`
	F float64
}

type versionDashNameInner struct {
	A int `json:"-,omitempty"`
}

// JSONv2MarshalVersionSpecificTypes contains test cases for fields of a type,
// which is rejected by one version of encoding/json/v2 only. Such a type does
// not matter, if the field is only encoded by the other version.
func JSONv2MarshalVersionSpecificTypes() {
	var err error

	// The field F of In is shadowed as of Go 1.27, where its type is
	// rejected because of the single-quoted name.
	var onlyGo126 struct {
		F  int
		In struct {
			F versionQuotedNameInner
		} `json:",embed"`
	}
	_, err = json.Marshal(onlyGo126) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// The field F of In is shadowed for Go 1.26, where its type is
	// rejected because of the JSON object name `-`.
	var onlyGo127 struct {
		F  int
		In struct {
			F versionDashNameInner
		} `json:",inline"`
	}
	_, err = json.Marshal(onlyGo127) // want "Error return value of `encoding/json/v2.Marshal` is checked but passed argument is safe"
	_ = err

	// Unsafe types are still reported for the version, which encodes the
	// field.
	var onlyGo126Float struct {
		F  int
		In struct {
			F versionQuotedNameFloatInner
		} `json:",embed"`
	}
	_, _ = json.Marshal(onlyGo126Float)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"
	_, err = json.Marshal(onlyGo126Float) // err is checked
	_ = err

	// Without the shadowing field, the type is encoded by Go 1.27 as well.
	var bothVersions struct {
		In struct {
			F versionQuotedNameInner
		} `json:",embed"`
	}
	_, _ = json.Marshal(bothVersions)   // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe JSON object name `'a'` on field `A` found"
	_, err = json.Marshal(bothVersions) // err is checked
	_ = err
}

type cycleVersionsOuter struct {
	F *cycleVersionsA `json:",unknown"`
}

type cycleVersionsA struct {
	B *cycleVersionsB
}

type cycleVersionsB struct {
	A *cycleVersionsA `json:",format:x"`
}

// JSONv2MarshalRecursiveTypesVersions contains test cases for recursive types,
// which are not reached the same way by all versions of encoding/json/v2.
func JSONv2MarshalRecursiveTypesVersions() {
	// Go 1.26 embeds the fields of cycleVersionsA (and rejects the `unknown`
	// option on a struct), Go 1.27 encodes the field F as regular field. The
	// types cycleVersionsA and cycleVersionsB reference each other and are
	// therefore reached in a different order by the versions. Nevertheless,
	// the `format` option of cycleVersionsB is found for both versions.
	var outer cycleVersionsOuter
	_, _ = json.Marshal(outer)    // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `\\*jsonv2.cycleVersionsA`"
	_, err := json.Marshal(outer) // want "`encoding/json/v2.Marshal` for unsupported struct tag option `format:x` on field `A` found: invalid value for type `\\*jsonv2.cycleVersionsA`"
	_ = err
}

// runFuncV2 calls the passed function.
func runFuncV2(f func()) { f() }

// JSONv2MarshalFuncLit contains test cases for JSON calls inside function
// literals (see https://github.com/breml/errchkjson/issues/95).
func JSONv2MarshalFuncLit(w io.Writer) {
	var f float64

	runFuncV2(func() {
		_, _ = json.Marshal(f) // want "Error return value of `encoding/json/v2.Marshal` is not checked: unsafe type `float64` found"
	})

	runFuncV2(func() {
		_ = json.MarshalWrite(w, f) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `float64` found"
	})

	defer func() {
		enc := jsontext.NewEncoder(w)
		_ = json.MarshalEncode(enc, f) // want "Error return value of `encoding/json/v2.MarshalEncode` is not checked: unsafe type `float64` found"
	}()
}

// JSONv2MarshalErrorUsed contains test cases, where the error of a JSON call
// is used, but not assigned to a variable or passed as argument (see
// https://github.com/breml/errchkjson/issues/96).
func JSONv2MarshalErrorUsed(w io.Writer) {
	enc := jsontext.NewEncoder(w)
	var f float64
	var errs []error
	ch := make(chan error, 1)

	if json.MarshalWrite(w, f) != nil { // the error is compared
		return
	}
	switch json.MarshalWrite(w, f) { // the error is used as switch tag
	case nil:
	}
	errs = append(errs, json.MarshalWrite(w, f)) // the error is stored
	ch <- json.MarshalWrite(w, f)                // the error is sent
	_ = map[string]error{"a": json.MarshalEncode(enc, f)}
	_ = errs

	// The error is discarded.
	json.MarshalWrite(w, f)       // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `float64` found"
	defer json.MarshalWrite(w, f) // want "Error return value of `encoding/json/v2.MarshalWrite` is not checked: unsafe type `float64` found"
}

// JSONMarshalPtrMarshalJSONTo contains test cases for encoding/json with
// MarshalJSONTo methods with a pointer receiver, which are only called for
// addressable values (see https://github.com/breml/errchkjson/issues/92).
func JSONMarshalPtrMarshalJSONTo() {
	var v ptrMarshalJSONTo
	_, err := stdjson.Marshal(v) // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_ = err
	_, _ = stdjson.Marshal(&v) // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `jsonv2.ptrMarshalJSONTo` found"
}
