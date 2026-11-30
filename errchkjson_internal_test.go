package errchkjson

import (
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"testing"
)

// TestJSONSafeRecursiveTypes checks types referencing each other. Every type
// must be checked only once, otherwise the check does not finish in
// reasonable time (the number of paths through the types grows factorially).
func TestJSONSafeRecursiveTypes(t *testing.T) {
	const count = 50

	pkg := types.NewPackage("example.com/p", "p")
	named := make([]*types.Named, count)
	for i := range named {
		named[i] = types.NewNamed(types.NewTypeName(token.NoPos, pkg, fmt.Sprintf("T%d", i), nil), nil, nil)
	}
	for i, n := range named {
		fields := []*types.Var{types.NewField(token.NoPos, pkg, "ID", types.Typ[types.Int], false)}
		for j, other := range named {
			if i != j {
				fields = append(fields, types.NewField(token.NoPos, pkg, fmt.Sprintf("F%d", j), types.NewPointer(other), false))
			}
		}
		n.SetUnderlying(types.NewStruct(fields, nil))
	}

	e := &errchkjson{}

	// Recursive types are unsafe.
	tests := []struct {
		name string
		v2   bool
		want string
	}{
		{name: "encoding/json", v2: false, want: "unsafe recursive type `example.com/p.T0` found"},
		{name: "encoding/json/v2", v2: true, want: "unsafe recursive type `example.com/p.T0` found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// For encoding/json, all types are checked by the first pass,
			// where recursive types are not considered unsafe.
			err, _ := e.jsonSafeArg(named[0], false, tc.v2)
			if err == nil || err.Error() != tc.want {
				t.Errorf("jsonSafe() = %v, want %q", err, tc.want)
			}
			if isUnsupported(err) {
				t.Errorf("jsonSafe() = %v, want unsafe instead of unsupported", err)
			}
		})
	}
}

func TestParseJSONTag(t *testing.T) {
	tests := []struct {
		tag         string
		wantName    string
		wantOptions []string
	}{
		{tag: "", wantName: "", wantOptions: nil},
		{tag: "name", wantName: "name", wantOptions: nil},
		{tag: ",omitempty", wantName: "", wantOptions: []string{"omitempty"}},
		{tag: "name,omitempty,string", wantName: "name", wantOptions: []string{"omitempty", "string"}},
		{tag: "name,format:RFC3339", wantName: "name", wantOptions: []string{"format:RFC3339"}},
		{tag: "name,", wantName: "name", wantOptions: []string{""}},
		// Single-quoted names are not supported by encoding/json/v2 in Go 1.27,
		// the quotes are part of the name.
		{tag: "'a,b'", wantName: "'a", wantOptions: []string{"b'"}},
		{tag: "'a',string", wantName: "'a'", wantOptions: []string{"string"}},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			name, options := parseJSONTag(tc.tag)
			if name != tc.wantName {
				t.Errorf("parseJSONTag(%q) name = %q, want %q", tc.tag, name, tc.wantName)
			}
			if !slices.Equal(options, tc.wantOptions) {
				t.Errorf("parseJSONTag(%q) options = %q, want %q", tc.tag, options, tc.wantOptions)
			}
		})
	}
}

