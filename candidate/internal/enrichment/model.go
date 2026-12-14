package enrichment

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"fullenrich-light/internal/field"
)

type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusDone       Status = "DONE"
	StatusFailed     Status = "FAILED"
)

// statuses are all the statuses an enrichment can have.
var statuses = []Status{StatusPending, StatusProcessing, StatusDone, StatusFailed}

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	return slices.Contains(statuses, s)
}

// Enrichment is a request to find the contact data of a person.
type Enrichment struct {
	ID        uuid.UUID
	FirstName string
	LastName  string
	Domain    string
	// Fields asked by the client.
	Fields []field.Field

	// Data found by the providers.
	Email    string
	Phone    string
	Gamertag string

	Status    Status
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Value returns the data found for a field, or "" if not found yet.
func (e Enrichment) Value(f field.Field) string {
	switch f {
	case field.Email:
		return e.Email
	case field.Phone:
		return e.Phone
	case field.Gamertag:
		return e.Gamertag
	default:
		return ""
	}
}

func (e *Enrichment) Set(f field.Field, value string) {
	switch f {
	case field.Email:
		e.Email = value
	case field.Phone:
		e.Phone = value
	case field.Gamertag:
		e.Gamertag = value
	}
}

// Missing returns the asked fields that are not found yet.
func (e Enrichment) Missing() []field.Field {
	var missing []field.Field
	for _, f := range e.Fields {
		if e.Value(f) == "" {
			missing = append(missing, f)
		}
	}
	return missing
}

// Fail marks the enrichment as FAILED with the reason shown to the client.
func (e *Enrichment) Fail(reason string) {
	e.Status = StatusFailed
	e.Error = reason
}
