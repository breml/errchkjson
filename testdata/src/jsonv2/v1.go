package jsonv2

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
)

// JSONv1MarshalFallbacks contains a test case for an embedded jsontext.Value
// with encoding/json. Two values embedded at the same depth are both ignored.
func JSONv1MarshalFallbacks() {
	_, err := jsonv1.Marshal(struct { // err is checked
		M map[string]chan int `json:",inline"`
		V jsontext.Value      `json:",inline"`
	}{})
	_ = err
}