func TestParseJSONTagV2(t *testing.T) {
	tests := []struct {
		tag         string
		wantName    string
		wantOptions []string
	}{
		{tag: "", wantName: "", wantOptions: nil},
		{tag: "name", wantName: "name", wantOptions: nil},
		{tag: "name,omitempty,string", wantName: "name", wantOptions: []string{"omitempty", "string"}},
		{tag: "name,", wantName: "name", wantOptions: []string{""}},
		// Single-quoted options and single-quoted values of the `format`
		// option may contain commas.
		{tag: "a,'x,y'", wantName: "a", wantOptions: []string{"'x,y'"}},
		{tag: "a,'x,y',omitempty", wantName: "a", wantOptions: []string{"'x,y'", "omitempty"}},
		{tag: "a,omitempty,'x,y'", wantName: "a", wantOptions: []string{"omitempty", "'x,y'"}},
		{tag: `a,'x\',y'`, wantName: "a", wantOptions: []string{`'x\',y'`}},
		{tag: "a,'x,y',", wantName: "a", wantOptions: []string{"'x,y'", ""}},
		{tag: "t,format:'2006-01-02, 15:04'", wantName: "t", wantOptions: []string{"format:'2006-01-02, 15:04'"}},
		{tag: "t,format:'a,b',omitzero", wantName: "t", wantOptions: []string{"format:'a,b'", "omitzero"}},
		// Single-quoted strings, which are malformed or not followed by a
		// comma, are split at the commas.
		{tag: "a,'x,y", wantName: "a", wantOptions: []string{"'x", "y"}},
		{tag: "a,'x,y'z", wantName: "a", wantOptions: []string{"'x", "y'z"}},
		{tag: `a,'\z,y'`, wantName: "a", wantOptions: []string{`'\z`, "y'"}},
		{tag: "t,format:'a,b'z", wantName: "t", wantOptions: []string{"format:'a", "b'z"}},
		// Single quotes are only considered at the start of an option or
		// of the value of the `format` option.
		{tag: "a,x'y,z'", wantName: "a", wantOptions: []string{"x'y", "z'"}},
		{tag: "a,case:'x,y'", wantName: "a", wantOptions: []string{"case:'x", "y'"}},
		// Single-quoted names may contain commas.
		{tag: "'a,b'", wantName: "'a,b'", wantOptions: nil},
		{tag: "'a,b',string", wantName: "'a,b'", wantOptions: []string{"string"}},
		{tag: "'a',string", wantName: "'a'", wantOptions: []string{"string"}},
		// Single-quoted names, which are malformed or not followed by a
		// comma, are split at the first comma.
		{tag: "'a,b", wantName: "'a", wantOptions: []string{"b"}},
		{tag: "'a,b'c,string", wantName: "'a", wantOptions: []string{"b'c", "string"}},
		{tag: "'abc", wantName: "'abc", wantOptions: nil},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			name, options := parseJSONTagV2(tc.tag)
			if name != tc.wantName {
				t.Errorf("parseJSONTagV2(%q) name = %q, want %q", tc.tag, name, tc.wantName)
			}
			if !slices.Equal(options, tc.wantOptions) {
				t.Errorf("parseJSONTagV2(%q) options = %q, want %q", tc.tag, options, tc.wantOptions)
			}
		})
	}
}

func TestFormatOptionWithValue(t *testing.T) {
	tests := []struct {
		tag        string
		wantOption string
		wantOK     bool
	}{
		{tag: "", wantOK: false},
		{tag: "format:x", wantOK: false}, // name, not an option
		{tag: "a,format:x", wantOption: "format:x", wantOK: true},
		{tag: "a,omitempty,format:RFC3339", wantOption: "format:RFC3339", wantOK: true},
		{tag: "a,format:x-y", wantOption: "format:x", wantOK: true},
		{tag: "a,format:", wantOK: false},
		{tag: "a,format", wantOK: false},
		{tag: "a,format:123", wantOK: false},
		{tag: "a,format:''", wantOK: false},
		{tag: "a,format:'abc", wantOK: false},
		{tag: "a,format:'abc,omitempty", wantOK: false},
		{tag: "a,format:'2006-01-02'", wantOption: "format:'2006-01-02'", wantOK: true},
		{tag: "a,format:'a,b'", wantOption: "format:'a,b'", wantOK: true},
		{tag: `a,format:'it\'s'`, wantOption: `format:'it\'s'`, wantOK: true},
		{tag: `a,format:'\z'`, wantOK: false}, // invalid escape sequence
		{tag: "a,format:'abc,format:x", wantOption: "format:x", wantOK: true},
		{tag: "a,'format:x'", wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			option, ok := formatOptionWithValue(tc.tag)
			if option != tc.wantOption || ok != tc.wantOK {
				t.Errorf("formatOptionWithValue(%q) = %q, %t, want %q, %t", tc.tag, option, ok, tc.wantOption, tc.wantOK)
			}
		})
	}
}

