// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package constant

import (
	shimjson "github.com/keycardai/keycard-go/internal/encoding/json"
)

type Constant[T any] interface {
	Default() T
}

// ValueOf gives the default value of a constant from its type. It's helpful when
// constructing constants as variants in a one-of. Note that empty structs are
// marshalled by default. Usage: constant.ValueOf[constant.Foo]()
func ValueOf[T Constant[T]]() T {
	var t T
	return t.Default()
}

type KeycardAPIKey string   // Always "keycard-api-key"
type KeycardPassword string // Always "keycard-password"

func (c KeycardAPIKey) Default() KeycardAPIKey     { return "keycard-api-key" }
func (c KeycardPassword) Default() KeycardPassword { return "keycard-password" }

func (c KeycardAPIKey) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c KeycardPassword) MarshalJSON() ([]byte, error) { return marshalString(c) }

type constant[T any] interface {
	Constant[T]
	*T
}

func marshalString[T ~string, PT constant[T]](v T) ([]byte, error) {
	var zero T
	if v == zero {
		v = PT(&v).Default()
	}
	return shimjson.Marshal(string(v))
}
