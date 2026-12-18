package spec

// Response Describes a single response from an API Operation, including design-time, static links to operations based on the response.
type response struct {

	// A short summary of the meaning of the response.
	// OpenAPI 3.2+.
	Summary string `json:"summary,omitempty"`

	// A description of the response.
	// REQUIRED until OpenAPI 3.1, optional since OpenAPI 3.2.
	// CommonMark syntax MAY be used for rich text representation.
	Description string `json:"description,omitempty"`

	// Maps a header name to its definition.
	// RFC7230 states header names are case insensitive.
	// If a response header is defined with the name "Content-Type", it SHALL be ignored.
	Headers map[string]*Header `json:"headers,omitempty"`

	// A map containing descriptions of potential response payloads.
	// The key is a media type or media type range and the value describes it.
	// For responses that match multiple keys, only the most specific key is applicable.
	// e.g. text/plain overrides text/*
	Content map[string]*MediaType `json:"content,omitempty"`

	// A map of operations links that can be followed from the response.
	// The key of the map is a short name for the link, following the naming constraints of the names for Component Objects.
	Links map[string]*Link `json:"links,omitempty"`
}
