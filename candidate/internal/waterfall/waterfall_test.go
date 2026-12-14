package waterfall_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fullenrich-light/internal/field"
	"fullenrich-light/internal/waterfall"
)

// TestFirst checks which provider an enrichment goes to first, given its missing fields.
func TestFirst(t *testing.T) {
	testCases := []struct {
		name    string
		missing []field.Field
		expProv string
		expOK   bool
	}{
		{name: "email starts with alpha", missing: []field.Field{field.Email}, expProv: "alpha", expOK: true},
		{name: "phone starts with beta", missing: []field.Field{field.Phone}, expProv: "beta", expOK: true},
		{name: "gamertag starts with gamma", missing: []field.Field{field.Gamertag}, expProv: "gamma", expOK: true},
		{name: "email and gamertag start with alpha", missing: []field.Field{field.Gamertag, field.Email}, expProv: "alpha", expOK: true},
		{name: "nothing missing", missing: nil, expOK: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			prov, ok := waterfall.First(tc.missing)

			assert.Equal(t, tc.expOK, ok)
			assert.Equal(t, tc.expProv, prov)
		})
	}
}

// TestNext checks which provider comes after the given one, given the fields still missing.
func TestNext(t *testing.T) {
	testCases := []struct {
		name     string
		provider string
		missing  []field.Field
		expProv  string
		expOK    bool
	}{
		{name: "alpha then beta for the email", provider: "alpha", missing: []field.Field{field.Email}, expProv: "beta", expOK: true},
		{name: "alpha skips beta for the gamertag", provider: "alpha", missing: []field.Field{field.Gamertag}, expProv: "gamma", expOK: true},
		{name: "beta then gamma for the gamertag", provider: "beta", missing: []field.Field{field.Gamertag}, expProv: "gamma", expOK: true},
		{name: "no one after beta for the email", provider: "beta", missing: []field.Field{field.Email}, expOK: false},
		{name: "gamma is the last step", provider: "gamma", missing: []field.Field{field.Gamertag}, expOK: false},
		{name: "unknown provider", provider: "delta", missing: []field.Field{field.Email}, expOK: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			prov, ok := waterfall.Next(tc.provider, tc.missing)

			assert.Equal(t, tc.expOK, ok)
			assert.Equal(t, tc.expProv, prov)
		})
	}
}
