package spec

import (
	"encoding/json"
	"errors"
	"strings"
)

// Refable A simple object to allow referencing other components in the specification, internally and externally.
// The Reference Object is defined by JSON Reference and follows the same structure, behavior and rules.
// For this specification, reference resolution is accomplished as defined by the JSON Reference specification and not by the JSON Schema specification.
type Refable struct {
	// REQUIRED.
	// The reference string.
	Ref        string
	Components string

	// A short summary which by default SHOULD override that of the referenced component.
	// If the referenced object-type does not allow a summary field, then this field has no effect.
	// Serialized as "summary" next to "$ref".
	// OpenAPI 3.1+.
	RefSummary string

	// A description which by default SHOULD override that of the referenced component.
	// CommonMark syntax MAY be used for rich text representation.
	// If the referenced object-type does not allow a description field, then this field has no effect.
	// Serialized as "description" next to "$ref".
	// OpenAPI 3.1+.
	RefDescription string
}

// MarshalJSON returns m as the JSON encoding of m.
func (m Refable) MarshalJSON() ([]byte, error) {
	if m.Ref == "" {
		return []byte("{}"), nil
	}
	return json.Marshal(ref{
		Ref:         m.Components + m.Ref,
		Summary:     m.RefSummary,
		Description: m.RefDescription,
	})
}

// UnmarshalJSON sets *m to a copy of data.
func (m *Refable) UnmarshalJSON(data []byte) error {
	if m == nil {
		return errors.New("spec.Refable: UnmarshalJSON on nil pointer")
	}
	ref := ref{}
	err := json.Unmarshal(data, &ref)
	if err != nil {
		return err
	}
	if ref.Ref == "" {
		// Not a Reference Object: summary and description belong to the object itself.
		*m = Refable{}
		return nil
	}
	m.setRef(ref.Ref)
	m.RefSummary = ref.Summary
	m.RefDescription = ref.Description
	return nil
}

// setRef splits a reference into the components prefix and the name.
func (m *Refable) setRef(r string) {
	i := strings.LastIndex(r, "/")
	m.Components = r[:i+1]
	m.Ref = r[i+1:]
}

type ref struct {
	Ref         string `json:"$ref,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
}
