package spec

// Tag Adds metadata to a single tag that is used by the Operation Object.
// It is not mandatory to have a Tag Object per tag defined in the Operation Object instances.
type Tag struct {

	// REQUIRED.
	// The name of the tag.
	Name string `json:"name"`

	// A short summary of the tag, used for display purposes.
	// OpenAPI 3.2+.
	Summary string `json:"summary,omitempty"`

	// A short description for the tag.
	// CommonMark syntax MAY be used for rich text representation.
	Description string `json:"description,omitempty"`

	// Additional external documentation for this tag
	ExternalDocs *ExternalDocumentation `json:"externalDocs,omitempty"`

	// The name of a tag that this tag is nested under.
	// The named tag MUST exist in the API description, and circular references between parent and child tags MUST NOT be used.
	// OpenAPI 3.2+.
	Parent string `json:"parent,omitempty"`

	// A machine-readable string to categorize what sort of tag it is.
	// Any string value can be used; common uses are "nav" for Navigation, "badge" for visible badges, "audience" for APIs used by different groups.
	// OpenAPI 3.2+.
	Kind string `json:"kind,omitempty"`
}