func TestParseJSONTagV1(t *testing.T) {
	type want struct {
		name    string // "-" if the tag does not contain a valid name.
		options []string
	}
	tests := []struct {
		tag    string
		legacy string // name for legacyV1, which does not return options.
		go126  want
		go127  want
	}{
		{tag: "", legacy: "-", go126: want{name: "-"}, go127: want{name: "-"}},
		{tag: "a", legacy: "a", go126: want{name: "a"}, go127: want{name: "a"}},
		{tag: "a/1,embed", legacy: "a/1", go126: want{"a/1", []string{"embed"}}, go127: want{"a/1", []string{"embed"}}},
		{tag: ",inline,omitzero", legacy: "-", go126: want{"-", []string{"inline", "omitzero"}}, go127: want{"-", []string{"inline", "omitzero"}}},
		// Malformed names.
		{tag: "a'b", legacy: "-", go126: want{"a", []string{""}}, go127: want{"a", []string{""}}},
		{tag: "'a,embed'", legacy: "-", go126: want{name: "a,embed"}, go127: want{"-", []string{"", "embed"}}},
		{tag: "''", legacy: "-", go126: want{name: ""}, go127: want{name: "-"}},
		{tag: `\a,embed`, legacy: "-", go126: want{"-", []string{"embed"}}, go127: want{"-", []string{"embed"}}},
		{tag: "a\xff", legacy: "-", go126: want{name: "a�"}, go127: want{name: "a�"}},
		// Quoted and malformed options.
		{tag: ",'inline'", legacy: "-", go126: want{"-", []string{"inline"}}, go127: want{"-", []string{""}}},
		{tag: ",'x,embed'", legacy: "-", go126: want{"-", []string{"x,embed"}}, go127: want{"-", []string{"", "embed"}}},
		{tag: ",embed:x", legacy: "-", go126: want{"-", []string{"", "embed"}}, go127: want{"-", []string{"", "embed"}}},
		{tag: ",,embed,", legacy: "-", go126: want{"-", []string{"", "embed"}}, go127: want{"-", []string{"", "embed"}}},
		// Values are not options, unless they are malformed.
		{tag: ",case:embed", legacy: "-", go126: want{"-", []string{"case"}}, go127: want{"-", []string{"case"}}},
		{tag: ",case:'embed'", legacy: "-", go126: want{"-", []string{"case"}}, go127: want{"-", []string{"", "case"}}},
		{tag: ",format:'x,embed'", legacy: "-", go126: want{"-", []string{"format"}}, go127: want{"-", []string{"format"}}},
		{tag: ",format:'x,embed", legacy: "-", go126: want{"-", []string{"", "embed", "format"}}, go127: want{"-", []string{"", "embed", "format"}}},
		{tag: ",format:''embed", legacy: "-", go126: want{"-", []string{"embed", "format"}}, go127: want{"-", []string{"", "format"}}},
		{tag: ",embed:format:x", legacy: "-", go126: want{"-", []string{"", "embed"}}, go127: want{"-", []string{"", "embed"}}},
	}
	for _, tc := range tests {
		for version, want := range map[goVersions]want{legacyV1: {name: tc.legacy}, go126: tc.go126, go127: tc.go127} {
			t.Run(fmt.Sprintf("%s/%d", tc.tag, version), func(t *testing.T) {
				name, hasName, options := parseJSONTagV1(tc.tag, version)
				if hasName != (want.name != "-") || (hasName && name != want.name) {
					t.Errorf("parseJSONTagV1(%q) name = %q, %t, want %q", tc.tag, name, hasName, want.name)
				}
				if got := slices.Sorted(maps.Keys(options)); !slices.Equal(got, want.options) {
					t.Errorf("parseJSONTagV1(%q) options = %q, want %q", tc.tag, got, want.options)
				}
			})
		}
	}
}
