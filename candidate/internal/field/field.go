// Package field lists the data an enrichment can ask for.
package field

import "slices"

type Field string

const (
	Email    Field = "email"
	Phone    Field = "phone"
	Gamertag Field = "gamertag"
)

var All = []Field{Email, Phone, Gamertag}

func (f Field) Valid() bool {
	return slices.Contains(All, f)
}
