package enrichment

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"fullenrich-light/internal/field"
)

const (
	// DefaultListLimit is the page size when the client does not give one.
	DefaultListLimit = 50
	// MaxListLimit bounds the size of one page, so a client cannot load the whole table.
	MaxListLimit = 100
)

// CreateEnrichmentRequest is the input of Service.Create.
type CreateEnrichmentRequest struct {
	FirstName string
	LastName  string
	Domain    string
	// Fields to find. At least one, each only once.
	Fields []field.Field
}

// Validate returns an error that wraps ErrInvalidInput when a name or the domain
// is blank, or when the fields are not valid (see validateFields).
func (r CreateEnrichmentRequest) Validate() error {
	switch {
	case strings.TrimSpace(r.FirstName) == "":
		return fmt.Errorf("%w: first_name is required", ErrInvalidInput)
	case strings.TrimSpace(r.LastName) == "":
		return fmt.Errorf("%w: last_name is required", ErrInvalidInput)
	case strings.TrimSpace(r.Domain) == "":
		return fmt.Errorf("%w: domain is required", ErrInvalidInput)
	}
	return validateFields(r.Fields)
}

// validateFields returns an error that wraps ErrInvalidInput when no field is asked,
// or when a field is unknown or asked twice.
func validateFields(fields []field.Field) error {
	if len(fields) == 0 {
		return fmt.Errorf("%w: at least one field is required", ErrInvalidInput)
	}
	for i, f := range fields {
		if !f.Valid() {
			return fmt.Errorf("%w: unknown field %q", ErrInvalidInput, f)
		}
		if slices.Contains(fields[:i], f) {
			return fmt.Errorf("%w: field %q is asked twice", ErrInvalidInput, f)
		}
	}
	return nil
}

// toEnrichment returns a new PENDING enrichment for a valid request, with trimmed names and domain.
func (r CreateEnrichmentRequest) toEnrichment() Enrichment {
	now := time.Now().UTC()
	return Enrichment{
		ID:        uuid.New(),
		FirstName: strings.TrimSpace(r.FirstName),
		LastName:  strings.TrimSpace(r.LastName),
		Domain:    strings.TrimSpace(r.Domain),
		Fields:    r.Fields,
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// ListEnrichmentsRequest is the input of Service.List.
type ListEnrichmentsRequest struct {
	// Limit is the page size. A limit <= 0 means DefaultListLimit; a limit above MaxListLimit is capped.
	Limit int
	// Offset is the number of enrichments to skip. It must be >= 0.
	Offset int
	// Status keeps only the enrichments with this status. nil: all statuses.
	Status *Status
}

// Validate returns an error that wraps ErrInvalidInput when Offset is negative
// or Status is set to an unknown status.
func (r ListEnrichmentsRequest) Validate() error {
	if r.Offset < 0 {
		return fmt.Errorf("%w: offset must be >= 0", ErrInvalidInput)
	}
	if r.Status != nil && !r.Status.Valid() {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidInput, *r.Status)
	}
	return nil
}

// pageSize returns the limit to send to the repository: the default when none is given, capped at MaxListLimit.
func (r ListEnrichmentsRequest) pageSize() int {
	if r.Limit <= 0 {
		return DefaultListLimit
	}
	return min(r.Limit, MaxListLimit)
}
