// Package waterfall defines the order in which providers are called,
// and which fields each provider can find.
package waterfall

import (
	"slices"

	"fullenrich-light/internal/field"
)

type Step struct {
	Provider string
	// Fields the provider can find. An enrichment goes to this provider only
	// if one of these fields is still missing.
	Fields []field.Field
}

// Steps are tried in this order.
var Steps = []Step{
	{Provider: "alpha", Fields: []field.Field{field.Email}},
	{Provider: "beta", Fields: []field.Field{field.Email, field.Phone}},
	{Provider: "gamma", Fields: []field.Field{field.Gamertag}},
}

// Subject is the NATS subject a provider worker listens on.
func Subject(provider string) string {
	return "enrichment." + provider
}

// First returns the first provider that can find one of the missing fields.
func First(missing []field.Field) (string, bool) {
	return find(Steps, missing)
}

// Next returns the next provider after the given one that can find one of the
// missing fields, or false if there is none.
func Next(provider string, missing []field.Field) (string, bool) {
	for i, s := range Steps {
		if s.Provider == provider {
			return find(Steps[i+1:], missing)
		}
	}
	return "", false
}

func find(steps []Step, missing []field.Field) (string, bool) {
	for _, s := range steps {
		for _, f := range missing {
			if slices.Contains(s.Fields, f) {
				return s.Provider, true
			}
		}
	}
	return "", false
}
